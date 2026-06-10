# Agent Instructions

This is the HN Randomizer app — a Go web server serving a vanilla JS SPA.

## Structure
- `cmd/srv/main.go` — Entry point
- `srv/server.go` — HTTP server + API handler
- `srv/static/` — Frontend SPA (HTML, CSS, JS)
- `srv.service` — systemd unit file

## Key decisions
- No frontend build step — vanilla HTML/CSS/JS
- No database — stateless, proxies Algolia HN API
- Random story selection uses pagination for better distribution
- Deploy: `make deploy` builds binary to /home/exedev/srv and restarts systemd
