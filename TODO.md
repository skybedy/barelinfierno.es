# TODO

## Předání mezi relacemi

- **12. 12. 2026.** Nový web je ve fázi návrhu. [ARCHITECTURE.md](ARCHITECTURE.md) čeká na posouzení. [DESIGN_PROPOSAL.md](DESIGN_PROPOSAL.md) obsahuje rozbor devíti dodaných desktopových screenshotů a navrženou kompozici El Infierno. A/B/C jsou odmítnuté historické prototypy.
- **Rozpracováno.** Čeká se na zpětnou vazbu k architektuře a vizuálnímu směru. Aplikační implementace nového webu nezačala.
- **Kontroly.** Byl zkontrolován pracovní strom. Větev `main` zatím nemá první commit a soubory jsou místní. Změny v této relaci jsou dokumentační. Testy aplikace se nespouštěly.
- **Další krok.** Zapracovat připomínky k návrhu a potvrdit rozsah první verze, zejména shishu a případné rezervace. Pokračovat do implementace po schválení.
- **Podklady.** Originály screenshotů byly zobrazeny v chatu Codexu. V repozitáři je jejich slovní rozbor. Pokud je potřeba prohlédnout originály i v Antigravity, přiložit je tam jako soubory.

## Architecture review

- [x] Inspect the existing repository and prepare [the architecture proposal](ARCHITECTURE.md).
- [ ] Review the proposal with the user and resolve the choices needed to start implementation.
- [x] Review all nine supplied reference screenshots and document the proposed visual direction in [DESIGN_PROPOSAL.md](DESIGN_PROPOSAL.md).
- [ ] Review the visual proposal with the user and confirm the public section order and primary action.
- [ ] Obtain the customer's logo, authoritative copy, drinks and prices, current hours, contact details and photo permissions.

## After architecture approval

- [ ] Implement the first end-to-end editable ES/EN section with Go, SQLite and local Compose.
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
