FROM golang:1.26.6 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal/ ./internal/
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/agentbackpack . \
    && mkdir -p /out/data

FROM scratch

WORKDIR /app
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/agentbackpack /app/agentbackpack
COPY --from=build --chown=10001:10001 /out/data/ /app/data/
COPY config.yaml /app/config.yaml

ENV AGENTBACKPACK_CONFIG=/app/config.yaml \
    AGENTBACKPACK_ROOT=/app \
    AGENTBACKPACK_REST_ADDR=0.0.0.0:8080

USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/app/agentbackpack"]
CMD ["-mode", "api"]
