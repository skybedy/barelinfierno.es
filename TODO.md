# TODO

## Předání mezi relacemi

- **13. 12. 2026 — španělská předloha Bar El Infierno.** Dodaný export Gemini Canvas byl vyčištěn a rozdělen do `index.html`, `css/style.css` a `js/main.js`. Na žádost uživatele je jeho obsah přímo přeložený do španělštiny a značka přejmenována na Bar El Infierno. Obě místa s pražskou adresou a odkaz na mapu používají pracovní adresu Calle El Coronel 8, Los Cristianos, Tenerife z projektových podkladů. Ukázkové rezervace probíhají v prohlížeči.
- **Provozní stav.** Kořenový Go server nyní obsluhuje španělskou předlohu na `http://localhost:8081/`. Lokální proces byl nahrazen nově sestaveným binárním souborem. Pro další spuštění použít postup v `README.md`. Aplikace Go/SQLite na portu 8090 má vlastní obsahovou kostru. Zapojení místního serveru je uloženo v commitu na větvi `design/html-base`, po commitech předlohy a předání `e4a4f78` a `5e5fd17`. Push čeká na URL vzdáleného repozitáře. VPS ani Compose se neměnily.
- **Kontroly.** Prošly `GODEBUG=goindex=0 go test ./...`, `npm run css:build` a `git diff --check`. Chromium na `localhost:8081` ověřilo načtení stránky, CSS, JS a externích závislostí bez porušení CSP, navigaci při šířkách 320 až 1280 px, přepínání nabídky, dialog a oba ukázkové formuláře. Go testy ověřily přihlášení a ochranu nových tras.
- **Další krok.** Předloha má sloužit jako základ vzhledu i obsahu. Napojení na Go/SQLite a samostatný obsah ES/EN čeká na zadání. Uživatel avizoval doplnění adresy. Uvedená pracovní adresa vychází z `SOURCES.md`. Kontaktní údaje zatím čekají na doplnění. Nabídka, ceny v CZK a otevírací doba pocházejí z ukázky.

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
