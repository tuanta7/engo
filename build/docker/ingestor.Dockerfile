FROM golang:1.27.5-alpine3.24 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY cmd/ingestor ./cmd/ingestor
COPY internal ./internal
COPY pkg ./pkg
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ingestor ./cmd/ingestor

FROM alpine:3.24
RUN apk add --no-cache ca-certificates
COPY --from=build /out/ingestor /usr/local/bin/ingestor
USER nobody
ENTRYPOINT ["/usr/local/bin/ingestor"]
