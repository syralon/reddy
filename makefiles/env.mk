TOOLS := \
	go:1.23 \
	goctl:1.7.0 \
	protoc:26.1 \
	protoc-gen-go:v1.35.0 \
	protoc-gen-go-grpc:1.5.0 \
	protoc-gen-openapiv2:v2.26.0 \
	protoc-gen-grpc-gateway:v2.26.0 \
	golangci-lint:2.5.0 \
	gofumpt:v0.8.0 \
	gci:0.13.7 \
	gofmt:- \
	goimports:- \
	wire:- \


.PHONY: env
# check develop tools version
env:
	@status=0; \
	GREEN='\033[0;32m'; RED='\033[0;31m'; RESET='\033[0m'; \
	printf "%-25s %-12s Result\n" "Tool" "Version"; \
	printf "%s\n" "-------------------------------------------------------------"; \
	for item in $(TOOLS); do \
	  	tool=$$(echo $$item | cut -d: -f1); \
        required=$$(echo $$item | cut -d: -f2); \
		if ! command -v $$tool >/dev/null 2>&1; then \
			printf "$$RED%-25s %-12s ✗ FAIL command not found$$RESET\n" "$$tool" "unknown"; \
			status=1; continue; \
		fi; \
		if [ "$$required" = "-" ]; then \
			printf "$$GREEN%-25s %-12s ✓ OK$$RESET\n" "$$tool" "$$required"; \
			continue; \
		fi; \
		case "$$tool" in \
			go) version=$$($$tool version | awk '{print $$3}' | sed 's/go//');; \
			goctl) version=$$($$tool --version | awk '{print $$3}' | sed 's/,//');; \
			buf) version=$$($$tool --version);; \
			golangci-lint) version=$$($$tool --version | awk '{print $$4}' | sed 's/,//');; \
			gofumpt) version=$$($$tool --version | awk '{print $$1}');; \
			gci) version=$$($$tool --version | awk '{print $$3}' | sed 's/go//');; \
			*) version=$$($$tool --version | awk '{print $$2}' | sed 's/,//');; \
		esac; \
		if [ "$$(printf '%s\n' "$$required" "$$version" | sort -V | head -n1)" = "$$required" ]; then \
			printf "$$GREEN%-25s %-12s ✓ OK (>= %s)$$RESET\n" "$$tool" "$$version" "$$required"; \
		else \
			printf "$$RED%-25s %-12s ✗ FAIL require >= %s$$RESET\n" "$$tool" "$$version" "$$required"; \
			status=1; \
		fi; \
	done; \
	printf "%s\n" "-------------------------------------------------------------"; \
	exit $$status
