# 🎲 HN Randomizer

One great Hacker News discussion, zero decision fatigue.

A simple SPA that serves up a random Hacker News story with active discussion. Solves the "I want to browse HN but I'm overwhelmed by choices" problem.

## Features

- **Random story selection** from a large pool of well-discussed articles
- **Configurable filters**: time range, minimum comments, minimum points, topic search
- **Clean, minimal UI** that works great on mobile
- **Dark mode** support (follows system preference)
- Two-click flow: hit the button → read the article or join the discussion

## Stack

- **Backend**: Go — proxies the Algolia HN Search API, picks a random story
- **Frontend**: Vanilla HTML/CSS/JS — no framework, no build step
- **API**: [HN Algolia Search API](https://hn.algolia.com/api)

## Running locally

```bash
make run
```

Server starts on http://localhost:8000.

## Deploying

```bash
make deploy
```

Builds the binary and restarts the systemd service.

## API

### `GET /api/random-story`

Returns a random HN story matching the given filters.

**Query params:**
| Param | Default | Description |
|-------|---------|-------------|
| `timeRange` | `90` | How many days back to look |
| `minComments` | `30` | Minimum number of comments |
| `minPoints` | `50` | Minimum point score |
| `query` | _(empty)_ | Topic search term matched against story titles |

**Response:**
```json
{
  "objectID": "12345",
  "title": "Example Story",
  "url": "https://example.com",
  "author": "user",
  "points": 500,
  "numComments": 200,
  "createdAt": "2026-01-01T00:00:00Z",
  "hnUrl": "https://news.ycombinator.com/item?id=12345"
}
```
