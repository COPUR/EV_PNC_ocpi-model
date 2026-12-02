# EV_PNC_ocpi-model

Canonical OCPI 2.3.0-shaped domain model and event schemas for the EV_PNC platform, with Go 1.27 code generation (`tools/cmd/ocpi-gen`) and generated bindings for **Java 26** and **Go 1.27** (`ADR-0012 rev 0.5` & `ADR-0021`: zero Python, zero Kotlin).

## Structure

- `schema/ocpi.schema.json` — JSON Schema extracted from the pinned OCPI spec (`go -C tools run ./cmd/ocpi-gen schema`).
- `schema/events.schema.json` — Hand-written domain event envelope and typed event definitions (`BACKWARD_TRANSITIVE` Avro alignment tracked under `X-03`, `ADR-0010`).
- `generated/java/` — Java 26 records, enums, `DomainEvent`, and `OcpiJson` Jackson mapper (`go -C tools run ./cmd/ocpi-gen java`, Gradle `0.1.0`, zero Kotlin).
- `generated/go/` — Go structs, enums, and `ParseEvent` (`go -C tools run ./cmd/ocpi-gen go`, `go.mod`).
- `examples/` — Canonical OCPI and event JSON fixtures used by Java 26 and Go 1.27 conformance suites.
- `docs/generation.md` — Generation rules, cardinality semantics, and how to add a new event.

## Verification

```bash
make check OCPI_SPEC_DIR=.spec
make test OCPI_SPEC_DIR=.spec
```

## License

Apache-2.0 (OCPI-derived names/shapes remain under CC BY-ND 4.0 structural extraction boundaries).
