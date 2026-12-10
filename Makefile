.PHONY: web package manifest test sync security check

web:
	npm --prefix frontend run build

package:
	npm --prefix frontend run build:plugin

manifest:
	./feluqa-tools.sh manifest:build

test:
	go build ./...
	go vet ./...
	go test ./...
	npm --prefix frontend run typecheck
	npm --prefix frontend run test:renderers

sync:
	node frontend/scripts/sync-package-versions.mjs "$$(jq -r .version feluqa.json)"

security:
	node frontend/npm-report.mjs --no-enrich --strict --source frontend

check: sync security test web
	git diff --exit-code panel/dist
	go run ./sdk/cmd/feluqa-gen -dir . -output zz_feluqa_extensions_gen.go -check
	./feluqa-tools.sh manifest:build
