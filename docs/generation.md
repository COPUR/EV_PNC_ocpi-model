# How the model is built

```
OCPI spec (COPUR/ocpi @ pinned commit)
   └─ tools/cmd/ocpi-gen schema ──▶ schema/ocpi.schema.json   (generated)
schema/events.schema.json                                      (hand-written, references the above)
   ├─ tools/cmd/ocpi-gen java   ──▶ generated/java/.../ocpimodel/  (Java 26 records/enums + Jackson)
   └─ tools/cmd/ocpi-gen go     ──▶ generated/go/                  (Go structs/enums + encoding/json)
```

`make generate` rebuilds everything, `make check` fails if a generated file is stale, `make test` runs all Go and Java 26 conformance and schema suites. CI runs all checks against a checkout of the pinned spec commit (`ADR-0021` zero-Python).

## Rules

- Never hand-edit `schema/ocpi.schema.json` or anything under `generated/*/src` or `generated/go/*.go`. Change the tool, the pin or `events.schema.json`.
- **Licence.** The OCPI text is CC BY-ND 4.0. The extractor copies names, types, lengths, cardinalities and enum values, not descriptions, notes or examples, and each definition carries `x-ocpi-spec` pointing to the spec file. The spec's example files are read from the pinned checkout at test time, not copied. Counsel should confirm this reading (card P0-04).
- **Cardinality.** `1` and `+` are required, `?` and `*` optional. Optional fields may be absent; an explicit `null` is accepted by the generated types but not by the schema.
- **Open enums** (connector type, token type, and so on) are plain strings (or Go `string` aliases). Known values are listed under `examples` in the schema.
- **Dates** stay strings matching the OCPI pattern (a trailing `Z` is optional in OCPI). Events always carry `Z`.
- **Extensions.** Hub-specific data without a canonical field goes under `extensions.<namespace>` on CDR, Session or Token. When two services need the same extension field it moves into the model by ADR.
- **Spec examples that disagree with the spec's own tables** are listed with reasons in `tools/internal/schema/schema_test.go` (`specKnownBad`); the test fails when one of them starts to conform, so the list cannot go stale.

## Adding an event

1. Add the definition to `schema/events.schema.json` as `allOf: [EventEnvelope, {...}]` with an `event_type` const equal to its name.
2. Add `examples/events/<kebab-name>.json` and the matching assertion in `ConformanceTest.java` and `conformance_test.go`.
3. `make generate && make check && make test`, then an ADR and a CHANGELOG line.
