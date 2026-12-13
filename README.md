# Bar El Infierno

The new bilingual Go and SQLite application is being built in `cmd/elinfierno` and `internal/newsite`. See [ARCHITECTURE.md](ARCHITECTURE.md) and [DESIGN_PROPOSAL.md](DESIGN_PROPOSAL.md). The root Go command serves the Spanish and English versions of the supplied design.

## Local bilingual design preview

```sh
ADDR=127.0.0.1:8081 GODEBUG=goindex=0 go run .
```

Open `http://localhost:8081/` for Spanish or `http://localhost:8081/en/` for English. The language switch links the embedded [Spanish](index.html) and [English](en/index.html) pages. They share [css/style.css](css/style.css) and [js/main.js](js/main.js). Restart the server after editing those files. Preview authentication applies when configured.

## New site in progress

```sh
GODEBUG=goindex=0 go run ./cmd/elinfierno
```

Open `http://127.0.0.1:8090/` for Spanish, `/en/` for English. The first editing path is `/admin/`. Create an administrator from a terminal with `GODEBUG=goindex=0 go run ./cmd/elinfierno create-admin editor`. The command prompts for a password and stores an Argon2id hash in `data/elinfierno.db`. To start with Compose, run `docker compose up --build` and create the administrator with `docker compose run --rm app create-admin editor`. The SQLite database is in the named volume.

The new app currently covers the editable hero, SEO text, five editable sections, feature cards, a menu with categories and shared EUR prices, contact details and weekly opening hours. The initial menu shows five names from the earlier source register without prices or ingredient claims. Section visibility is shared between languages, while each language's text is edited separately. Current events, media and date-specific opening exceptions are upcoming. The content is provisional. The site is bound to loopback in local Go mode and Compose publishes only on loopback. All responses are marked `noindex`. The old private preview remains separate in the root Go command and on the server.

## Retired legacy previews

The local A/B/C templates and styles were removed on 2026-12-13 at the user's request. The root Go command retains authentication and source content. The old routes `/preview/{variant}` return 410 after authentication locally and on the VPS. Source photos remain for private review.

The SQLite application at port 8090 renders a neutral content skeleton with usable editing forms. Run `npm run css:build` to rebuild the preview login's minimal stylesheet.

## Checks

```bash
GODEBUG=goindex=0 go test ./...
npm run css:build
```

The local preview is bound to loopback by default and tagged `noindex`. A **password-protected private customer preview** of the bilingual design is deployed on `https://barelinfierno.es/` (Spanish) and `https://barelinfierno.es/en/` (English) by explicit owner authorization. A Go login form protects every page, asset and image; login details and the signing key are deliberately not stored in this repository. Do not remove authentication or make the preview public until photo rights and business details are confirmed. See [SOURCES.md](SOURCES.md) and [TODO.md](TODO.md).

## VPS preview

`deploy/` contains the Nginx vhost, systemd unit and a Certbot deploy hook. The Go binary runs only on `127.0.0.1:18083`; Nginx terminates HTTPS, and Go shows a cookie-based login form that works in in-app browsers. `PREVIEW_REQUIRE_AUTH=1` in the systemd unit prevents starting the deployed service without its private `/etc/barelinfierno-preview.env` configuration. Certbot issued the `barelinfierno.es` certificate and its renewal dry run passed. After future code changes, rebuild a static Linux binary and update `/opt/barelinfierno-preview/barelinfierno-preview`, then restart `barelinfierno-preview.service`. Keep the login configuration and TLS key only on the server.
