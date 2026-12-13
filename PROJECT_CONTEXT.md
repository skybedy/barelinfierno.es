# Project context

Bar El Infierno is a horror and steampunk themed cocktail bar. The new goal is a responsive public site with a purpose-built editor for the bar. Spanish is the default language and English is edited independently. On 2026-12-13 the user supplied a Gemini Canvas export as the basis for both design and content, then requested Spanish and English versions, the Bar El Infierno name, EUR demo prices and an address change. The standalone bilingual reference lives in [index.html](index.html) (Spanish) and [en/index.html](en/index.html) (English), sharing [css/style.css](css/style.css) and [js/main.js](js/main.js). Calle El Coronel 8, Los Cristianos, Tenerife is the working address from [SOURCES.md](SOURCES.md). The reference uses Tailwind CSS from its CDN, Google Fonts and Font Awesome. Its menu, EUR prices (converted from the Czech demo) and opening hours are demo content and its reservations are simulated in the browser. The Go/SQLite application and its independent ES/EN content are separate.

The new application is in `cmd/elinfierno` and `internal/newsite`. It serves Spanish and English hero and section content from SQLite, with authenticated editing forms, visibility controls and basic SEO fields. Commit `d188d66` adds fuller ES/EN copy, known drink names without invented prices, editable feature cards, contact details and weekly opening hours. It is local and marked `noindex`. The current local preview runs through Compose on `127.0.0.1:8090`. The legacy app still lives at the root and remains deployed as the previously authorized protected preview. See [README.md](README.md) for running the new app.

The local root Go command embeds the Spanish (`/`) and English (`/en/`) design pages and serves them at [localhost:8081](http://localhost:8081/) when started with `ADDR=127.0.0.1:8081`. On 2026-12-13, by explicit user consent, this protected bilingual preview was also deployed to `https://barelinfierno.es/` and `https://barelinfierno.es/en/`, replacing the retired A/B/C routes (which now return HTTP 410 after login) while preserving existing preview authentication and `noindex`.

Codex and Antigravity share the local project memory. See [TODO.md](TODO.md) for the current handoff and [START_NEW_CODEX_CHAT.md](START_NEW_CODEX_CHAT.md) for the opening prompt for either tool.

## Legacy prototype

The customer rejected A, B and C. The local A/B/C templates, comparison design, styles and gallery/navigation JS were removed on 2026-12-13. Legacy preview routes now return 410 behind the existing authentication gate locally and on `barelinfierno.es`. The new app uses a neutral content skeleton; the database, editor and source photos remain. Known deployment information below is historical.

- **Stack:** Go `net/http` and `html/template`, embedded JSON content and assets, Tailwind CSS v4 compiled to a static stylesheet, minimal vanilla JS. No database or frontend framework.
- **Routes:** `/` comparison page; `/preview/a` Horror Steampunk; `/preview/b` Neon Inferno; `/preview/c` Cabinet of Curiosities; `?lang=es` for Spanish (English default).
- **Shared data:** `content/en.json` and `content/es.json`; both templates use the same structure and local WebP photos.
- **State:** All three variants, mobile navigation, menu, about, gallery dialog and contact sections implemented. Preview defaults to `127.0.0.1:8080`, with `noindex` headers and metadata. A password-protected customer preview is deployed on barelinfierno.es over Certbot HTTPS by explicit user consent. No Git commit or push.
- **Validation:** `GODEBUG=goindex=0 go test ./...` and `npm run css:build` pass. Local and deployed HTTPS smoke checks returned 200 for all three designs and both languages after authentication; unauthenticated HTTPS redirects to a login page with HTTP 200 after following redirects. Certbot renewal dry run passed. On 2026-12-12, the server-side Basic Auth gate was replaced by a Go form login to support Facebook in-app browsing; preview photos still require a session cookie. Browser screenshot inspection was unavailable because the browser access host was unavailable.

Read `SOURCES.md` before treating any business details or images as cleared for production. See `README.md` for startup.

The architecture review found no SQLite database, content editor, upload flow or Docker configuration. Git is on `main` without a first commit. This review did not change application code.
