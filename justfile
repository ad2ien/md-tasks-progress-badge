
GO := "docker run -it --init --rm -v $(pwd):/app -w /app -p 1983:1983 -v go-cache:/root/go/pkg/mod -v go-build-cache:/root/.cache/go-build golang:1.26.4-bookworm go"

setup:
	{{GO}} mod download

run:
	{{GO}} run ./cmd/main.go

test:
	{{GO}} test ./...

vet:
	{{GO}} vet ./...

fmt:
	{{GO}} fmt ./...

tidy:
	{{GO}} mod tidy

check: test vet

smoke:
	@test -n "$(BASE_URL)" || (echo "BASE_URL is required"; exit 1)
	bash ./scripts/smoke.sh
