# TODO

## Předání mezi relacemi

- **12. 12. 2026.** Uživatel schválil pokračování podle [ARCHITECTURE.md](ARCHITECTURE.md) a [DESIGN_PROPOSAL.md](DESIGN_PROPOSAL.md) a výslovně povolil průběžné místní commity. Výchozí prototyp a dokumentace jsou v commitu `03ce2f8`. A/B/C zůstávají historickým prototypem.
- **Rozpracováno.** Commity `03ce2f8`, `369c659` a `eb5e9b3` obsahují výchozí stav, základ nové aplikace a editovatelné sekce. Uživatel upozornil, že první implementace neobsahovala dostatek obsahu a skladby z referenčních screenshotů. Nyní jsou necommitnuté bohatší ES/EN texty, pět známých názvů nápojů bez cen, tři editovatelné karty o baru, čtyři karty galerie, nabídka, kontakty a týdenní otevírací doba. Práce je v `internal/newsite`. Nová aplikace se nenasazovala.
- **Kontroly.** `GODEBUG=goindex=0 GOPROXY=off GOSUMDB=off go test ./...` a `git diff --check` prošly po poslední změně. HTML bylo jednorázově vykresleno přes `httptest` a prohlédnuto v desktopovém Chromiu ze souboru v `/tmp`. `docker compose config` a `docker compose build --pull=false` prošly před aktuálními změnami. Běžící testovací obraz je starší. Nové CSS nevyžaduje build Tailwindu.
- **Provozní stav.** Testovací kontejner Compose běží lokálně na `127.0.0.1:8090`. Zastavení přes `docker compose down -v` zablokoval limit automatického schvalování, takže kontejner i zkušební svazek zatím zůstaly. Příští autorizovaný krok je `docker compose down -v` po obnovení schvalování.
- **Další krok.** Po obnovení automatického schvalování zastavit testovací kontejner a uložit rozpracované změny do místního commitu. Dle odpovědi uživatele rozhodnout, zda jsou shisha a rezervace jen součástí inspirace, nebo požadovaným obsahem. Zavést skutečnou galerii a správu médií, události, výjimky v otevírací době a otestovat nejnovější Docker obraz. Před publikací ověřit názvy nápojů, obsah a práva k fotografiím.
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
