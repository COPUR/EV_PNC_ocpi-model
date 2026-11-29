# OCPI_SPEC_DIR: checkout of COPUR/ocpi at the commit in tools/ocpi-spec-pin.json
OCPI_SPEC_DIR ?= ../ocpi
# the test targets cd into generated/*, so a relative path would resolve there
OCPI_SPEC_ABS = $(abspath $(OCPI_SPEC_DIR))

.PHONY: generate check test spec-checkout

generate:
	python3 tools/ocpi_to_schema.py --spec $(OCPI_SPEC_DIR)
	python3 tools/gen_java.py
	python3 tools/gen_go.py
	tools/gen_python.sh

check:
	python3 tools/ocpi_to_schema.py --spec $(OCPI_SPEC_DIR) --check
	python3 tools/gen_java.py --check
	python3 tools/gen_go.py --check
	tools/gen_python.sh --check

test:
	cd generated/python && OCPI_SPEC_DIR=$(OCPI_SPEC_ABS) uv run --extra test python -m pytest -q
	cd generated/java && OCPI_SPEC_DIR=$(OCPI_SPEC_ABS) ./gradlew test --no-daemon -q
	cd generated/go && OCPI_SPEC_DIR=$(OCPI_SPEC_ABS) go vet ./... && go test ./...

# fetch the pinned spec commit into ./.spec
spec-checkout:
	rm -rf .spec && git init -q .spec
	git -C .spec fetch -q --depth 1 https://github.com/COPUR/ocpi $$(python3 -c "import json;print(json.load(open('tools/ocpi-spec-pin.json'))['commit'])")
	git -C .spec checkout -q FETCH_HEAD
