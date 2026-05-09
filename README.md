# Medium API (Unofficial)

A self-hosted, speed-first REST API to fetch articles and metadata from Medium.com.

## Quick Start

### Docker (Recommended)

```bash
docker build -t medium-api .
docker run -e API_KEYS=your-secret-key -p 8080:8080 medium-api
```

### Local

```bash
export PATH=$PATH:/usr/local/go/bin

# For headless browser features, install Chromium:
sudo apt install chromium-browser

# Run
API_KEYS=your-secret-key go run ./cmd/server/
```

---

## Architecture: Speed First

The API is designed around a **two-step pattern**:

1. **List endpoints** → return article metadata fast (< 1s) via RSS feeds
2. **Detail endpoint** → return full article content on demand

```
User flow:
  1. GET /api/user/ev/articles        → fast list of 10 articles (metadata)
  2. GET /api/article/@ev/slug-id     → full content for the one you want
```

---

## Authentication

All `/api/*` endpoints require `X-API-Key` header:

```bash
curl -H "X-API-Key: your-key" http://localhost:8080/api/user/ev/articles
```

---

## API Endpoints

### `GET /health`

Health check. No authentication required.

```bash
curl http://localhost:8080/health
```

```json
{"status": "ok"}
```

---

### `GET /api/user/:username/articles`

Get recent articles by a Medium author. Returns **metadata only** (no content).

| Parameter | Type | In | Required | Description |
|-----------|------|-----|----------|-------------|
| `username` | string | path | Yes | Medium username (without @) |

```bash
curl -H "X-API-Key: your-key" http://localhost:8080/api/user/ev/articles
```

**Response** (~0.3-1s):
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
      "image_url": "https://cdn-images-1.medium.com/max/1024/1*NMXyOoeQu3L1ZAXqf8QIYw.jpeg"
    }
  ],
  "page": 1,
  "has_next": false
}
```

---

### `GET /api/articles/tag/:tag`

Get recent articles by tag/topic. Returns **metadata only**.

| Parameter | Type | In | Required | Description |
|-----------|------|-----|----------|-------------|
| `tag` | string | path | Yes | Tag name (e.g., `golang`, `python`, `machine-learning`) |

```bash
curl -H "X-API-Key: your-key" http://localhost:8080/api/articles/tag/golang
```

**Response** (~0.3s):
```json
{
  "articles": [
    {
      "id": "https://medium.com/p/35ec72226406",
      "title": "Understanding Concurrency in Golang",
      "author": {
        "username": "fatoni-ach",
        "name": "Achmad Fatoni"
      },
      "published_at": "2026-05-09T13:01:00Z",
      "tags": ["golang-development", "goroutines", "golang"],
      "url": "https://fatoni-ach.medium.com/understanding-concurrency-in-golang-35ec72226406",
      "image_url": "https://cdn-images-1.medium.com/max/1080/1*y4mir6gQiQVcU66r2k5mDQ.png"
    }
  ],
  "page": 1,
  "has_next": false
}
```

---

### `GET /api/search?q=query`

Search for articles by keyword. Returns **metadata only**.

| Parameter | Type | In | Required | Description |
|-----------|------|-----|----------|-------------|
| `q` | string | query | Yes | Search query |

```bash
curl -H "X-API-Key: your-key" "http://localhost:8080/api/search?q=kubernetes"
```

**Response** (~0.3s):
```json
{
  "articles": [
    {
      "id": "https://medium.com/p/abc123",
      "title": "Kubernetes CrashLoopBackOff: A Debug Guide",
      "author": {
        "username": "johndoe",
        "name": "John Doe"
      },
      "published_at": "2026-05-08T10:00:00Z",
      "tags": ["kubernetes", "devops", "docker"],
      "url": "https://medium.com/@johndoe/kubernetes-crashloopbackoff-abc123"
    }
  ],
  "page": 1,
  "has_next": false
}
```

**How search works:** Treats your query as a tag and fetches the RSS feed for that tag. Multi-word queries are hyphenated (e.g., `machine learning` → `machine-learning`).

---

### `GET /api/article/*id`

Get a single article with **full content**. This is the detail endpoint — use it after finding articles from the list endpoints above.

| Parameter | Type | In | Required | Description |
|-----------|------|-----|----------|-------------|
| `id` | string | path | Yes | Article identifier (see formats below) |

**ID Formats:**

| Format | Example | Speed | Source |
|--------|---------|-------|--------|
| `@username/slug-articleid` | `@ev/making-social-social-again-0126fa5c6ce8` | Fast (~0.3s) | RSS |
| `articleid` (hex ID only) | `0126fa5c6ce8` | Slow (~8-15s) | Headless browser |

```bash
# Fast: includes username (RSS lookup)
curl -H "X-API-Key: your-key" "http://localhost:8080/api/article/@ev/making-social-social-again-0126fa5c6ce8"

# Slow: ID only (headless browser renders the page)
curl -H "X-API-Key: your-key" "http://localhost:8080/api/article/0126fa5c6ce8"
```

**Response (RSS path, ~0.3s):**
```json
{
  "id": "https://medium.com/p/0126fa5c6ce8",
  "title": "Making "Social" Social Again",
  "subtitle": "",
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
  "image_url": "https://cdn-images-1.medium.com/max/1024/1*NMXyOoeQu3L1ZAXqf8QIYw.jpeg",
  "is_paywalled": false
}
```

**Response (Browser path, ~8-15s):**
```json
{
  "id": "0126fa5c6ce8",
  "title": "Making "Social" Social Again",
  "subtitle": "Announcing Mozi",
  "author": {
    "username": "ev",
    "name": "Ev Williams"
  },
  "content": "<full rendered article HTML, 40-50KB>",
  "published_at": "2024-12-12T17:11:33Z",
  "tags": ["Social", "Relationships", "Startups"],
  "reading_time": 8,
  "claps": 0,
  "url": "https://medium.com/p/0126fa5c6ce8",
  "image_url": "https://cdn-images-1.medium.com/...",
  "is_paywalled": false
}
```

**Difference between RSS and Browser responses:**
- Browser gives `reading_time`, richer `tags`, more complete `content`
- RSS is much faster but limited to ~10 most recent articles per user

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
| 400 | Bad Request — missing required parameter |
| 401 | Unauthorized — missing `X-API-Key` header |
| 403 | Forbidden — invalid API key |
| 404 | Not Found — article not in user's recent feed |
| 429 | Too Many Requests — rate limit exceeded |
| 502 | Bad Gateway — Medium unreachable |

---

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | Port |
| `API_KEYS` | *(required)* | Comma-separated valid keys |
| `RATE_LIMIT_PER_MINUTE` | `60` | Per-IP rate limit |
| `CACHE_TTL_SECONDS` | `300` | Default cache duration |
| `CACHE_MAX_SIZE` | `1000` | Max cached items |
| `HTTP_TIMEOUT_SECONDS` | `30` | Upstream request timeout |

---

## Performance

| Endpoint | Response Time | Source |
|----------|--------------|--------|
| `/api/user/:username/articles` | ~0.3-1s | RSS feed |
| `/api/articles/tag/:tag` | ~0.3s | RSS feed |
| `/api/search?q=query` | ~0.3s | RSS feed (tag match) |
| `/api/article/@user/slug` | ~0.3s | RSS feed |
| `/api/article/id` | ~8-15s | Headless Chromium |
| Cached responses | < 10ms | In-memory |

All responses are cached in-memory:
- Article detail: 15 min
- Article lists: 5 min
- Search: 3 min

---

## Data Sources

| Source | When Used | What It Provides |
|--------|-----------|------------------|
| **RSS Feeds** | All list endpoints + article with @username | Title, author, date, tags, full HTML content, image |
| **Headless Browser (Chromium)** | Article by ID only (no username) | Full rendered page, reading time, tags, content |

---

## Typical Usage Pattern

```bash
# 1. Find articles about a topic
curl -H "X-API-Key: key" "localhost:8080/api/articles/tag/golang"

# 2. Get full content for an article you're interested in
#    (use the URL from step 1 to construct the @username/slug path)
curl -H "X-API-Key: key" "localhost:8080/api/article/@username/slug-from-url"

# Or if you only have the article ID:
curl -H "X-API-Key: key" "localhost:8080/api/article/abc123def456"
```

---

## Limitations

- **List endpoints return ~10 articles** (RSS feed limit)
- **Reading time & claps** only available via browser path (article by ID)
- **Paid articles** return only the publicly visible preview with `is_paywalled: true`
- **Browser requests take 8-15s** (cached after first fetch)
- **Search** works by tag matching — not full-text search across all Medium

---

## Docker

```bash
# Build (~280MB image, includes Chromium)
docker build -t medium-api .

# Run
docker run -d \
  -e API_KEYS=key1,key2 \
  -e RATE_LIMIT_PER_MINUTE=100 \
  -p 8080:8080 \
  --name medium-api \
  medium-api
```

---

## Article Metadata Schema (`ArticleMeta`)

Returned by list endpoints (user, tag, search):

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Article identifier |
| `title` | string | Article title |
| `subtitle` | string | Subtitle (if available) |
| `author` | object | `{username, name, image_url}` |
| `published_at` | string | ISO 8601 date |
| `tags` | string[] | Tags/categories |
| `url` | string | Original Medium URL |
| `image_url` | string | Featured image |

## Full Article Schema (`Article`)

Returned by detail endpoint:

| Field | Type | Description |
|-------|------|-------------|
| *all metadata fields above* | | |
| `content` | string | Full article body as HTML |
| `reading_time` | int | Minutes to read (0 if unavailable) |
| `claps` | int | Clap count (0 if unavailable) |
| `is_paywalled` | bool | Whether article is member-only |
