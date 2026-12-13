# Decisions

## 2026-12-13 — Nasazení chráněné dvojjazyčné předlohy na VPS

Na výslovný pokyn uživatele byla na `https://barelinfierno.es/` (ES) a `https://barelinfierno.es/en/` (EN) přes SCP nasazena nová statická Linux binárka kořenového náhledového serveru (`/opt/barelinfierno-preview/barelinfierno-preview`, záloha předchozí verze `barelinfierno-preview.bak-20261213`). Stávající formulářové přihlášení (`PREVIEW_REQUIRE_AUTH=1`) a `noindex, nofollow` zůstávají beze změny aktivní; zrušené trasy `/preview/a`, `/preview/b` a `/preview/c` po přihlášení vracejí HTTP 410.

## 2026-12-13 — Dva jazyky a orientační ceny v eurech

Chráněná předloha nabízí španělštinu na `/` a samostatný anglický obsah na `/en/`. Přepínač je v hlavičce obou stránek. Původní ukázkové ceny jsou přepočtené z CZK na EUR a zaokrouhlené na nejbližších 0,50 €. [Referenční kurz ECB z 11. 12. 2026](https://www.ecb.europa.eu/stats/exchange/eurofxref/shared/pdf/2026/12/20261211.pdf#page=1)

## 2026-12-13 — Španělská předloha jako místní úvodní stránka

Kořenový Go server obsluhuje španělskou předlohu na `/` a její CSS a JS na relativních cestách. Na místním portu 8081 tak nahradila oznámení o zrušených návrzích. Stávající přihlášení chrání stránku i soubory předlohy, když je zapnuté. Aplikace Go/SQLite na portu 8090 zatím používá vlastní šablonu.

## 2026-12-13 — Přímý převod předlohy do španělštiny

Uživatel určil dodaný export jako základ designu i obsahu. První převod zachovává strukturu a přímo překládá českou předlohu, přejmenovává bar a používá pracovní adresu z projektových podkladů. Ukázkové ceny zůstávají v českých korunách. Fiktivní kontakty původního baru byly odebrány.

## 2026-12-13 — Samostatná statická předloha

Podle zadání byl export Gemini Canvas vyčištěn a rozdělen do `index.html`, `css/style.css` a `js/main.js`. Předloha používá Tailwind CDN s dodanou konfigurací, Google Fonts, Font Awesome a SVG z exportu. Zachovává český ukázkový obsah a používá nativní dialog pro rezervaci. Formuláře simulují dokončení rezervace lokálně. Napojení na Go/SQLite zůstává samostatný krok.

## 2026-12-13 — Reset grafických návrhů

Uživatel požádal o odstranění všech dosavadních grafických návrhů a dodá HTML obsahující styly jako nový základ. Lokální varianty A/B/C i vzhled nové aplikace jsou zrušeny. Zachována je technická architektura, obsah, administrace a zdrojové fotografie. Nový vlastní design se před dodáním HTML nevytváří. Změna se nenasazuje na VPS a neruší ochranu historického zákaznického náhledu. Toto rozhodnutí nahrazuje předchozí schválení vizuálního směru.

## 2026-12-12 — Obsah inspirovaný screenshoty

Po upozornění uživatele byl doplněn obsah odpovídající bohatosti referenční stránky. Úvod, představení baru, karty atmosféry a nápojový lístek používají původní ES/EN texty pro El Infierno. Pět názvů nápojů pochází z dřívějšího seznamu v `SOURCES.md`; ceny a složení zůstávají prázdné. Karty a texty se editují v administraci. Shisha, rezervace a konkrétní filmové postavy čekají na potvrzení, zda patří do skutečné nabídky baru.

## 2026-12-12 — Implementace a místní commity povoleny

Uživatel schválil pokračování podle návrhu architektury a vizuálního návrhu a výslovně požádal o průběžné commity pro předání do Antigravity. První commit `03ce2f8` uchovává historické náhledy a projektovou paměť. Nový web vzniká souběžně v `cmd/elinfierno` a `internal/newsite`; jeho první průchod propojuje SQLite, ES/EN úvod, SEO a zabezpečený formulář. Samostatný proces ponechává nasazený zákaznický náhled bez provozní změny.

## 2026-12-12 — Shared project memory for Codex and Antigravity

The root `AGENTS.md` provides common rules. `TODO.md` carries the current handoff so either tool can resume from the same local working tree. The existing startup guide applies to both tools. [Google Antigravity workspace rule discovery](https://antigravity.google/docs/rules/)

## 2026-12-12 — New brief and architecture review

The customer rejected all three visual prototypes. The new brief confirms one responsive bar site, a purpose-built administration, independent Spanish and English content, and Spanish as default. The current task is architecture review. [ARCHITECTURE.md](ARCHITECTURE.md) records the technology, data, publishing and operations proposals plus open choices. They await user approval. Existing implementation decisions below are historical.

## Legacy prototype decisions

## 2026-12-11 — One server, three isolated presentations

Shared Go handlers, JSON content and WebP assets feed separate A/B/C templates and CSS scopes (`.a-page`, `.b-page`). This makes owner selection and removal of the unused design straightforward.

## 2026-12-11 — Local-only preview by default

The local server listens on `127.0.0.1:8080`, and HTML responses carry `noindex`. By explicit user authorization, a password-protected private customer preview is deployed through Nginx and Certbot HTTPS. An open public release still requires rights and content clearance.

## 2026-12-11 — Editorial menu without speculative details

Only cocktail names visible in the official site's indexed page are listed. Descriptions, prices and exact drink-to-photo matches are omitted until the owner supplies a current menu. The drinks remain readable as HTML on mobile.

## 2026-12-11 — Local WebP photo derivatives

Seven authentic photos from the My Guide Tenerife listing are stored locally for private review and optimized as WebP. This removes hotlinking at runtime. Their rights status is recorded in `SOURCES.md` and must be resolved before release.

## 2026-12-11 — Text-only brand proposals

The actual logo was not obtainable from a directly verified owner source. The two templates use different typographic treatments of the bar name as design proposals.

## 2026-12-11 — Third design and private HTTPS customer preview

Variant C uses an editorial light palette, a vertical navigation rail and checkerboard motif drawn from the actual terrace floor. All three designs share content and images. The VPS serves them at distinct `/preview/a`, `/preview/b` and `/preview/c` paths behind authentication. Certbot manages the domain certificate, and a deploy hook reloads Nginx after renewal. Passwords and private keys remain outside Git.

## 2026-12-12 — Form login for in-app browsers

Facebook opening the shared links returned a raw 401 from Nginx Basic Auth. The preview now redirects unauthenticated visitors to an EN/ES Go login form. A signed, secure, HTTP-only, 24-hour cookie grants access to the three previews and photos. Nginx still handles HTTPS and `noindex`; the form credentials and signing key stay in a root-owned server environment file. The deployment service requires auth configuration, preventing an accidental unprotected start. A Facebook-style user agent now reaches the login page with HTTP 200.
