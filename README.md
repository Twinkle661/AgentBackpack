# AgentBackpack

## Docker Compose

Build and start the REST API:

```sh
docker compose -f compose.example.yaml up -d --build
curl http://127.0.0.1:8080/inventory
```

The API is published on localhost port 8080. SQLite data is persisted in the
`agentbackpack-data` named volume at `/app/data/data.db`. The container runs as
UID/GID `10001:10001`; a fresh named volume inherits the data directory ownership.
If using a host directory instead, make it writable by that UID/GID first.

The image includes `config.yaml`. Customize the environment variables in the
Compose example or uncomment its read-only configuration mount. The image sets
`AGENTBACKPACK_ROOT=/app` and `AGENTBACKPACK_REST_ADDR=0.0.0.0:8080`, overriding
those YAML settings so the data volume and container networking work by default.

```sh
docker compose -f compose.example.yaml logs -f
docker compose -f compose.example.yaml down
```

`down` preserves the database; `down -v` deletes the named volume and its data.

## MCP over HTTP

The default `-mode api` serves both REST and MCP Streamable HTTP on port 8080.
Use `http://agentbackpack:8080/mcp` from a container on the same Docker network,
or `http://127.0.0.1:8080/mcp` through the example's published port.
Select Streamable HTTP in your MCP client (not legacy SSE).
The HTTP transport is stateless; the database persists tool data.

An ordinary `curl /mcp` GET returns 405; use an MCP POST to check initialization:

```sh
curl http://agentbackpack:8080/mcp \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"curl","version":"1.0"}}}'
```

After updating the source in an existing Compose stack, rebuild with
`docker compose up -d --build agentbackpack`. Keep the default command; `-mode mcp`
selects stdio instead. The endpoints have no authentication; keep access within
your trusted network or configure authentication at your reverse proxy.

## MCP over stdio

After building the image, an MCP client can launch it with the following command
(keep stdin open with `-i`, without allocating a TTY):

```sh
docker run --rm -i \
  --mount type=volume,source=agentbackpack-mcp-data,target=/app/data \
  agentbackpack:local -mode mcp
```

This example uses its own persistent database volume. The image entrypoint also
accepts `-config /path/to/config.yaml` for a custom mounted configuration.
