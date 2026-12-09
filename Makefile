.PHONY: web package test check

web:
	npm --prefix frontend run build

package:
	npm --prefix frontend run build:plugin

test:
	go build ./...
	go vet ./...
	go test ./...
	npm --prefix frontend run typecheck

check: test web
	git diff --exit-code panel/dist
