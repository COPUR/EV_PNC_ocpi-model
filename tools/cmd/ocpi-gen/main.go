// Command ocpi-gen extracts schema/ocpi.schema.json from OCPI AsciiDoc specs and
// generates byte-identical Java 26 and Go 1.27 bindings (with --check verification).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/COPUR/EV_PNC_ocpi-model/tools/internal/gogen"
	"github.com/COPUR/EV_PNC_ocpi-model/tools/internal/javagen"
	"github.com/COPUR/EV_PNC_ocpi-model/tools/internal/schema"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	sub := os.Args[1]
	fs := flag.NewFlagSet(sub, flag.ExitOnError)
	root := fs.String("root", "..", "repository root path")
	specDir := fs.String("spec", "", "OCPI AsciiDoc spec checkout directory")
	check := fs.Bool("check", false, "fail if generated files differ from disk")
	_ = fs.Parse(os.Args[2:])

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "resolve root: %v\n", err)
		os.Exit(1)
	}

	switch sub {
	case "spec-commit":
		pin, err := readPin(absRoot)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
		fmt.Println(pin.Commit)
	case "schema":
		if *specDir == "" {
			fmt.Fprintln(os.Stderr, "--spec is required for schema subcommand")
			os.Exit(2)
		}
		pin, err := readPin(absRoot)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
		outBytes, err := schema.Generate(*specDir, pin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "generate schema: %v\n", err)
			os.Exit(1)
		}
		dest := filepath.Join(absRoot, "schema", "ocpi.schema.json")
		if *check {
			disk, rerr := os.ReadFile(dest)
			if rerr != nil || string(disk) != string(outBytes) {
				fmt.Fprintln(os.Stderr, "schema/ocpi.schema.json differs from a fresh build; run ocpi-gen schema")
				os.Exit(1)
			}
			return
		}
		if err := os.WriteFile(dest, outBytes, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "write schema: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("wrote schema/ocpi.schema.json")
	case "java":
		files, err := javagen.RenderAll(absRoot)
		if err != nil {
			fmt.Fprintf(os.Stderr, "render java: %v\n", err)
			os.Exit(1)
		}
		outDir := filepath.Join(absRoot, "generated", "java", "src", "main", "java", "com", "evpnc", "ocpimodel")
		if *check {
			bad := 0
			entries, _ := os.ReadDir(outDir)
			for _, ent := range entries {
				if !ent.IsDir() && filepath.Ext(ent.Name()) == ".java" {
					if _, ok := files[ent.Name()]; !ok {
						fmt.Fprintf(os.Stderr, "generated/java/.../%s is stale\n", ent.Name())
						bad = 1
					}
				}
			}
			keys := sortedKeys(files)
			for _, k := range keys {
				disk, rerr := os.ReadFile(filepath.Join(outDir, k))
				if rerr != nil || string(disk) != files[k] {
					fmt.Fprintf(os.Stderr, "generated/java/.../%s is out of date\n", k)
					bad = 1
				}
			}
			if bad != 0 {
				os.Exit(1)
			}
			return
		}
		_ = os.MkdirAll(outDir, 0o755)
		entries, _ := os.ReadDir(outDir)
		for _, ent := range entries {
			if !ent.IsDir() && filepath.Ext(ent.Name()) == ".java" {
				if _, ok := files[ent.Name()]; !ok {
					_ = os.Remove(filepath.Join(outDir, ent.Name()))
				}
			}
		}
		for _, k := range sortedKeys(files) {
			_ = os.WriteFile(filepath.Join(outDir, k), []byte(files[k]), 0o644)
		}
		fmt.Printf("wrote %d files in generated/java/src/main/java/com/evpnc/ocpimodel\n", len(files))
	case "go":
		outDir := filepath.Join(absRoot, "generated", "go")
		bad := 0
		for _, stem := range []string{"ocpi", "events"} {
			src, err := gogen.Render(absRoot, stem)
			if err != nil {
				fmt.Fprintf(os.Stderr, "render go (%s): %v\n", stem, err)
				os.Exit(1)
			}
			dest := filepath.Join(outDir, stem+".go")
			if *check {
				disk, rerr := os.ReadFile(dest)
				if rerr != nil || string(disk) != src {
					fmt.Fprintf(os.Stderr, "generated/go/%s.go is out of date\n", stem)
					bad = 1
				}
			} else {
				_ = os.WriteFile(dest, []byte(src), 0o644)
				fmt.Printf("wrote generated/go/%s.go\n", stem)
			}
		}
		if bad != 0 {
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func readPin(root string) (schema.Pin, error) {
	b, err := os.ReadFile(filepath.Join(root, "tools", "ocpi-spec-pin.json"))
	if err != nil {
		return schema.Pin{}, err
	}
	var pin schema.Pin
	if err := json.Unmarshal(b, &pin); err != nil {
		return schema.Pin{}, err
	}
	return pin, nil
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: ocpi-gen <spec-commit|schema|java|go> [--root ..] [--spec <dir>] [--check]")
}
