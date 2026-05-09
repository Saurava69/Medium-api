# Medium API (Unofficial)

A self-hosted REST API to fetch articles and metadata from Medium.com. Pure Go, no browser dependencies, no Medium credentials required.

## Quick Start

### Local

```bash
export PATH=$PATH:/usr/local/go/bin

# Run (creates medium-api.db automatically)
ADMIN_TOKEN=your-secret go run ./cmd/server/
```

### Docker

```bash
docker build -t medium-api .
docker run -d \
  -e ADMIN_TOKEN=your-secret \
  -v ./data:/data \
  -e DB_PATH=/data/medium-api.db \
  -p 8080:8080 \
  medium-api
```

---

## API Key Management

API keys are stored in SQLite. Use admin endpoints to create and manage them.

### Create a key

```bash
curl -X POST http://localhost:8080/admin/keys \
  -H "Authorization: Bearer your-secret" \
  -H "Content-Type: application/json" \
  -d '{"name": "my-app"}'
```

Response:
```json
{
  "id": 1,
  "key": "mk_a1b2c3d4e5f6...",
  "name": "my-app",
  "created_at": "2026-05-09T14:48:15Z",
  "is_active": true,
  "usage_count": 0
}
```

### Create a key with expiry

```bash
curl -X POST http://localhost:8080/admin/keys \
  -H "Authorization: Bearer your-secret" \
  -H "Content-Type: application/json" \
  -d '{"name": "temp-key", "expires_in": "720h"}'
```

### Use the key

```bash
curl -H "X-API-Key: mk_a1b2c3d4e5f6..." http://localhost:8080/api/user/ev/articles
```

---

## Admin Endpoints

All admin endpoints require `Authorization: Bearer <ADMIN_TOKEN>` header.

| Method | Path | Description |
|--------|------|-------------|
| POST | `/admin/keys` | Create a new API key |
| GET | `/admin/keys` | List all keys with usage stats |
| PUT | `/admin/keys/:id/revoke` | Revoke a key (keeps record) |
| DELETE | `/admin/keys/:id` | Permanently delete a key |

---

## API Endpoints

All `/api/*` endpoints require `X-API-Key` header.

### `GET /health`

Health check. No auth required.

```bash
curl http://localhost:8080/health
# {"status": "ok"}
```

---

### `GET /api/user/:username/articles`

Get recent articles by a Medium author (metadata only, no content).

```bash
curl -H "X-API-Key: mk_..." http://localhost:8080/api/user/ev/articles
```

Response:
```json
{
  "articles": [
    {
      "id": "https://medium.com/p/0126fa5c6ce8",
      "title": "Making "Social" Social Again",
      "author": {
        "username": "ev",
        "name": "Ev Williams"
      },
      "published_at": "2024-12-12T17:11:33Z",
      "tags": ["social", "startups", "relationships"],
      "url": "https://ev.medium.com/making-social-social-again-0126fa5c6ce8",
      "image_url": "https://cdn-images-1.medium.com/max/1024/1*example.jpeg"
    }
  ],
  "page": 1,
  "has_next": false
}
```

---

### `GET /api/articles/tag/:tag`

Get recent articles by tag.

```bash
curl -H "X-API-Key: mk_..." http://localhost:8080/api/articles/tag/golang
```

---

### `GET /api/search?q=query`

Search articles by keyword. Works by treating your query as a tag (multi-word queries are hyphenated).

```bash
curl -H "X-API-Key: mk_..." "http://localhost:8080/api/search?q=machine-learning"
```

---

### `GET /api/article/*id`

Get a single article with full HTML content.

| Format | Example |
|--------|---------|
| `@username/slug-articleid` | `@ev/making-social-social-again-0126fa5c6ce8` |

```bash
curl -H "X-API-Key: mk_..." "http://localhost:8080/api/article/@ev/making-social-social-again-0126fa5c6ce8"
```

Response:
```json
{
  "id": "https://medium.com/p/0126fa5c6ce8",
  "title": "Making "Social" Social Again",
  "author": {
    "username": "ev",
    "name": "Ev Williams"
  },
  "content": "<figure><img src=\"...\"/>...</figure><p>Full article HTML...</p>",
  "published_at": "2024-12-12T17:11:33Z",
  "tags": ["social", "startups", "relationships"],
  "reading_time": 0,
  "claps": 0,
  "url": "https://ev.medium.com/making-social-social-again-0126fa5c6ce8",
  "image_url": "https://cdn-images-1.medium.com/max/1024/1*example.jpeg",
  "is_paywalled": false
}
```

---

## Typical Usage

```bash
# 1. Create an API key
curl -X POST localhost:8080/admin/keys \
  -H "Authorization: Bearer your-secret" \
  -H "Content-Type: application/json" \
  -d '{"name": "my-app"}'

# 2. List articles by user
curl -H "X-API-Key: mk_..." localhost:8080/api/user/docseuss/articles

# 3. Get full content (use URL from step 2 to construct the path)
curl -H "X-API-Key: mk_..." "localhost:8080/api/article/@docseuss/some-slug-abc123"
```

---

## Error Responses

```json
{
  "error": "human-readable message",
  "code": 401,
  "details": "additional context (optional)"
}
```

| Code | Meaning |
|------|---------|
| 400 | Bad request — missing required parameter |
| 401 | Unauthorized — missing or invalid auth |
| 403 | Forbidden — invalid or revoked API key |
| 404 | Not found — article not in user's recent feed |
| 429 | Too many requests — rate limit exceeded |
| 502 | Bad gateway — Medium unreachable |

---

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | Server port |
| `ADMIN_TOKEN` | *(required)* | Bearer token for admin endpoints |
| `DB_PATH` | `medium-api.db` | SQLite database path |
| `RATE_LIMIT_PER_MINUTE` | `60` | Per-IP rate limit |
| `CACHE_TTL_SECONDS` | `300` | Cache TTL |
| `CACHE_MAX_SIZE` | `1000` | Max cached entries |
| `HTTP_TIMEOUT_SECONDS` | `30` | Upstream request timeout |

---

## Performance

| Endpoint | Response Time |
|----------|--------------|
| List/search endpoints | ~0.3-1s |
| Article detail | ~0.3-1s |
| Cached responses | < 10ms |

All responses cached in-memory (default 5 min TTL, max 1000 entries).

---

## Limitations

- **~10 articles per request** — RSS feed limit per user/tag
- **Reading time & claps** not available (would require scraping, blocked by Cloudflare)
- **Paid articles** return only the publicly visible preview with `is_paywalled: true`
- **Search** matches by tag — not full-text search across Medium

---

## Data Source

Uses Medium's public RSS feeds (`medium.com/feed/@username`, `medium.com/feed/tag/...`). No Medium authentication or API keys required. No headless browser needed.
