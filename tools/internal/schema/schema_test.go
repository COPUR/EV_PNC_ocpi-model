package schema

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var specPrefixes = []struct {
	prefix string
	def    string
}{
	{"cdr_example", "CDR"},
	{"session_example", "Session"},
	{"tariff_", "Tariff"},
	{"token_example", "Token"},
	{"token_put", "Token"},
	{"location_example", "Location"},
	{"credentials_example", "Credentials"},
}

var specKnownBad = map[string]string{
	"cdr_example.json":                                "tariffs[0] has no tax_included, which Tariff requires",
	"tariff_put_example.json":                         "no last_updated, which Tariff requires",
	"location_example.json":                           "EVSE.parking holds plain ids, but EVSEParking is an object",
	"location_example_parking_garage_opening_hours.json": "EVSE.parking holds plain ids, but EVSEParking is an object",
}

func repoRoot(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatalf("abs root: %v", err)
	}
	return abs
}

func TestExtensionNamespacePatternValidation(t *testing.T) {
	reExtKey := regexp.MustCompile(`^[a-z][a-z0-9_]{1,31}$`)
	if reExtKey.MatchString("Bad-Name") {
		t.Fatal("Bad-Name must not match extension namespace regex")
	}
	if !reExtKey.MatchString("gireve") {
		t.Fatal("gireve must match extension namespace regex")
	}
}

func TestSpecExtractionMatchesCommittedSchemaWhenSpecPresent(t *testing.T) {
	specDir := strings.TrimSpace(os.Getenv("OCPI_SPEC_DIR"))
	if specDir == "" {
		t.Skip("OCPI_SPEC_DIR not set")
	}
	root := repoRoot(t)
	if !filepath.IsAbs(specDir) {
		specDir = filepath.Join(root, specDir)
	}
	pinBytes, err := os.ReadFile(filepath.Join(root, "tools", "ocpi-spec-pin.json"))
	if err != nil {
		t.Fatalf("read pin: %v", err)
	}
	var pin Pin
	if err := json.Unmarshal(pinBytes, &pin); err != nil {
		t.Fatalf("parse pin: %v", err)
	}
	outBytes, err := Generate(specDir, pin)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	disk, err := os.ReadFile(filepath.Join(root, "schema", "ocpi.schema.json"))
	if err != nil {
		t.Fatalf("read disk schema: %v", err)
	}
	if string(outBytes) != string(disk) {
		t.Fatal("schema/ocpi.schema.json does not match spec extraction")
	}

	// Validate spec examples against schema required/object constraints
	var doc struct {
		Defs map[string]map[string]any `json:"$defs"`
	}
	if err := json.Unmarshal(disk, &doc); err != nil {
		t.Fatalf("unmarshal schema: %v", err)
	}
	for _, sp := range specPrefixes {
		matches, _ := filepath.Glob(filepath.Join(specDir, "examples", sp.prefix+"*.json"))
		for _, m := range matches {
			base := filepath.Base(m)
			raw, rerr := os.ReadFile(m)
			if rerr != nil {
				t.Fatalf("read %s: %v", base, rerr)
			}
			var val any
			if jerr := json.Unmarshal(raw, &val); jerr != nil {
				t.Fatalf("parse %s: %v", base, jerr)
			}
			errs := validateValue(doc.Defs, sp.def, val, "$")
			if reason, bad := specKnownBad[base]; bad {
				if len(errs) == 0 {
					t.Fatalf("%s now conforms; remove from specKnownBad (%s)", base, reason)
				}
				continue
			}
			if len(errs) > 0 {
				t.Fatalf("spec example %s failed schema %s check: %v", base, sp.def, errs)
			}
		}
	}
}

func validateValue(defs map[string]map[string]any, defName string, v any, path string) []string {
	def, ok := defs[defName]
	if !ok {
		return nil
	}
	return validateFragment(defs, def, v, path)
}

func validateFragment(defs map[string]map[string]any, frag map[string]any, v any, path string) []string {
	if ref, ok := frag["$ref"].(string); ok {
		name := ref[strings.LastIndex(ref, "/")+1:]
		if name == "Extensions" {
			obj, ok := v.(map[string]any)
			if !ok {
				return []string{path + ": extensions must be object"}
			}
			reKey := regexp.MustCompile(`^[a-z][a-z0-9_]{1,31}$`)
			for k := range obj {
				if !reKey.MatchString(k) {
					return []string{path + "." + k + ": invalid extension namespace"}
				}
			}
			return nil
		}
		return validateValue(defs, name, v, path)
	}
	typ, _ := frag["type"].(string)
	switch typ {
	case "object":
		obj, ok := v.(map[string]any)
		if !ok {
			return []string{path + ": expected object"}
		}
		var errs []string
		if reqArr, ok := frag["required"].([]any); ok {
			for _, r := range reqArr {
				rk := r.(string)
				if _, exists := obj[rk]; !exists {
					errs = append(errs, path+"."+rk+": missing required property")
				}
			}
		}
		props, _ := frag["properties"].(map[string]any)
		for k, pv := range obj {
			if ps, exists := props[k].(map[string]any); exists {
				errs = append(errs, validateFragment(defs, ps, pv, path+"."+k)...)
			}
		}
		return errs
	case "array":
		arr, ok := v.([]any)
		if !ok {
			return []string{path + ": expected array"}
		}
		var errs []string
		items, _ := frag["items"].(map[string]any)
		for i, item := range arr {
			errs = append(errs, validateFragment(defs, items, item, path)...)
			_ = i
		}
		return errs
	}
	return nil
}
