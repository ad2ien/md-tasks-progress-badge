# ============================================================
# Stage 1: Build the Go binary
# ============================================================
FROM golang:1.25.11-bookworm AS builder

WORKDIR /app

# Cache dependencies (layer separation for speed)
COPY go-docker.mod ./go.mod
RUN go mod tidy

# Copy the rest of the source code
COPY . .

# Build a statically-linked binary (no CGO, stripped, no symbols)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /app/md-tasks-progress-badge ./cmd/main.go

# ============================================================
# Stage 2: Minimal runtime image
# ============================================================
FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.source="https://github.com/ad2ien/md-tasks-progress-badge"
LABEL org.opencontainers.image.description="Markdown tasks progress badge server"
LABEL org.opencontainers.image.licenses="MIT"

# Copy the binary from the builder stage
COPY --from=builder /app/md-tasks-progress-badge /md-tasks-progress-badge

# The server respects the PORT env variable (default 1983)
EXPOSE 1983

ENTRYPOINT ["/md-tasks-progress-badge"]
