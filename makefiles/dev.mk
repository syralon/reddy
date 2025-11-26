.PHONY: proto
proto:
	cd proto && proto-registry run --force

.PHONY: fmt
fmt:
	golangci-lint fmt
	buf format -w .

.PHONY: lint
lint:
	GOWORK=off golangci-lint run


.PHONY: lint-fix
lint-fix:
	GOWORK=off golangci-lint run --fix


.PHONY: config
# generate config
config:
	protoc -I . --go_out=paths=source_relative:. internal/config/config.proto