# TODO

## Předání mezi relacemi

- **13. 12. 2026 — dvojjazyčná předloha (ES/EN), ceny v EUR a oprava mobilní hlavičky.** K výchozí španělské předloze v `index.html` přibyla samostatná anglická verze v `en/index.html` se společnými `css/style.css` a `js/main.js` a přepínačem jazyků (`EN` / `ES`) v hlavičce obou stránek. Původní ukázkové ceny v CZK byly v obou jazycích přepočteny na EUR (dle kurzu ECB z 11. 12. 2026, zaokrouhleno na 0,50 €). Následně bylo opraveno mobilní zobrazení loga a hlavičky (`index.html`, `en/index.html`), aby se delší název `BAR EL INFIERNO` a podtitulek neořezávaly nahoře a tlačítka `EN`/`ES` a menu měla shodnou výšku. Pracovní adresa zůstává Calle El Coronel 8, Los Cristianos, Tenerife; ukázkové rezervace probíhají lokálně v prohlížeči.
- **Provozní stav.** Kořenový Go server (`main.go`, `auth.go`) obsluhuje španělskou předlohu na `/` a anglickou na `/en/` (včetně přesměrování `/en` -> `/en/` a zachování cílového jazyka při přihlášení). Dvojjazyčná předloha a oprava mobilní hlavičky jsou uložené v commitech `984fdc2`, `601c9b0` a `de87e16` na větvi `design/html-base`, běží lokálně na `http://localhost:8081/` (uživatelská jednotka `elinfierno-local-8081.service`) a na výslovný pokyn uživatele jsou nasazené i na chráněném VPS náhledu `https://barelinfierno.es/` a `https://barelinfierno.es/en/` (`/opt/barelinfierno-preview/barelinfierno-preview`, záloha `.bak-20261213`). Lokální větev je napřed oproti `origin/design/html-base` (`git push` čeká na případný pokyn). Samostatná aplikace Go/SQLite na portu 8090 zatím používá vlastní obsahovou kostru; Compose se neměnil.
- **Kontroly.** Prošly `GODEBUG=goindex=0 go test -count=1 ./...`, `npm run css:build` a `git diff --check`. Headless Chromium ověřilo opravenou mobilní hlavičku na `127.0.0.1:8081` při šířkách 375 px i 320 px bez ořezu. Nasazený HTTPS server (`https://barelinfierno.es/`) i anglická trasa (`/en/`) byly po přihlášení ověřeny včetně přítomnosti opravené mobilní hlavičky, CSP, `noindex, nofollow` a stavu HTTP 410 na starých `/preview/a..c`.
- **Další krok.** Předloha slouží jako základ vzhledu i obsahu; podle dalšího zadání navázat napojením vzhledu a samostatného ES/EN obsahu na Go/SQLite aplikaci (`cmd/elinfierno`, `internal/newsite`). Skutečné kontaktní údaje, potvrzená adresa, reálný nápojový lístek, ceny, otevírací doba, logo a práva k fotografiím čekají na podklady od majitele.

## Architecture review

- [x] Inspect the existing repository and prepare [the architecture proposal](ARCHITECTURE.md).
- [x] User authorized implementation based on the architecture and visual proposal.
- [x] Review all nine supplied reference screenshots and document the proposed visual direction in [DESIGN_PROPOSAL.md](DESIGN_PROPOSAL.md).
- [x] Vyčistit dodaný HTML export a připravit samostatnou statickou předlohu.
- [ ] Obtain the customer's logo, authoritative copy, drinks and prices, current hours, contact details and photo permissions.

## After architecture approval

- [x] Implement the first end-to-end editable ES/EN section with Go, SQLite and local Compose.
- [x] Remove rejected local A/B/C designs; preserve sources and backend.
- [ ] Complete drinks, hours, contacts, media and events. Drinks, weekly hours and contacts have a working model and editor but are awaiting review and commit. Follow the stages in `ARCHITECTURE.md`.
- [ ] Produce the approved responsive public design and verify language fallbacks, SEO, accessibility and editor usability.

## Before public release

- [ ] Confirm measurements and ownership for backup, recovery and day-to-day operations. Test restoration.
- [ ] Verify owner-approved public content and photo permissions.
- [ ] Obtain explicit deployment authorization, then switch the VPS from the old protected preview. Confirm how the old preview URLs should respond.

## History

- [x] Built and deployed three authenticated MVP previews with Certbot HTTPS and an ES/EN sign-in form.
- [x] Recorded the customer's rejection of all three preview designs and the updated brief with a custom administration.
