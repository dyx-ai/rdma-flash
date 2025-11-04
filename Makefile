.PHONY: help
help: ## Display this help.
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

.PHONY: prober
prober: ## Build prober binary file
	go mod tidy
	GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o bin/llm-prober ./llm-prober/prober.go

.PHONY: puller
puller: ## Build puller binary file
	go mod tidy
	GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o bin/llm-puller ./llm-puller/puller.go

.PHONY: pusher
pusher: ## Build pusher binary file
	go mod tidy
	GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o bin/llm-pusher ./llm-pusher/pusher.go

.PHONY: syncer
syncer: ## Build syncer binary file
	go mod tidy
	GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o bin/llm-syncer ./llm-syncer/syncer.go

.PHONY: agent
agent: ## Build agent binary file
	go mod tidy
	GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o bin/llm-rtrans-agent llm-rtrans-agent/fooagent.go