# AgentBackpack

A small persistent "backpack" for an AI agent: an **inventory** of named
items (with a limited **hotbar**) and a multi-currency **wallet**. It is
served over a JSON REST API and as MCP tools (Streamable HTTP or stdio),
backed by SQLite. Every change requires a `note` explaining why and is
recorded in a change log.

## Concepts

**Inventory.** Each item has a unique `name`, a `quantity` (≥ 1), a
`description` and an `in_hotbar` flag. The hotbar holds at most
`inventory.hotbar_slots` items; putting an item into a full hotbar fails
with `409`. Setting an item's quantity to `0` removes it. Names cannot be
changed.

**Wallet.** One balance per ISO 4217 currency code (case-insensitive,
stored upper-case). Amounts are always written as **major-unit strings**:

| currency | decimals | examples |
|---|---|---|
| most (GBP, EUR, USD…) | up to 2 | `"12.30"`, `"12.3"`, `"5"` (= 5.00) |
| JPY, KRW, … | 0 | `"1230"` |
| KWD, BHD, OMR, … | up to 3 | `"1.500"`, `"1.5"` |

No symbols, commas or exponents; more decimals than the currency allows is
rejected. Balances may be negative. A balance that reaches exactly zero is
removed. Internally amounts are integer minor units.

## Configuration

`config.yaml` (paths relative to the file); every key can be overridden by
an environment variable:

| key | env | default |
|---|---|---|
| `root` | `AGENTBACKPACK_ROOT` | `.` (DB at `<root>/data/data.db`) |
| `debug` | `AGENTBACKPACK_DEBUG` | `false` |
| `rest.addr` | `AGENTBACKPACK_REST_ADDR` | `127.0.0.1:8080` |
| `auth.token` | `AGENTBACKPACK_AUTH_TOKEN` | — |
| `auth.token_file` | `AGENTBACKPACK_AUTH_TOKEN_FILE` | — |
| `auth.disabled` | `AGENTBACKPACK_AUTH_DISABLED` | `false` |
| `inventory.hotbar_slots` | `AGENTBACKPACK_HOTBAR_SLOTS` | `3` |

The config file location is `-config` or `AGENTBACKPACK_CONFIG`. Unknown
keys are an error.

**Authentication.** HTTP mode requires `Authorization: Bearer <token>` on
every route except `GET /healthz`, and refuses to start without a token
(≥ 16 characters) unless `auth.disabled: true`. Generate one with
`openssl rand -hex 32`. stdio mode needs no token.

**Debug mode** turns on debug logs and additionally exposes the
destructive reset (`POST /admin/reset`, MCP `admin_reset`). These do not
exist when `debug` is false.

## REST API

JSON keys are snake_case. Writes take `note` in the body (or `?note=` for
DELETE). Errors look like
`{"error": {"kind": "invalid|not_found|conflict|internal", "message": "..."}}`
with status 400 / 404 / 409 / 500; 401 for a bad token.

| method & path | body | success |
|---|---|---|
| `GET /inventory/items` | | `200 {"items": [...]}` |
| `POST /inventory/items` | `{name, quantity, description, in_hotbar?, note}` | `201 {"item": {...}}` |
| `GET /inventory/items/{name}` | | `200 {"item": {...}}` |
| `PATCH /inventory/items/{name}` | `{in_hotbar?, quantity?, description?, note}` | `200 {"item": {...}, "removed": bool}` |
| `DELETE /inventory/items/{name}?note=...` | | `204` |
| `GET /inventory/hotbar` | | `200 {"items": [...], "slots": 3}` |
| `GET /inventory/logs?limit=50` | | `200 {"logs": [...]}` (newest first) |
| `GET /wallet/balances` | | `200 {"balances": [...]}` |
| `GET /wallet/balances/{currency}` | | `200 {"balance": {...}}` |
| `PUT /wallet/balances/{currency}` | `{amount, note, force?}` | `200 {"balance": {...}}` |
| `POST /wallet/balances/{currency}/add` | `{delta, note}` | `200 {"balance": {...}, "removed": bool}` |
| `POST /wallet/balances/{currency}/deduct` | `{delta, note}` | `200 {"balance": {...}, "removed": bool}` |
| `GET /wallet/logs?limit=50` | | `200 {"logs": [...]}` (signed deltas) |
| `POST /admin/reset` *(debug)* | `{target: "inventory"\|"wallet", note}` | `204` |
| `GET /healthz` *(no auth)* | | `200 ok` |

`PUT` on an existing balance needs `"force": true`. `add`/`deduct` take a
positive `delta` and need an existing balance.

```sh
TOKEN=...
curl -H "Authorization: Bearer $TOKEN" http://127.0.0.1:8080/inventory/items
curl -H "Authorization: Bearer $TOKEN" -X POST http://127.0.0.1:8080/inventory/items \
  -d '{"name":"rope","quantity":1,"description":"10 m of hemp rope","note":"bought at the market"}'
curl -H "Authorization: Bearer $TOKEN" -X PUT http://127.0.0.1:8080/wallet/balances/GBP \
  -d '{"amount":"20","note":"starting money"}'
```

## MCP tools

`inventory_list`, `inventory_hotbar`, `inventory_get`, `inventory_put`,
`inventory_update`, `inventory_drop`, `inventory_logs`,
`wallet_list`, `wallet_get`, `wallet_set`, `wallet_add`, `wallet_deduct`,
`wallet_logs`, and `admin_reset` in debug mode. Inputs and outputs use the
same shapes as the REST API; results are JSON objects.

**Streamable HTTP** at `/mcp` (stateless; the default `-mode api` serves
REST and MCP on the same port). Configure your client with the URL and an
`Authorization: Bearer <token>` header. A plain `GET /mcp` returns 405;
to check initialisation:

```sh
curl http://127.0.0.1:8080/mcp \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"curl","version":"1.0"}}}'
```

**stdio**: `agentbackpack -mode mcp`, or with Docker (keep stdin open with
`-i`, no TTY):

```sh
docker run --rm -i \
  --mount type=volume,source=agentbackpack-mcp-data,target=/app/data \
  ghcr.io/twinkle661/agentbackpack:latest -mode mcp
```

## Running

```sh
go run . -config config.yaml            # needs auth configured, see above
go test ./...
```

Prebuilt images (amd64, arm64) are published to GHCR on every push to `main`,
as `latest` and `sha-<commit>`:

```sh
export AGENTBACKPACK_AUTH_TOKEN=$(openssl rand -hex 32)
docker run -d --name agentbackpack -p 127.0.0.1:8080:8080 \
  -e AGENTBACKPACK_AUTH_TOKEN \
  -v agentbackpack-data:/app/data \
  ghcr.io/twinkle661/agentbackpack:latest
```

Docker Compose, using the same image:

```sh
export AGENTBACKPACK_AUTH_TOKEN=$(openssl rand -hex 32)
docker compose -f compose.example.yaml up -d
curl -H "Authorization: Bearer $AGENTBACKPACK_AUTH_TOKEN" http://127.0.0.1:8080/inventory/items
docker compose -f compose.example.yaml logs -f
docker compose -f compose.example.yaml pull      # update: pull, then `up -d` again
docker compose -f compose.example.yaml down      # keeps data; `down -v` deletes it
```

The image runs as UID/GID `1000:100` by default (change with
`--build-arg UID=... --build-arg GID=...`; the UID maps directly to the
host user) and stores the database in the `agentbackpack-data` volume at
`/app/data/data.db`. The data directory must be writable by that user. It sets
`AGENTBACKPACK_ROOT=/app` and `AGENTBACKPACK_REST_ADDR=0.0.0.0:8080`. If
you bind-mount a host directory instead of the named volume, make it
writable by that UID first. Build with `--build-arg VERSION=...` to stamp
the version.

## Layout

```
main.go             composition root: config → store → domain → transports
internal/config     config file + environment
internal/store      SQLite open + per-module migrations (schema_migrations)
internal/apperr     error kinds (invalid / not_found / conflict)
internal/money      currency codes, amount parsing and formatting
internal/inventory  inventory domain + schema
internal/wallet     wallet domain + schema
internal/rest       REST handlers
internal/mcptool    MCP tools
internal/server     HTTP assembly: auth, /mcp, /healthz, cross-origin protection
```

Dependencies only point downward; the domain packages do not import
config, store or any transport. Schema changes are appended as new
migration steps in the domain package; never edit an existing step.

## License

[MIT](LICENSE)
