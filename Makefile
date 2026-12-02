OCPI_SPEC_DIR ?=

.PHONY: spec-checkout generate check test

spec-checkout:
	rm -rf .spec && git init -q .spec
	git -C .spec fetch -q --depth 1 https://github.com/COPUR/ocpi $$(go -C tools run ./cmd/ocpi-gen spec-commit)
	git -C .spec checkout -q FETCH_HEAD

generate:
	@test -n "$(OCPI_SPEC_DIR)" || (echo "set OCPI_SPEC_DIR to a checkout of the pinned spec (or run make spec-checkout)" >&2; exit 2)
	go -C tools run ./cmd/ocpi-gen schema --spec "$(abspath $(OCPI_SPEC_DIR))"
	go -C tools run ./cmd/ocpi-gen java
	go -C tools run ./cmd/ocpi-gen go

check:
	@if [ -n "$(OCPI_SPEC_DIR)" ]; then go -C tools run ./cmd/ocpi-gen schema --spec "$(abspath $(OCPI_SPEC_DIR))" --check; fi
	go -C tools run ./cmd/ocpi-gen java --check
	go -C tools run ./cmd/ocpi-gen go --check

test:
	cd tools && OCPI_SPEC_DIR="$(if $(OCPI_SPEC_DIR),$(abspath $(OCPI_SPEC_DIR)),)" go vet ./... && OCPI_SPEC_DIR="$(if $(OCPI_SPEC_DIR),$(abspath $(OCPI_SPEC_DIR)),)" go test -race -v ./...
	cd generated/java && OCPI_SPEC_DIR="$(if $(OCPI_SPEC_DIR),$(abspath $(OCPI_SPEC_DIR)),)" ./gradlew --no-daemon test
	cd generated/go && OCPI_SPEC_DIR="$(if $(OCPI_SPEC_DIR),$(abspath $(OCPI_SPEC_DIR)),)" go vet ./... && go test -race -v ./...
