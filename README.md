# EV_PNC_ocpi-model

Canonical OCPI 2.3.0-shaped domain model and event schemas for the EV_PNC platform, with generated bindings for **Java 26**, **Go**, and **Python** (zero Kotlin per `ADR-0012 rev 0.4`).

## Structure

- `schema/ocpi.schema.json` — JSON Schema extracted from the pinned OCPI spec (`tools/ocpi_to_schema.py`).
- `schema/events.schema.json` — Hand-written domain event envelope and typed event definitions (Apicurio `BACKWARD_TRANSITIVE` Avro schema alignment tracked under `X-03`, `ADR-0010`).
- `generated/java/` — Java 26 records, enums, `DomainEvent`, and `OcpiJson` Jackson mapper (`tools/gen_java.py`, Gradle `0.1.0`, zero Kotlin).
- `generated/go/` — Go structs, enums, and `ParseEvent` (`tools/gen_go.py`, `go.mod`).
- `generated/python/` — Pydantic v2 models (`tools/gen_python.sh`, `ev-pnc-ocpi-model`).
- `examples/` — Canonical OCPI and event JSON fixtures used by all three language conformance suites.
- `docs/generation.md` — Generation rules, cardinality semantics, and how to add a new event.

## Verification

```bash
PYTHONDONTWRITEBYTECODE=1 python3 tools/gen_java.py --check
PYTHONDONTWRITEBYTECODE=1 python3 tools/gen_go.py --check
cd generated/java && ./gradlew clean test --no-daemon
cd generated/go && go vet ./... && go test ./...
cd generated/python && uv run --extra test python -m pytest -q
```

## License

Apache-2.0 (OCPI-derived names/shapes remain under CC BY-ND 4.0 structural extraction boundaries).
