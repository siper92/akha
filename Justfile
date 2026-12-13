set shell := ["bash", "-cu"]

bin := "./_env/bin/akha"
be_config := "config.be.yaml"
wk_config := "config.wk.yaml"
hello := "./_env/examples/akha/hello.ak"

default:
    @just --list

### container

[group('up')]
up:
    docker start akha_platform.dev 2>/dev/null || docker run -d \
      --name akha_platform.dev \
      -v "{{justfile_directory()}}:/platform" \
      -w /platform \
      akha_platform.dev

[group('up')]
down:
    docker stop akha_platform.dev 2>/dev/null || true

[group('dev')]
dev: up
    docker exec -it akha_platform.dev bash

### build and test

[group('dev')]
build:
    mkdir -p ./_env/bin
    go build -o {{bin}} ./cmd/akha

[group('dev')]
test:
    go test ./...

[group('dev')]
test-lang:
    go test ./lang/...

[group('dev')]
lint:
    go vet ./...
    gofmt -l .

[group('dev')]
tidy:
    go mod tidy

### utils
[group('utils')]
source-map out="./_env/.dev_cache/":
    rm -rf {{out}}*.goyml
    go run ./cmd/utils/main.go source-map --path ./cmd/akha --output {{out}} --with-private
    go run ./cmd/utils/main.go source-map --path ./internal --output {{out}} --with-private
    go run ./cmd/utils/main.go source-map --path ./lang --output {{out}} --with-private
    go run ./cmd/utils/main.go source-map --path ./platform --output {{out}} --with-private

[group('utils')]
flow-map out="./projects/flow_gen/_env/.dev_cache/":
    go run ./cmd/utils/main.go source-map --path ./projects/flow_gen --output {{out}} --with-private

### cleanup

[group('clean')]
clean:
    rm -rf ./bin

[group('clean')]
clean-cache:
    rm -rf ./_env/.cache
