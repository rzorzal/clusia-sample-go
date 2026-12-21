# clusia-sample-go

A small URL shortener on Go's `net/http`, with no dependencies. Links live in memory.

| Route | What it does |
| --- | --- |
| `GET /health` | Liveness check |
| `POST /links` | `{ "url": "https://…", "slug": "optional" }` → `201` with the link; without a `slug`, a URL that was already shortened returns its existing link with `200` |
| `GET /links/{slug}` | The link and its visit count |
| `GET /r/{slug}` | `302` redirect to the link's URL |

```sh
PORT=8080 go run .          # or: docker compose up --build
curl -s localhost:8080/links -d '{"url":"https://go.dev"}'
go test ./...
```
