.PHONY: test lint demo check hooks
export GOTOOLCHAIN=local
export GOCACHE?=/tmp/sentinel-go-cache

test:
	go test -race ./...
lint:
	@test -z "$$(gofmt -l cmd internal)" || (echo 'Run gofmt'; exit 1)
	go vet ./...
demo:
	go run ./cmd/sentinel-controller
check: lint test
hooks:
	git config core.hooksPath .githooks

.PHONY: local-demo
local-demo:
	bash scripts/local-demo.sh
