# EV_PNC_ocpi-model

Canonical OCPI 2.3.0-shaped domain model, domain event schemas, and Go 1.27 code generator producing **Java 26** and **Go 1.27** bindings for the **EV_PNC** platform (`ADR-0012 rev 0.5`, `ADR-0021`).

## 1. Point of View and value pitch

- **Point of view:** `EV_PNC_ocpi-model` is the platform's Published Language (`components_v2_1.csv`: `I=0.00`, `A=0.85`) — an abstraction-only shared kernel that insulates 20+ downstream components from vendor protocol churn and server release cycles.
- **Business value:** Guarantees that roaming hubs (`Hubject`, `GIREVE`, `ECHX`), bilateral CPOs, pricing, payments, loyalty, invoicing, and analytics all compute over one unambiguous definition of sessions, CDRs, tariffs, money, and time — preventing billing rounding drift and cross-squad schema misunderstandings.
- **Product value:** Provides deterministic Go `1.27` schema extraction and type generation (`tools/cmd/ocpi-gen`) into zero-Kotlin Java `26` records/Jackson mappers (`generated/java/`) and Go `1.27` structs (`generated/go/`) verified against canonical JSON fixtures (`examples/`).

## 2. Exposed services and contracts

The table below reflects the repository manifest state. CI fails if it drifts once manifest automation (`PLT-71` / `PLT-75`) is enabled after the `PLT-76` two-repo pilot.

| Service | Interface (REST / event / MCP) | Version | Exposure (public / partner / internal) | Spec (Swagger / OpenAPI / AsyncAPI / MCP) | ASP catalog |
|---|---|---|---|---|---|
| none — published language schema & codegen library only (`ocpi-model`) | schemas (`schema/ocpi.schema.json`, `schema/events.schema.json`) & Java/Go bindings | `0.1.0` | internal | [schema/ocpi.schema.json](schema/ocpi.schema.json), [schema/events.schema.json](schema/events.schema.json) | gated on `PLT-76` pilot |

## 3. ASP registration (Api-Souq-Plus)

- **Manifest:** none yet — manifest filename (`api-manifest.yaml` / `.api-manifest.yaml`) and schema are governed by `PLT-70` and the `PLT-76` two-repo pilot.
- **Last registered:** not yet registered — ASP catalog integration and automated README badge updates are gated on the `PLT-76` pilot (`EV_PnC_Consent_contracts` + one runtime service); bulk pushes across 81 repositories are prohibited.
- **How it stays current:** Once `PLT-76` lands, a GitHub App scoped exclusively to `COPUR/Api-Souq-Plus` (no cross-repo write PATs) will register contract schemas on push to `main` and on release tags idempotently, without bulk-pushing to 81 repositories.

## 4. Architecture Vision (BDAT)

- **Vision last reviewed:** `2026-12-04 Europe/Istanbul` — Drafted under `ROA-46` (`application-architect`); pending layer-owner reviews — Business: `business-architect`; Data: `data-architect`; Application: `application-architect`; Technology: `technology-architect`; Pipeline: `cicd-devsecops`. Next review due `2027-06-02` (180-day target-4 cadence).
- **ADRs and diagrams:** [ADR-0001 Translate at the edge](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/adr/0001-translate-at-the-edge.md), [ADR-0010 Event contracts](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/architecture/kafka-backend/adr/0010-event-contracts-and-topic-conventions.md), [ADR-0012 rev 0.5 Runtime](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/architecture/kafka-backend/adr/0012-runtime-and-frameworks.md), [ADR-0021 Zero-Python](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/adr/0021-zero-python-enterprise-stack-guardrail.md), and [Generation rules](docs/generation.md).

```mermaid
flowchart LR
    Spec["Pinned OCPI Spec\n(tools/ocpi-spec-pin.json)"] --> Gen["Go 1.27 Codegen\n(tools/cmd/ocpi-gen)"]
    Events["schema/events.schema.json"] --> Gen
    Gen --> Schema["schema/ocpi.schema.json"]
    Gen --> Java["generated/java\n(Java 26 + Jackson 2.19.2)"]
    Gen --> Go["generated/go\n(Go 1.27 structs)"]
    Examples["examples/ (OCPI + Event fixtures)"] --> Conformance["Java & Go Conformance Tests"]
    Java --> Conformance
    Go --> Conformance
```

### 4.1 Business (owner: business-architect)

- **Current state:** Captures the canonical eMSP domain vocabulary (locations, EVSEs, tariffs, tokens, sessions, CDRs, grants) and domain event fixtures (`cdr-received`, `grant-changed`, `session-started/updated/ended`, `token-authorize-requested/decided`) shared across all EV_PNC squads.
- **Target vision:** Reach depth `4` (`business-depth-map.md`) with clear Published Language governance (`M-02` semver + ADR rules for every breaking change) and zero vendor-specific business leakage (`DP-3`).
- **Gaps:** `Money` (integer minor units + ISO currency) and `EventTime` (UTC instant) value objects (`DP-8`, `M-01`) and formal semver release publication (`M-02`) are still pending; domain brief/glossary links are concentrated in `EV_PNC_docs`.

### 4.2 Data (owner: data-architect)

- **Current state:** Maintains JSON Schema definitions (`schema/ocpi.schema.json`, `schema/events.schema.json`) and canonical fixtures (`examples/events/*.json`, `examples/ocpi/*.json`) enforcing strict schema conformance across Java and Go tests.
- **Target vision:** Authoritative Avro `.avsc` schemas (`ADR-0010`) for all 22 Kafka topics registered in Apicurio Registry under `BACKWARD_TRANSITIVE` compatibility, with `ce_id`/`traceparent`/`dataclass` envelope constants and `DP-5` PII-free lint checks.
- **Gaps:** Avro `.avsc` schemas (`X-03` for `P1-07` and remaining topics in `topics.csv`) and `Money`/`EventTime` typed schema primitives (`DP-8`) are not yet generated/published here (`M-01`).

### 4.3 Application (owner: application-architect)

- **Current state:** Highest-stability component in the entire platform (`components_v2_1.csv`: `ocpi-model`, `Ca=23 Ce=0 I=0.00 A=0.85 D'=0.15`), keeping zero runtime Spring/Kafka dependencies (`ADR-0014` CRP/SAP compliance). Generates Java `26` records (`DomainEvent`, `OcpiJson` with `jackson-databind:2.19.2`) and Go `1.27` structs (`ParseEvent`).
- **Target vision:** Publish versioned Maven (`maven-publish` in `generated/java/build.gradle`) and Go module tags consumed by all Java/Go services, plus consumer-driven schema tests (`DP-4`).
- **Gaps:** Downstream services (`ocpi-emsp`, `hub-gateway`, `payments`, `invoicing`, `loyalty`) do not yet import published `com.evpnc:ocpi-model` artifacts (`M-01` / `M-02`); `README` walking-skeleton smoke tests live in open PR `#5` (`feat/roa-3-walking-skeleton-for-ev-pnc-ocpi-model`).

### 4.4 Technology (owner: technology-architect; cicd-devsecops for the pipeline)

- **Current state:** Go `1.27` (`tools/go.mod`) code generator + Java `26` (`options.release.set(26)`, `-Xlint:all -Werror`, `jackson-databind:2.19.2`, `junit-bom:5.12.2`, Gradle wrapper) + Go `1.27` generated package. Python bindings were removed under `ADR-0021`. CI runs `.github/workflows/ci.yml`, `EV_PNC_infra-modules@f00e29f8` (`forbid-python: true`, `gitleaks`), and `review / verdict` pinned to `36e19a31` (`req-id-pattern: ""`).
- **Target vision:** Automated `ocpi-gen` drift checks, Apicurio `BACKWARD_TRANSITIVE` registry CI gate (`X-03`), Checkstyle/JaCoCo `>= 85%` on `generated/java`, and tagged Maven/Go releases (`M-02`).
- **Gaps:** `generated/java/build.gradle` lacks Checkstyle and JaCoCo; Apicurio schema compatibility CI integration (`X-03`) and Maven package registry publishing remain open.

## 5. Domain position, rules, KPIs and compliance

- **Domain position:** `Roaming / Canonical OCPI & Event Model` (`EV_PNC_ocpi-model`, Supporting / Shared Kernel Published Language, target depth `4`). Downstream dependents (`Ca=23` in `components_v2_1.csv`): every EV_PNC service API and deployable (`ocpi-emsp`, `hub-gateway`, `policy-engine`, `pricing`, `payments`, `plugcharge`, `telemetry`, `planner`, `loyalty`, `invoicing`, `simulator`, `pilot-analytics`). Zero outbound dependencies (`Ce=0`).
- **Key business rules:**
  - `DP-3` / `ADR-0001`: One canonical OCPI 2.3.0-shaped model inside; vendor/hub shapes stop at edge adapters.
  - `DP-4` / `ADR-0010`: Additive schema evolution (`BACKWARD_TRANSITIVE`); breaking changes require a new topic `.v2` and dual-schema migration window (`M-02`).
  - `DP-5` / `ADR-0013`: No direct PII (VIN, plate, national ID, PAN, phone, email) in canonical event payloads; pseudonymous references only.
  - `DP-8`: Money as integer minor units + ISO currency; time as UTC instant (`Money` & `EventTime`).
- **KPIs:** Indirect enabler for `KPI-1`–`KPI-7` and `K9` (shared canonical layer readiness in [go-no-go.md](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/pilot/go-no-go.md)).
- **Regulatory notes:** `KVKK Law No. 6698` (`DP-5` pseudonymous event schemas); OCPI structural names/types remain subject to CC BY-ND 4.0 boundaries (no copied spec prose).
- **Requirements:** [EV_PNC_docs `01-principles.md`](https://github.com/COPUR/EV_PNC_docs/blob/main/docs/architecture/kafka-backend/01-principles.md) (`DP-3`, `DP-4`, `DP-5`, `DP-8`), [docs/generation.md](docs/generation.md), and [BACKLOG.md](BACKLOG.md) (`M-01`, `M-02`).
- **Business-depth rating:** `3` (Target `4`) — last reviewed `2026-12-04 Europe/Istanbul` by `application-architect` (`ROA-46`, pending `business-architect` and remaining BDAT layer-owner reviews). Next pass due `2027-06-02`.

## Structure

- [schema/ocpi.schema.json](schema/ocpi.schema.json) — JSON Schema extracted from the pinned OCPI spec (`go -C tools run ./cmd/ocpi-gen schema`).
- [schema/events.schema.json](schema/events.schema.json) — Domain event envelope and typed event definitions.
- `generated/java/` — Java 26 records, enums, `DomainEvent`, and `OcpiJson` Jackson mapper (`go -C tools run ./cmd/ocpi-gen java`).
- `generated/go/` — Go structs, enums, and `ParseEvent` (`go -C tools run ./cmd/ocpi-gen go`).
- [examples/README.md](examples/README.md) — Canonical OCPI and event JSON fixtures used by Java 26 and Go 1.27 conformance suites.
- [docs/generation.md](docs/generation.md) — Generation rules, cardinality semantics, and how to add a new event.

## Verification

```bash
make check OCPI_SPEC_DIR=.spec
make test OCPI_SPEC_DIR=.spec
```

## License

Apache-2.0 (OCPI-derived names/shapes remain under CC BY-ND 4.0 structural extraction boundaries).
