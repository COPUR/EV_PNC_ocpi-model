# EV_PNC_ocpi-model — TOGAF ADM & SDLC Backlog

## Completed (Wave 1)
- [x] **M-01 (Canonical OCPI Schema & Event Envelope)**: Extracted `schema/ocpi.schema.json` from pinned OCPI spec and authored `schema/events.schema.json` with `examples/**`.
- [x] **ROA-MOD-01 (`ADR-0012 rev 0.4` Stack Alignment)**: Removed Kotlin generator and `generated/kotlin/**`; added `tools/gen_java.py` (Java 26 records/enums + Jackson `OcpiJson` + Gradle `build.gradle` `0.1.0` + `ConformanceTest.java`) and `tools/gen_go.py` (`generated/go/` + `conformance_test.go`).
- [x] **ROA-MOD-02 (CI & Hygiene Gates)**: SHA-pinned `ci.yml`, pinned `auditor.yml` (`required-checks: "review / verdict"`), `review.yml`, `CLAUDE.md`, `.github/CODEOWNERS`, and `.gitignore` artifact guardrails.

## Next Waves (Wave 2–3)
- [ ] **ROA-MOD-03 (`P0-04`)**: Legal sign-off on CC BY-ND 4.0 structural extraction boundary (`x-ocpi-spec` metadata only).
- [ ] **ROA-MOD-04 (`ADR-0015`)**: Publish versioned Maven (`com.evpnc:ocpi-model`) and PyPI artifacts on tagged releases.
