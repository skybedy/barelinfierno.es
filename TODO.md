# TODO

## Předání mezi relacemi

- **12. 12. 2026.** Uživatel schválil pokračování podle [ARCHITECTURE.md](ARCHITECTURE.md) a [DESIGN_PROPOSAL.md](DESIGN_PROPOSAL.md) a výslovně povolil průběžné místní commity. Výchozí prototyp a dokumentace jsou v commitu `03ce2f8`. A/B/C zůstávají historickým prototypem.
- **Rozpracováno.** Nová aplikace je v `cmd/elinfierno` a `internal/newsite`. Obsahuje SQLite, nezávislou editaci španělského a anglického úvodu i dalších sekcí, jejich viditelnost, SEO pole, přihlášení správce, ochranu formulářů a lokální Docker Compose. Nabídka s cenami, fotografie, události a provozní údaje čekají na samostatné modely a formuláře. Nová aplikace se nenasazovala.
- **Kontroly.** `GODEBUG=goindex=0 GOPROXY=off GOSUMDB=off go test ./...` prošlo včetně testů přihlášení, ochrany formuláře, oddělení jazyků, skrytí sekce a detekce současné změny. `docker compose config` prošlo. Nové CSS používá samostatný soubor a nevyžaduje build Tailwindu. Docker build zatím není ověřený.
- **Další krok.** Zavést nabídku s kategoriemi a cenami, kontakty a otevírací dobu, události a správu médií. Následně propojit fotografie s návrhem. Před publikací ověřit obsah a práva k fotografiím. Ujasnit shishu a rezervace podle skutečné nabídky baru.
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
- [ ] Implement drinks, hours, contacts, media and events. Follow the stages in `ARCHITECTURE.md`.
- [ ] Produce the approved responsive public design and verify language fallbacks, SEO, accessibility and editor usability.

## Before public release

- [ ] Confirm measurements and ownership for backup, recovery and day-to-day operations. Test restoration.
- [ ] Verify owner-approved public content and photo permissions.
- [ ] Obtain explicit deployment authorization, then switch the VPS from the old protected preview. Confirm how the old preview URLs should respond.

## History

- [x] Built and deployed three authenticated MVP previews with Certbot HTTPS and an ES/EN sign-in form.
- [x] Recorded the customer's rejection of all three preview designs and the updated brief with a custom administration.
