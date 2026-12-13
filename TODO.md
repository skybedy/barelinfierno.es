# TODO

## Předání mezi relacemi

- **13. 12. 2026 — změna zadání.** Uživatel zrušil veškeré dosavadní grafické návrhy. Nový vzhled dodá jako HTML včetně stylů. Nepokračovat podle Nocturne ani navrhovat náhradní vzhled před dodáním HTML.
- **Hotovo.** Lokální šablony A/B/C a jejich CSS/JS odstraněny, porovnávací stránka nahrazena prostým oznámením, staré trasy vracejí 410 za stávajícím přihlášením. Nový web má neutrální obsahovou kostru bez původních dekorací a značky. Go/SQLite, editace, samostatné ES/EN texty, fotografie a data zachovány.
- **Provozní stav.** Na VPS se nic nenasazovalo; chráněný zákaznický náhled zůstává beze změny. Dříve spuštěný Compose může stále obsahovat předchozí obraz; v tomto kroku se nepřestavoval ani nerestartoval. Na výslovný pokyn uživatele jsou změny uloženy do místních commitů: odstranění návrhů v `b29a56b`, aktualizace projektové paměti v navazujícím dokumentačním commitu. Push ani nasazení nebyly provedeny.
- **Kontroly.** `GODEBUG=goindex=0 go test ./...`, `npm run css:build` a `git diff --check` prošly. Diff zkontrolován.
- **Další autorizovaný krok.** Po dodání HTML použít jeho strukturu a styly jako základ nového designu, napojit na existující obsah a administraci. Do té doby čekat na podklad.

## Architecture review

- [x] Inspect the existing repository and prepare [the architecture proposal](ARCHITECTURE.md).
- [x] User authorized implementation based on the architecture and visual proposal.
- [x] Review all nine supplied reference screenshots and document the proposed visual direction in [DESIGN_PROPOSAL.md](DESIGN_PROPOSAL.md).
- [ ] Nový vizuální základ: čeká se na HTML se styly od uživatele; předchozí směr zrušen 13. 12. 2026.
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
