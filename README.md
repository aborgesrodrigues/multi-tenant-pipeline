# Multi-Tenant Pipeline

Simple HTTP service for ingesting tenant events into Postgres, with Prometheus metrics.

## Features

- Health check endpoint
- Single event ingestion
- Batch event ingestion (up to 500 events per request)
- Duplicate detection for the same `event_id` in the last 24h
- Request correlation via `X-Request-ID`
- Prometheus metrics at `/metrics`

## API

- `GET /v1/health`
- `POST /v1/events`
- `POST /v1/events/batch`
- `GET /metrics`

Allowed `event_type` values:

- `page_view`
- `product_click`
- `add_to_cart`
- `purchase`

## Event payload

```json
{
  "event_id": "8a7a82c5-a8ce-43f7-9539-eb1778b4d80e",
  "tenant_id": "tenant-a",
  "user_id": "user-1",
  "session_id": "session-1",
  "event_type": "page_view",
  "properties": "{\"source\":\"web\"}",
  "occurred_at": "2026-04-26T03:00:00Z",
  "schema_version": "v1"
}
```

For batch ingestion:

```json
{
  "events": [
    {
      "event_id": "8a7a82c5-a8ce-43f7-9539-eb1778b4d80e",
      "tenant_id": "tenant-a",
      "user_id": "user-1",
      "session_id": "session-1",
      "event_type": "page_view",
      "properties": "{\"source\":\"web\"}",
      "occurred_at": "2026-04-26T03:00:00Z",
      "schema_version": "v1"
    }
  ]
}
```

## Environment variables

Use `.env.example` as a reference:

- `POSTGRES_USER`
- `POSTGRES_PASSWORD`
- `POSTGRES_DB`
- `POSTGRES_PORT`
- `DB_HOST`

## Running locally

```bash
cp .env.example .env
make start
```

The service runs on `http://localhost:8080`.

Support services only (DB + Prometheus):

```bash
make support
```

Stop all containers:

```bash
make stop
```

## Tests

```bash
make test
```

## Not implemented yet

- Per-tenant rate limiting
- Saving NDJSON files to disk
- Integration tests

## Use of AI

I used AI to help design approaches related to Bigtable and BigQuery, as I am not familiar with them.
