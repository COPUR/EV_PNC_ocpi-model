// Package schema extracts OCPI 2.3.0 structural definitions from AsciiDoc specification
// modules into Draft 2020-12 JSON Schema without copying proprietary specification prose.
package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// ModuleFiles lists the OCPI AsciiDoc files parsed by the extractor.
var ModuleFiles = []string{
	"types",
	"credentials",
	"mod_locations",
	"mod_tariffs",
	"mod_tokens",
	"mod_sessions",
	"mod_cdrs",
	"mod_commands",
	"mod_charging_profiles",
}

// Roots lists the top-level OCPI objects exported alongside transitive references.
var Roots = []string{
	"Credentials",
	"Location",
	"EVSE",
	"Connector",
	"Tariff",
	"Token",
	"AuthorizationInfo",
	"Session",
	"ChargingPreferences",
	"CDR",
	"CancelReservation",
	"CommandResponse",
	"CommandResult",
	"ReserveNow",
	"StartSession",
	"StopSession",
	"UnlockConnector",
}

const (
	ciStringPattern = `^[\x20-\x7e]*$`
	stringPattern   = `^[^\x00-\x1f\x7f]*$`
	dateTimePattern = `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z?$`
)

var (
	reHeading   = regexp.MustCompile(`(?m)^={3,6} (.+?)\s*$`)
	reKind      = regexp.MustCompile(`^_?([A-Za-z ]+?)_?\s+_?(Object|object|class|enum|OpenEnum)_?$`)
	reXref      = regexp.MustCompile(`<<[^,>]*,([^>]*)>>`)
	reAnchor    = regexp.MustCompile(`\[\[[^\]]*\]\]\s*`)
	reMultiWS   = regexp.MustCompile(`\s+`)
	reTable     = regexp.MustCompile(`(?ms)^(?:\[cols="([^"]*)"[^\]]*\]\s*\n)?\|===\s*\n(.*?)^\|===`)
	reTypeCell  = regexp.MustCompile(`^([A-Za-z0-9_]+)\s*(?:[(\[](\d+)[)\]]?)?$`)
	reExtensions = orderedMap{
		{"title", "Extensions"},
		{"type", "object"},
		{"description", "Vendor or hub specific data with no canonical field, keyed by a lower-case namespace such as oicp or gireve. Producers add, consumers ignore namespaces they do not know. Anything used by two services moves into the model by ADR."},
		{"propertyNames", orderedMap{{"pattern", "^[a-z][a-z0-9_]{1,31}$"}}},
		{"additionalProperties", orderedMap{{"type", "object"}}},
		{"x-ocpi-spec", "none (EV_PNC extension)"},
	}
)

type kv struct {
	Key string
	Val any
}

type orderedMap []kv

func (om orderedMap) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, item := range om {
		if i > 0 {
			buf.WriteByte(',')
		}
		kBytes, err := marshalNoEscape(item.Key)
		if err != nil {
			return nil, err
		}
		vBytes, err := marshalNoEscape(item.Val)
		if err != nil {
			return nil, err
		}
		buf.Write(kBytes)
		buf.WriteByte(':')
		buf.Write(vBytes)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

func marshalNoEscape(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

type parsedDef struct {
	kind   string
	module string
	rows   [][]string
}

// Pin mirrors tools/ocpi-spec-pin.json in deterministic key order.
type Pin struct {
	Repo   string `json:"repo"`
	Tag    string `json:"tag"`
	Commit string `json:"commit"`
	Note   string `json:"note"`
}

func clean(s string) string {
	s = reXref.ReplaceAllString(s, "$1")
	s = reAnchor.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, " +\n", " ")
	s = strings.ReplaceAll(s, "+\n", " ")
	s = reMultiWS.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func splitCells(table string) []string {
	var parts []string
	var cur strings.Builder
	for i := 0; i < len(table); i++ {
		if table[i] == '|' && (i == 0 || table[i-1] != '\\') {
			parts = append(parts, strings.TrimSpace(cur.String()))
			cur.Reset()
			continue
		}
		cur.WriteByte(table[i])
	}
	parts = append(parts, strings.TrimSpace(cur.String()))
	if len(parts) <= 1 {
		return nil
	}
	return parts[1:]
}

func firstTable(body string) (string, int, bool) {
	m := reTable.FindStringSubmatch(body)
	if m == nil {
		return "", 0, false
	}
	cols := 0
	if m[1] != "" {
		cols = strings.Count(m[1], ",") + 1
	}
	return m[2], cols, true
}

func parseModules(specDir string) (map[string]parsedDef, error) {
	defs := map[string]parsedDef{}
	for _, mod := range ModuleFiles {
		raw, err := os.ReadFile(filepath.Join(specDir, mod+".asciidoc"))
		if err != nil {
			return nil, err
		}
		text := string(raw)
		matches := reHeading.FindAllStringSubmatchIndex(text, -1)
		for i, idx := range matches {
			rawHead := text[idx[2]:idx[3]]
			km := reKind.FindStringSubmatch(rawHead)
			if km == nil {
				continue
			}
			name := strings.ReplaceAll(km[1], " ", "")
			kind := strings.ToLower(km[2])
			end := len(text)
			if i+1 < len(matches) {
				end = matches[i+1][0]
			}
			body := text[idx[1]:end]
			tbl, ncols, ok := firstTable(body)
			if !ok {
				continue
			}
			cs := splitCells(tbl)
			if kind == "object" || kind == "class" {
				if len(cs) < 4 || cs[0] != "Property" || cs[1] != "Type" {
					continue
				}
				if ncols != 4 {
					return nil, fmt.Errorf("%s: %s: expected 4 columns, found %d", mod, name, ncols)
				}
				var rows [][]string
				for j := 4; j < len(cs); j += 4 {
					if j+4 > len(cs) {
						return nil, fmt.Errorf("%s: %s: table not 4 columns wide", mod, name)
					}
					rows = append(rows, cs[j:j+4])
				}
				defs[name] = parsedDef{kind: "class", module: mod, rows: rows}
			} else {
				if len(cs) == 0 || cs[0] != "Value" {
					continue
				}
				width := ncols
				if width == 0 {
					width = 2
				}
				if len(cs)%width != 0 {
					return nil, fmt.Errorf("%s: %s: %d cells do not fill %d columns", mod, name, len(cs), width)
				}
				var rows [][]string
				for j := width; j < len(cs); j += width {
					rows = append(rows, cs[j:j+width])
				}
				defs[name] = parsedDef{kind: kind, module: mod, rows: rows}
			}
		}
	}
	return defs, nil
}

func typeSchema(cell string, known map[string]bool) (orderedMap, string, error) {
	text := strings.TrimSpace(reXref.ReplaceAllString(cell, "$1"))
	m := reTypeCell.FindStringSubmatch(text)
	if m == nil {
		return nil, "", fmt.Errorf("cannot parse type cell %q", cell)
	}
	base := m[1]
	length := 0
	if m[2] != "" {
		length, _ = strconv.Atoi(m[2])
	}
	lower := strings.ToLower(base)
	if lower == "string" || lower == "int" || lower == "number" || lower == "boolean" {
		base = lower
	}
	switch base {
	case "CiString":
		om := orderedMap{
			{"type", "string"},
			{"pattern", ciStringPattern},
			{"x-ocpi-case-insensitive", true},
		}
		if length > 0 {
			om = append(om, kv{"maxLength", length})
		}
		return om, "", nil
	case "string":
		om := orderedMap{
			{"type", "string"},
			{"pattern", stringPattern},
		}
		if length > 0 {
			om = append(om, kv{"maxLength", length})
		}
		return om, "", nil
	case "int":
		return orderedMap{{"type", "integer"}}, "", nil
	case "number":
		return orderedMap{{"type", "number"}}, "", nil
	case "boolean":
		return orderedMap{{"type", "boolean"}}, "", nil
	case "DateTime":
		return orderedMap{
			{"type", "string"},
			{"pattern", dateTimePattern},
			{"x-ocpi-type", "DateTime"},
		}, "", nil
	case "URL":
		return orderedMap{
			{"type", "string"},
			{"maxLength", 255},
			{"format", "uri"},
		}, "", nil
	}
	if known[base] {
		return orderedMap{{"$ref", "#/$defs/" + base}}, base, nil
	}
	return nil, "", fmt.Errorf("unknown type %q in cell %q", base, cell)
}

func buildClass(name string, d parsedDef, known map[string]bool) (orderedMap, []string, error) {
	var props orderedMap
	var required []string
	refsSet := map[string]bool{}
	for _, r := range d.rows {
		prop := strings.TrimSpace(reAnchor.ReplaceAllString(r[0], ""))
		typ := r[1]
		card := strings.TrimSpace(r[2])
		if card != "1" && card != "?" && card != "*" && card != "+" {
			return nil, nil, fmt.Errorf("%s.%s: unexpected cardinality %q", name, prop, card)
		}
		frag, ref, err := typeSchema(typ, known)
		if err != nil {
			return nil, nil, err
		}
		if ref != "" {
			refsSet[ref] = true
		}
		if card == "*" || card == "+" {
			arr := orderedMap{
				{"type", "array"},
				{"items", frag},
			}
			if card == "+" {
				arr = append(arr, kv{"minItems", 1})
			}
			frag = arr
		}
		props = append(props, kv{prop, frag})
		if card == "1" || card == "+" {
			required = append(required, prop)
		}
	}
	if name == "CDR" || name == "Session" || name == "Token" {
		props = append(props, kv{"extensions", orderedMap{{"$ref", "#/$defs/Extensions"}}})
	}
	om := orderedMap{
		{"title", name},
		{"type", "object"},
		{"properties", props},
	}
	if len(required) > 0 {
		om = append(om, kv{"required", required})
	}
	om = append(om, kv{"x-ocpi-spec", d.module + ".asciidoc"})

	var refs []string
	for r := range refsSet {
		refs = append(refs, r)
	}
	return om, refs, nil
}

func buildEnum(name string, d parsedDef) orderedMap {
	vals := make([]string, 0, len(d.rows))
	for _, r := range d.rows {
		v := reMultiWS.ReplaceAllString(clean(r[0]), "")
		v = strings.Trim(v, "`")
		vals = append(vals, v)
	}
	if d.kind == "openenum" {
		return orderedMap{
			{"title", name},
			{"type", "string"},
			{"x-ocpi-open-enum", true},
			{"examples", vals},
			{"x-ocpi-spec", d.module + ".asciidoc"},
		}
	}
	return orderedMap{
		{"title", name},
		{"type", "string"},
		{"enum", vals},
		{"x-ocpi-spec", d.module + ".asciidoc"},
	}
}

// Generate renders formatted JSON matching schema/ocpi.schema.json deterministically.
func Generate(specDir string, pin Pin) ([]byte, error) {
	parsed, err := parseModules(specDir)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for k := range parsed {
		known[k] = true
	}
	todo := append([]string(nil), Roots...)
	for _, r := range Roots {
		if _, ok := parsed[r]; !ok {
			return nil, fmt.Errorf("root definition %s not found in spec", r)
		}
	}
	out := map[string]orderedMap{}
	for len(todo) > 0 {
		name := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if _, done := out[name]; done {
			continue
		}
		d := parsed[name]
		if d.kind == "class" {
			sc, refs, cerr := buildClass(name, d, known)
			if cerr != nil {
				return nil, cerr
			}
			out[name] = sc
			for _, ref := range refs {
				if _, seen := out[ref]; !seen {
					todo = append(todo, ref)
				}
			}
		} else {
			out[name] = buildEnum(name, d)
		}
	}
	out["Extensions"] = reExtensions

	names := make([]string, 0, len(out))
	for k := range out {
		names = append(names, k)
	}
	sort.Strings(names)
	var defsMap orderedMap
	for _, k := range names {
		defsMap = append(defsMap, kv{k, out[k]})
	}

	rootDoc := orderedMap{
		{"$schema", "https://json-schema.org/draft/2020-12/schema"},
		{"$id", "https://github.com/COPUR/EV_PNC_ocpi-model/schema/ocpi.schema.json"},
		{"title", "OCPI 2.3.0 canonical model (generated)"},
		{"description", "Structure extracted from the OCPI 2.3.0 spec (CC BY-ND 4.0, EVRoaming Foundation) by tools/ocpi_to_schema.py; no spec text is copied. Do not edit."},
		{"x-ocpi-source", pin},
		{"$defs", defsMap},
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rootDoc); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
