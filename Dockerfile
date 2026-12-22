FROM --platform=$BUILDPLATFORM golang:1.26.12 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal/ ./internal/
ARG VERSION=dev
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/agentbackpack . \
    && mkdir -p /out/data

FROM scratch

# Runtime user. Defaults to the first regular user on NixOS (1000:users).
# Override with --build-arg UID=... --build-arg GID=...
ARG UID=1000
ARG GID=100

WORKDIR /app
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/agentbackpack /app/agentbackpack
COPY --from=build --chown=${UID}:${GID} /out/data/ /app/data/
COPY config.yaml /app/config.yaml

ENV AGENTBACKPACK_CONFIG=/app/config.yaml \
    AGENTBACKPACK_ROOT=/app \
    AGENTBACKPACK_REST_ADDR=0.0.0.0:8080

USER ${UID}:${GID}
EXPOSE 8080
ENTRYPOINT ["/app/agentbackpack"]
CMD ["-mode", "api"]
