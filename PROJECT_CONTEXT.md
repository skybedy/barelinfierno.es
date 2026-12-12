# Project context

Bar El Infierno is a horror and steampunk themed cocktail bar at Calle El Coronel 8, Los Cristianos, Tenerife. The new goal is a responsive public site with a purpose-built editor for the bar. Spanish is the default language and English is edited independently. The user authorized implementation according to [ARCHITECTURE.md](ARCHITECTURE.md) and [DESIGN_PROPOSAL.md](DESIGN_PROPOSAL.md). The design proposal draws on the nine Nocturne screenshots supplied by the user. Business details and copy remain provisional.

The new application is in `cmd/elinfierno` and `internal/newsite`. It serves Spanish and English hero and section content from SQLite, with authenticated editing forms, visibility controls and basic SEO fields. An uncommitted content pass brings the page closer to the supplied reference screenshots through fuller ES/EN copy, known drink names without invented prices, editable feature cards, contact details and weekly opening hours. It is local and marked `noindex`. The legacy app still lives at the root and remains deployed as the previously authorized protected preview. See [README.md](README.md) for running the new app.

Codex and Antigravity share the local project memory. See [TODO.md](TODO.md) for the current handoff and [START_NEW_CODEX_CHAT.md](START_NEW_CODEX_CHAT.md) for the opening prompt for either tool.

## Legacy prototype

The customer rejected A, B and C. The prototype remains in the workspace while the new project is being planned. Known deployment information below is historical.

- **Stack:** Go `net/http` and `html/template`, embedded JSON content and assets, Tailwind CSS v4 compiled to a static stylesheet, minimal vanilla JS. No database or frontend framework.
- **Routes:** `/` comparison page; `/preview/a` Horror Steampunk; `/preview/b` Neon Inferno; `/preview/c` Cabinet of Curiosities; `?lang=es` for Spanish (English default).
- **Shared data:** `content/en.json` and `content/es.json`; both templates use the same structure and local WebP photos.
- **State:** All three variants, mobile navigation, menu, about, gallery dialog and contact sections implemented. Preview defaults to `127.0.0.1:8080`, with `noindex` headers and metadata. A password-protected customer preview is deployed on barelinfierno.es over Certbot HTTPS by explicit user consent. No Git commit or push.
- **Validation:** `GODEBUG=goindex=0 go test ./...` and `npm run css:build` pass. Local and deployed HTTPS smoke checks returned 200 for all three designs and both languages after authentication; unauthenticated HTTPS redirects to a login page with HTTP 200 after following redirects. Certbot renewal dry run passed. On 2026-12-12, the server-side Basic Auth gate was replaced by a Go form login to support Facebook in-app browsing; preview photos still require a session cookie. Browser screenshot inspection was unavailable because the browser access host was unavailable.

Read `SOURCES.md` before treating any business details or images as cleared for production. See `README.md` for startup.

The architecture review found no SQLite database, content editor, upload flow or Docker configuration. Git is on `main` without a first commit. This review did not change application code.
