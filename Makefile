.PHONY: web package manifest test sync check

web:
	npm --prefix frontend run build

package:
	npm --prefix frontend run build:plugin

manifest:
	./build-manifest.sh

test:
	go build ./...
	go vet ./...
	go test ./...
	npm --prefix frontend run typecheck
	npm --prefix frontend run test:renderers

# Only catalog owner package.json files are versioned; nested packages inherit metadata.
sync:
	npm --prefix frontend pkg set version="$$(jq -r .version feluqa.json)"
	node frontend/scripts/sync-package-versions.mjs "$$(jq -r .version feluqa.json)"

check: sync test web
	git diff --exit-code panel/dist
	./build-manifest.sh
