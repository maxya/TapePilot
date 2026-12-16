.DEFAULT_GOAL := go-build

.PHONY: dev test test-race lint build go-build compose-check demo-reset install
dev:
	docker compose up --build
install:
	cd web && npm ci
test:
	go test ./...
	cd web && npm test
test-race:
	go test -race ./...
lint:
	test -z "$$(gofmt -l cmd internal tests)"
	go vet ./...
	cd web && npm run check && npm run lint
go-build:
	go build -o bin/tapepilot ./cmd/tapepilot
build: go-build
	cd web && npm run build
compose-check:
	docker compose config --quiet
	docker compose -f compose.yaml -f deploy/compose.storage.yaml config --quiet
demo-reset:
	@set -eu; fixture=$$(mktemp -d /tmp/tapepilot-demo.XXXXXXXX); \
	  TAPEPILOT_BROWSER_FIXTURE_DIR="$$fixture" TAPEPILOT_BROWSER_ORIGIN=http://127.0.0.1:8787 \
	    go test -count=1 -run '^TestCreateBrowserFixture$$' ./cmd/tapepilot; \
	  printf 'Demo configuration: %s/config.json\nLocal admin password file: %s/password\n' "$$fixture" "$$fixture"

.PHONY: native native-check compose-readonly-check image-inventory image-scan test-e2e test-lifecycle
native:
	./scripts/build-native.sh
native-check:
	./scripts/build-native-check-unit.sh
compose-readonly-check:
	TAPEPILOT_NST_DEVICE=/dev/nst-fixture TAPEPILOT_TAPE_GID=12345 TAPEPILOT_LOCK_DIR=/tmp/tapepilot-fixture-locks TAPEPILOT_SOURCE_DIR=/tmp/tapepilot-fixture-source docker compose -f compose.yaml -f deploy/compose.readonly.yaml config --quiet
image-inventory:
	./scripts/image-inventory.sh "$(IMAGE)" "$(REPORT_DIR)"
image-scan:
	./scripts/image-scan.sh "$(REPORT_DIR)"
test-e2e:
	cd web && npm run test:e2e
test-lifecycle:
	python3 scripts/test-compose-lifecycle.py
	python3 scripts/test-lan-compose.py
	python3 scripts/test-independent-recovery.py
	python3 scripts/test-native-lifecycle.py
