
GO := "docker run -it --init --rm -v $(pwd):/app -w /app -p 1983:1983 -v go-cache:/go/pkg/mod -v go-build-cache:/root/.cache/go-build golang:1.25.11-bookworm go"
GOLINT := "docker run -it --init --rm -v $(pwd):/app -w /app -p 1983:1983 -v go-cache:/go/pkg/mod -v go-build-cache:/root/.cache/go-build golangci/golangci-lint"

setup:
	{{GO}} mod download

run:
	{{GO}} run ./cmd/main.go

test:
	{{GO}} test ./...

vet:
	{{GO}} vet ./...

lint:
	{{GOLINT}} golangci-lint run

fmt:
	{{GO}} fmt ./...

tidy:
	{{GO}} mod tidy

check: test vet lint

smoke url:
	@BASE_URL={{url}} PROGRESS_PATH="" ./scripts/smoke.sh
