# Bar El Infierno

The new bilingual Go and SQLite application is being built in `cmd/elinfierno` and `internal/newsite`. See [ARCHITECTURE.md](ARCHITECTURE.md) and [DESIGN_PROPOSAL.md](DESIGN_PROPOSAL.md). The old A/B/C preview is preserved below for historical reference.

## New site in progress

```sh
GODEBUG=goindex=0 go run ./cmd/elinfierno
```

Open `http://127.0.0.1:8090/` for Spanish, `/en/` for English. The first editing path is `/admin/`. Create an administrator from a terminal with `GODEBUG=goindex=0 go run ./cmd/elinfierno create-admin editor`. The command prompts for a password and stores an Argon2id hash in `data/elinfierno.db`. To start with Compose, run `docker compose up --build` and create the administrator with `docker compose run --rm app create-admin editor`. The SQLite database is in the named volume.

The new app currently covers the editable hero, SEO text, five editable sections, feature cards, a menu with categories and shared EUR prices, contact details and weekly opening hours. The initial menu shows five names from the earlier source register without prices or ingredient claims. Section visibility is shared between languages, while each language's text is edited separately. Current events, media and date-specific opening exceptions are upcoming. The content is provisional. The site is bound to loopback in local Go mode and Compose publishes only on loopback. All responses are marked `noindex`. The old private preview remains separate in the root Go command and on the server.

## Legacy design previews

Three MVP previews for the cocktail bar in Los Cristianos. One Go server serves shared EN/ES content, local photos and separate A/B/C templates. A protected customer review is deployed; public release is pending photo rights and owner-approved details.

## Run

```bash
npm ci
npm run css:build
GODEBUG=goindex=0 go run .
```

Open <http://127.0.0.1:8080/> to compare designs, or go directly to `/preview/a`, `/preview/b` and `/preview/c`. Add `?lang=es` for Spanish. `ADDR=127.0.0.1:8090` changes the listener. The compiled `static/css/site.css` is included in the project, so Go runs without Node for ordinary previewing. The `GODEBUG` setting works around a broken standard-library index in the local Go installation; a healthy Go installation should run with `go run .`.

## Structure

- `main.go` — Go HTTP server, embedded files and security headers.
- `content/en.json`, `content/es.json` — all visitor-facing content and photo metadata.
- `templates/a.html`, `templates/b.html`, `templates/c.html` — separate visual variants.
- `templates/index.html` — local comparison page.
- `static/css/input.css` — Tailwind source and variant-specific styles; `site.css` is generated.
- `static/js/site.js` — mobile navigation and gallery dialog.
- `static/images/` — optimized authentic bar photos for private preview only.

## Checks

```bash
GODEBUG=goindex=0 go test ./...
npm run css:build
```

The local preview is bound to loopback by default and tagged `noindex`. A **password-protected private customer preview** is deployed on `https://barelinfierno.es/preview/a`, `/preview/b` and `/preview/c` by explicit owner authorization. A Go login form protects every preview and image; login details and the signing key are deliberately not stored in this repository. Do not remove authentication or make the preview public until photo rights and business details are confirmed. See [SOURCES.md](SOURCES.md) and [TODO.md](TODO.md).

## VPS preview

`deploy/` contains the Nginx vhost, systemd unit and a Certbot deploy hook. The Go binary runs only on `127.0.0.1:18083`; Nginx terminates HTTPS, and Go shows a cookie-based login form that works in in-app browsers. `PREVIEW_REQUIRE_AUTH=1` in the systemd unit prevents starting the deployed service without its private `/etc/barelinfierno-preview.env` configuration. Certbot issued the `barelinfierno.es` certificate and its renewal dry run passed. After future code changes, rebuild a static Linux binary and update `/opt/barelinfierno-preview/barelinfierno-preview`, then restart `barelinfierno-preview.service`. Keep the login configuration and TLS key only on the server.
