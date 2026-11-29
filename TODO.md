# EV_PNC_ocpi-model — Active TODO Checklist

- [x] Consolidate `M-01` schema, examples, `CLAUDE.md`, and `.github/CODEOWNERS` onto `main`.
- [x] Remove `generated/kotlin/**` and `tools/gen_kotlin.py` (`ADR-0012 rev 0.4`).
- [x] Implement `tools/gen_java.py` + `generated/java/` (Java 26 + Jackson + JUnit 5 `ConformanceTest.java`).
- [x] Implement `tools/gen_go.py` + `generated/go/` (`go test ./...` + `go vet ./...`).
- [x] Verify `generated/python/` conformance tests and clean all build/cache directories.
- [ ] Wire `EV_PNC_infra-modules/packaging/change_rules.py` semver/ADR check into PR CI.
