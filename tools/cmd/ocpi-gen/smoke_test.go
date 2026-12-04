package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/COPUR/EV_PNC_ocpi-model/tools/internal/gogen"
	"github.com/COPUR/EV_PNC_ocpi-model/tools/internal/javagen"
	"github.com/COPUR/EV_PNC_ocpi-model/tools/internal/schema"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	return abs
}

// TestEndToEndPipelineSmoke exercises the full EV_PNC_ocpi-model walking skeleton:
// pinned OCPI spec metadata -> schema files -> Java 26 & Go 1.27 code generators ->
// byte-identical parity with committed artifacts on disk.
func TestEndToEndPipelineSmoke(t *testing.T) {
	root := repoRoot(t)

	// 1. Validate spec pin metadata.
	pin, err := readPin(root)
	if err != nil {
		t.Fatalf("readPin: %v", err)
	}
	reSHA := regexp.MustCompile(`^[0-9a-f]{40}$`)
	if !reSHA.MatchString(pin.Commit) {
		t.Fatalf("invalid pinned OCPI spec commit SHA: %q", pin.Commit)
	}

	// 2. When OCPI_SPEC_DIR is provided (as in CI), verify spec -> schema extraction end-to-end.
	if specDir := strings.TrimSpace(os.Getenv("OCPI_SPEC_DIR")); specDir != "" {
		if !filepath.IsAbs(specDir) {
			specDir = filepath.Join(root, specDir)
		}
		extracted, err := schema.Generate(specDir, pin)
		if err != nil {
			t.Fatalf("schema.Generate: %v", err)
		}
		onDisk, err := os.ReadFile(filepath.Join(root, "schema", "ocpi.schema.json"))
		if err != nil {
			t.Fatalf("read committed ocpi.schema.json: %v", err)
		}
		if string(extracted) != string(onDisk) {
			t.Fatal("schema/ocpi.schema.json drifted from pinned OCPI spec extraction")
		}
	}

	// 3. Verify core OCPI and domain event definitions exist in committed schemas.
	assertSchemaDefs(t, filepath.Join(root, "schema", "ocpi.schema.json"), []string{
		"Credentials", "Location", "EVSE", "Connector", "Tariff", "Token", "Session", "CDR", "Extensions",
	})
	assertSchemaDefs(t, filepath.Join(root, "schema", "events.schema.json"), []string{
		"EventEnvelope",
		"TokenAuthorizeRequested",
		"TokenAuthorizeDecided",
		"SessionStarted",
		"SessionUpdated",
		"SessionEnded",
		"CdrReceived",
		"GrantChanged",
	})

	// 4. Verify Java 26 code generation matches committed sources byte-for-byte.
	javaFiles, err := javagen.RenderAll(root)
	if err != nil {
		t.Fatalf("javagen.RenderAll: %v", err)
	}
	if len(javaFiles) == 0 {
		t.Fatal("javagen.RenderAll produced no files")
	}
	javaDir := filepath.Join(root, "generated", "java", "src", "main", "java", "com", "evpnc", "ocpimodel")
	entries, err := os.ReadDir(javaDir)
	if err != nil {
		t.Fatalf("read committed Java dir: %v", err)
	}
	for _, ent := range entries {
		if !ent.IsDir() && filepath.Ext(ent.Name()) == ".java" {
			if _, ok := javaFiles[ent.Name()]; !ok {
				t.Fatalf("stale committed Java binding %s is not produced by javagen", ent.Name())
			}
		}
	}
	for _, name := range sortedKeys(javaFiles) {
		disk, err := os.ReadFile(filepath.Join(javaDir, name))
		if err != nil {
			t.Fatalf("read committed Java file %s: %v", name, err)
		}
		if string(disk) != javaFiles[name] {
			t.Fatalf("committed Java binding %s differs from fresh generation", name)
		}
	}

	// 5. Verify Go 1.27 code generation matches committed sources byte-for-byte.
	for _, stem := range []string{"ocpi", "events"} {
		rendered, err := gogen.Render(root, stem)
		if err != nil {
			t.Fatalf("gogen.Render(%s): %v", stem, err)
		}
		disk, err := os.ReadFile(filepath.Join(root, "generated", "go", stem+".go"))
		if err != nil {
			t.Fatalf("read committed Go file %s.go: %v", stem, err)
		}
		if string(disk) != rendered {
			t.Fatalf("committed Go binding %s.go differs from fresh generation", stem)
		}
	}
}

func assertSchemaDefs(t *testing.T, path string, required []string) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var doc struct {
		Defs map[string]json.RawMessage `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	for _, name := range required {
		if _, ok := doc.Defs[name]; !ok {
			t.Fatalf("%s missing required $defs entry %q", filepath.Base(path), name)
		}
	}
}
