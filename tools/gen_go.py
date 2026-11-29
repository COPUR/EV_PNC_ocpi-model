#!/usr/bin/env python3
"""Generate Go structs/enums and event parser from schema/*.json.

Supports the subset the schema files use: objects (with allOf of $ref + inline object),
string enums, open enums (string type aliases), arrays, $ref across the two files, and
the scalar types string, integer, number, boolean.

    python3 tools/gen_go.py            # rewrite generated/go/ocpi.go and events.go
    python3 tools/gen_go.py --check    # fail if the output would change
"""

from __future__ import annotations

import argparse
import json
import re
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SCHEMAS = {
    "ocpi": ROOT / "schema" / "ocpi.schema.json",
    "events": ROOT / "schema" / "events.schema.json",
}
OUT_DIR = ROOT / "generated" / "go"
PACKAGE = "ocpimodel"


def pascal(name: str) -> str:
    return "".join(p[:1].upper() + p[1:] for p in name.split("_") if p)


def enum_suffix(value: str) -> str:
    return re.sub(r"\W", "_", value).upper()


class GoGen:
    def __init__(self) -> None:
        self.defs: dict[str, dict] = {}
        self.file_of: dict[str, str] = {}
        for stem, path in SCHEMAS.items():
            for name, schema in json.loads(path.read_text())["$defs"].items():
                if name in self.defs:
                    sys.exit(f"definition {name} appears in two schema files")
                self.defs[name] = schema
                self.file_of[name] = stem
        self.open_strings = {
            name for name, schema in self.defs.items()
            if schema.get("type") == "string" and "enum" not in schema
        }

    def ref_name(self, ref: str) -> str:
        return ref.rsplit("/", 1)[-1]

    def flatten(self, schema: dict) -> dict:
        if "allOf" not in schema:
            return schema
        merged: dict = {"type": "object", "properties": {}, "required": []}
        for part in schema["allOf"]:
            if "$ref" in part:
                part = self.flatten(self.defs[self.ref_name(part["$ref"])])
            merged["properties"].update(part.get("properties", {}))
            merged["required"].extend(part.get("required", []))
        merged["title"] = schema.get("title")
        return merged

    def gtype(self, prop: dict, required: bool, where: str) -> tuple[str, bool]:
        """Return (go_type, is_slice_or_map)."""
        if "$ref" in prop:
            name = self.ref_name(prop["$ref"])
            if name not in self.defs:
                sys.exit(f"{where}: unresolved $ref {prop['$ref']}")
            if name == "Extensions":
                return "Extensions", True
            return (name if required else f"*{name}"), False
        t = prop.get("type")
        if "const" in prop or t == "string":
            base = "string"
        elif t == "integer":
            base = "int"
        elif t == "number":
            base = "float64"
        elif t == "boolean":
            base = "bool"
        elif t == "array":
            elem, _ = self.gtype(prop["items"], True, where)
            return f"[]{elem}", True
        else:
            sys.exit(f"{where}: unsupported schema {prop}")
        return (base if required else f"*{base}"), False

    def emit(self, name: str) -> str:
        schema = self.defs[name]
        if "enum" in schema:
            lines = [f"type {name} string", "", "const ("]
            for v in schema["enum"]:
                lines.append(f'\t{name}{enum_suffix(v)} {name} = "{v}"')
            lines.append(")")
            return "\n".join(lines)
        if schema.get("type") == "string":
            return f"// {name} is an open string set; known values are listed in the schema.\ntype {name} = string"
        if name == "Extensions":
            return "type Extensions = map[string]json.RawMessage"

        is_event = "allOf" in schema and self.file_of.get(name) == "events"
        flat = self.flatten(schema)
        if flat.get("type") != "object":
            sys.exit(f"{name}: unsupported definition")
        required = set(flat.get("required", []))
        field_specs: list[tuple[int, str]] = []
        const_event_type: str | None = None
        for prop, p in flat["properties"].items():
            req = prop in required
            gt, _ = self.gtype(p, req, f"{name}.{prop}")
            gname = pascal(prop)
            const_val = p.get("const")
            if const_val is not None:
                const_event_type = const_val
                tag = f'`json:"{prop}"`'
                gt = "string"
                order = 2
            elif req:
                tag = f'`json:"{prop}"`'
                order = 0
            else:
                tag = f'`json:"{prop},omitempty"`'
                order = 1
            field_specs.append((order, f"\t{gname} {gt} {tag}"))

        field_specs.sort(key=lambda item: item[0])
        lines = [f"type {name} struct {{"]
        lines.extend(line for _, line in field_specs)
        lines.append("}")

        if is_event and const_event_type is not None:
            lines.extend([
                "",
                f'func (e {name}) GetEventType() string {{ return "{const_event_type}" }}',
                "",
                f"func (e {name}) MarshalJSON() ([]byte, error) {{",
                f"\ttype alias {name}",
                "\ta := alias(e)",
                '\tif a.EventType == "" {',
                f'\t\ta.EventType = "{const_event_type}"',
                "\t}",
                "\treturn json.Marshal(a)",
                "}",
            ])
        return "\n".join(lines)

    def render(self, stem: str) -> str:
        names = sorted(n for n, f in self.file_of.items() if f == stem and n != "EventEnvelope")
        header = [
            "// Code generated by tools/gen_go.py from schema/*.json. DO NOT EDIT.",
            "",
            f"package {PACKAGE}",
            "",
        ]
        if stem == "ocpi":
            header.extend(['import "encoding/json"', ""])
        elif stem == "events":
            header.extend(['import (', '\t"encoding/json"', '\t"fmt"', ')', ""])

        body = "\n\n".join(self.emit(n) for n in names)

        if stem == "events":
            event_names = sorted(
                n for n in names
                if "allOf" in self.defs[n]
            )
            cases = "\n".join(
                f'\tcase "{n}":\n'
                f"\t\tvar ev {n}\n"
                f"\t\tif err := json.Unmarshal(data, &ev); err != nil {{\n"
                f"\t\t\treturn nil, err\n"
                f"\t\t}}\n"
                f"\t\treturn ev, nil"
                for n in event_names
            )
            extra = (
                "\n\n// DomainEvent is implemented by all concrete event types.\n"
                "type DomainEvent interface {\n"
                "\tGetEventType() string\n"
                "}\n\n"
                "// ParseEvent unmarshals a JSON domain event based on its event_type discriminator.\n"
                "func ParseEvent(data []byte) (DomainEvent, error) {\n"
                "\tvar env struct {\n"
                '\t\tEventType string `json:"event_type"`\n'
                "\t}\n"
                "\tif err := json.Unmarshal(data, &env); err != nil {\n"
                "\t\treturn nil, err\n"
                "\t}\n"
                "\tswitch env.EventType {\n"
                f"{cases}\n"
                "\tdefault:\n"
                '\t\treturn nil, fmt.Errorf("unknown event_type: %q", env.EventType)\n'
                "\t}\n"
                "}"
            )
            body += extra

        src = "\n".join(header) + body + "\n"
        if shutil.which("gofmt"):
            proc = subprocess.run(["gofmt"], input=src, text=True, capture_output=True, check=True)
            return proc.stdout
        return src


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--check", action="store_true")
    args = ap.parse_args()
    gen = GoGen()
    bad = 0
    for stem in SCHEMAS:
        dest = OUT_DIR / f"{stem}.go"
        text = gen.render(stem)
        if args.check:
            if not dest.exists() or dest.read_text() != text:
                print(f"{dest.relative_to(ROOT)} is out of date; run tools/gen_go.py", file=sys.stderr)
                bad = 1
        else:
            dest.parent.mkdir(parents=True, exist_ok=True)
            dest.write_text(text)
            print(f"wrote {dest.relative_to(ROOT)}")
    return bad


if __name__ == "__main__":
    sys.exit(main())
