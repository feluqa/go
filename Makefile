HOST_TARGET ?= .

.PHONY: web package manifest test sync security buildguard check

web:
	FELUQA_OUT_DIR="$(CURDIR)/panel/dist" npm --prefix frontend run build

package:
	npm --prefix frontend run build:plugin

manifest:
	feluqa-framework manifest:build

test:
	go build ./...
	go vet ./...
	go test ./...
	npm --prefix frontend run typecheck
	npm --prefix frontend run test:renderers
	npm --prefix frontend run test:conformance

sync:
	node frontend/scripts/sync-package-versions.mjs "$$(jq -r .version feluqa.json)"

security:
	node frontend/npm-report.mjs --no-enrich --strict --source frontend

buildguard:
	feluqa-framework buildguard "$(HOST_TARGET)"

check: buildguard sync security test web
	git diff --exit-code panel/dist
	go run ./sdk/cmd/feluqa-gen -dir . -output zz_feluqa_extensions_gen.go -check
	feluqa-framework manifest:build
