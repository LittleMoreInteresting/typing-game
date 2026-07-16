.PHONY: api build run test clean docker help

# Go related variables
GOTEST=go test -v -count=1
GOBUILD=go build -o bin/

# Proto related
PROTOC=protoc
PROTO_INCLUDE=third_party
PROTOC_INCLUDE=/d/dev_tools/protoc/include

# Help
help:
	@echo "TypeMaster Backend - Go Kratos"
	@echo ""
	@echo "Usage:"
	@echo "  make api      - Compile protobuf files"
	@echo "  make build    - Build the server binary"
	@echo "  make run      - Run the server"
	@echo "  make test     - Run tests"
	@echo "  make clean    - Clean build artifacts"
	@echo "  make docker   - Build Docker image"
	@echo "  make tidy     - Run go mod tidy"

# Compile protobuf files
api:
	$(PROTOC) \
		--proto_path=api \
		--proto_path=$(PROTO_INCLUDE) \
		--proto_path=$(PROTOC_INCLUDE) \
		--go_out=api --go_opt=paths=source_relative \
		--go-http_out=api --go-http_opt=paths=source_relative \
		--go-grpc_out=api --go-grpc_opt=paths=source_relative \
		api/typemaster/v1/auth.proto \
		api/typemaster/v1/text.proto \
		api/typemaster/v1/score.proto
	$(PROTOC) \
		--proto_path=internal/conf \
		--proto_path=$(PROTO_INCLUDE) \
		--proto_path=$(PROTOC_INCLUDE) \
		--go_out=internal/conf --go_opt=paths=source_relative \
		internal/conf/conf.proto
	@echo "Proto compilation done!"

# Build the server
build:
	$(GOBUILD) ./cmd/server
	@echo "Build done!"

# Run the server
run:
	go run ./cmd/server -conf configs

# Run tests
test:
	$(GOTEST) ./internal/biz/...

# Clean build artifacts
clean:
	rm -rf bin/

# Docker build
docker:
	docker build -t typemaster-backend .

# Go mod tidy
tidy:
	go mod tidy
	@echo "Dependencies tidied!"
