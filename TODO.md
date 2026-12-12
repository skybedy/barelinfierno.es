# TODO

## Předání mezi relacemi

- **12. 12. 2026.** Uživatel schválil pokračování podle [ARCHITECTURE.md](ARCHITECTURE.md) a [DESIGN_PROPOSAL.md](DESIGN_PROPOSAL.md) a výslovně povolil průběžné místní commity. Výchozí prototyp a dokumentace jsou v commitu `03ce2f8`. A/B/C zůstávají historickým prototypem.
- **Rozpracováno.** Commity `03ce2f8`, `369c659`, `eb5e9b3` a `d188d66` obsahují výchozí stav, základ nové aplikace, editovatelné sekce a bohatší ES/EN obsah inspirovaný referenčními screenshoty. Stránka ukazuje pět názvů nápojů bez cen, tři editovatelné karty o baru, čtyři karty galerie, kontakty a týdenní otevírací dobu. Uživatel upozornil, že první verze obsahu neodpovídala referencím, a toto je první oprava. Nová aplikace se nenasazovala.
- **Kontroly.** `GODEBUG=goindex=0 GOPROXY=off GOSUMDB=off go test ./...` a `git diff --check` prošly. HTML bylo vykresleno přes `httptest` a prohlédnuto v desktopovém Chromiu ze souboru v `/tmp`. Aktuální `docker compose build --pull=false` prošel. Lokální server vrátil 200 pro ES a EN a obsahoval očekávané názvy a karty.
- **Provozní stav.** Aktuální náhled běží přes Docker Compose na `127.0.0.1:8090`. Datový svazek `barelinfiernoes_site_data` zůstává na počítači. Starý zákaznický náhled na VPS běží odděleně.
- **Další krok.** Dle odpovědi uživatele rozhodnout, zda jsou shisha a rezervace jen součástí inspirace, nebo požadovaným obsahem. Zavést skutečnou galerii a správu médií, události a výjimky v otevírací době. Před publikací ověřit názvy nápojů, obsah a práva k fotografiím.
- **Podklady.** Originály screenshotů byly zobrazeny v chatu Codexu. V repozitáři je jejich slovní rozbor. Pokud je potřeba prohlédnout originály i v Antigravity, přiložit je tam jako soubory.

## Architecture review

- [x] Inspect the existing repository and prepare [the architecture proposal](ARCHITECTURE.md).
- [x] User authorized implementation based on the architecture and visual proposal.
- [x] Review all nine supplied reference screenshots and document the proposed visual direction in [DESIGN_PROPOSAL.md](DESIGN_PROPOSAL.md).
- [x] User authorized the visual proposal as a working direction.
- [ ] Obtain the customer's logo, authoritative copy, drinks and prices, current hours, contact details and photo permissions.

## After architecture approval

- [x] Implement the first end-to-end editable ES/EN section with Go, SQLite and local Compose.
- [ ] Replace the rejected local A/B/C designs as part of the new site. Preserve relevant documented sources.
- [ ] Complete drinks, hours, contacts, media and events. Drinks, weekly hours and contacts have a working model and editor but are awaiting review and commit. Follow the stages in `ARCHITECTURE.md`.
- [ ] Produce the approved responsive public design and verify language fallbacks, SEO, accessibility and editor usability.

## Before public release

- [ ] Confirm measurements and ownership for backup, recovery and day-to-day operations. Test restoration.
- [ ] Verify owner-approved public content and photo permissions.
- [ ] Obtain explicit deployment authorization, then switch the VPS from the old protected preview. Confirm how the old preview URLs should respond.

## History

- [x] Built and deployed three authenticated MVP previews with Certbot HTTPS and an ES/EN sign-in form.
- [x] Recorded the customer's rejection of all three preview designs and the updated brief with a custom administration.
