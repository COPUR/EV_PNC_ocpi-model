# EV_PNC_ocpi-model

**Owning squad:** ROA Roaming squad (`roaming-agent`, Kaneo board `ROA`)

Canonical OCPI 2.3.0-shaped domain model and event schemas for the EV_PNC platform, with Go 1.27 code generation (`tools/cmd/ocpi-gen`) and generated bindings for **Java 26** and **Go 1.27** (`ADR-0012 rev 0.5` & `ADR-0021`: zero Python, zero Kotlin).

## Pipeline

```mermaid
flowchart LR
    spec["Pinned OCPI Spec\n(COPUR/ocpi)"] -->|ocpi-gen schema| ocpi["schema/ocpi.schema.json"]
    ocpi --> gen["tools/cmd/ocpi-gen\n(java & go)"]
    events["schema/events.schema.json"] --> gen
    gen --> java["generated/java\n(Java 26 + Jackson)"]
    gen --> go["generated/go\n(Go 1.27 structs)"]
    examples["examples/**"] --> tests["Conformance &\nE2E Smoke Tests"]
    java --> tests
    go --> tests
```

## Structure

- `schema/ocpi.schema.json` — JSON Schema extracted from the pinned OCPI spec (`go -C tools run ./cmd/ocpi-gen schema`).
- `schema/events.schema.json` — Hand-written domain event envelope and typed event definitions (`BACKWARD_TRANSITIVE` Avro alignment tracked under `X-03`, `ADR-0010`).
- `generated/java/` — Java 26 records, enums, `DomainEvent`, and `OcpiJson` Jackson mapper (`go -C tools run ./cmd/ocpi-gen java`, Gradle `0.1.0`, zero Kotlin).
- `generated/go/` — Go structs, enums, and `ParseEvent` (`go -C tools run ./cmd/ocpi-gen go`, `go.mod`).
- `examples/` — Canonical OCPI and event JSON fixtures used by Java 26 and Go 1.27 conformance and smoke test suites.
- `docs/generation.md` — Generation rules, cardinality semantics, and how to add a new event.

## How to Run

Prerequisites: **Go 1.27+**, **Java 26 (JDK 26 / Temurin)**, and `make`.

```bash
# 1. Fetch the pinned OCPI AsciiDoc specification into .spec/
make spec-checkout

# 2. Regenerate schema/ocpi.schema.json plus Java 26 and Go 1.27 bindings
make generate OCPI_SPEC_DIR=.spec

# 3. Verify generated files match their sources (stale-artifact check)
make check OCPI_SPEC_DIR=.spec
```

To verify Java and Go code generation without fetching `.spec/` (offline):

```bash
make check
```

## How to Test

Run the full verification suite (lint via `go vet`, stale-codegen check, Java 26 conformance tests, Go conformance tests, and end-to-end walking-skeleton smoke tests):

```bash
make check OCPI_SPEC_DIR=.spec
make test OCPI_SPEC_DIR=.spec
```

Run tests without a `.spec/` checkout (skips spec-extraction comparison; runs all tooling, conformance, and E2E smoke tests):

```bash
make check
make test
```

Run only the end-to-end smoke tests:

```bash
go -C tools test -race -v ./cmd/ocpi-gen -run TestEndToEndPipelineSmoke
go -C generated/go test -race -v -run TestEndToEndChargingLifecycleSmoke
```

## CI & Governance

Every pull request runs:
- `.github/workflows/ci.yml` — pinned spec checkout, `make check OCPI_SPEC_DIR=.spec`, and `make test OCPI_SPEC_DIR=.spec` (lint, unit/conformance tests, and E2E smoke tests).
- `.github/workflows/auditor.yml` — `gitleaks` secrets scan, repository hygiene (`forbid-python`), and `ci-approver`.
- `.github/workflows/review.yml` — automated `review / verdict` gate.

`main` is protected; only the CI/CD agent merges after all required checks pass.

## License

Apache-2.0 (OCPI-derived names/shapes remain under CC BY-ND 4.0 structural extraction boundaries).
