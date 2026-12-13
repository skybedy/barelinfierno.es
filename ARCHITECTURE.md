# Návrh architektury webu Bar El Infierno

**Stav:** Pracovní směr schválen uživatelem pro implementaci · 12. 12. 2026
**Aktualizace 13. 12. 2026:** Vizuální části tohoto dokumentu jsou překonané. Dosavadní návrhy byly zrušeny; nový vzhled vznikne z HTML se styly dodaného uživatelem. Technická architektura zůstává platná.

**Doména:** `barelinfierno.es`

## 1. Zadání a výchozí stav

| Stav | Co do něj patří |
| --- | --- |
| **Potvrzeno** | Responzivní prezentační web a vlastní jednoduchá administrace pro jeden bar. Španělština je výchozí, angličtina druhá. Obě verze obsahu jsou samostatně editovatelné. Zákazník spravuje texty, fotografie, nabídku a ceny, události, kontakty, otevírací dobu, viditelnost sekcí a základní SEO. Obsah je oddělený od designu. Návrhy A, B a C zákazník zamítl. |
| **Vizuální zadání** | Tmavá, výrazná a originální identita v černé, červené a bílé s charakteristickou typografií. Přednost má použitelnost na mobilu. Konkrétní barvy, fonty a texty čekají na schválení. |
| **Předběžná struktura** | Úvod, informace o baru, nápoje, galerie, události, otevírací doba, kontakty a sociální sítě. Navržené pořadí a rozdělení lze upravit podle zákazníkovy inspirace. |
| **Technický návrh** | Jeden Go proces, serverové HTML, SQLite, vlastní formuláře a Docker Compose. Zbytek dokumentu popisuje doporučené výchozí nastavení. |
| **Otevřeno** | Schválení navrženého vizuálního směru, finální členění, dodání ověřeného obsahu a schválených fotografií, publikační workflow, účty a provozní cíle. Konkrétní otázky jsou v části 10. |

Devět dodaných referenčních screenshotů a navrženou kompozici, typografii a detaily popisuje [DESIGN_PROPOSAL.md](DESIGN_PROPOSAL.md). Všechny obsahové texty a fotografie v návrhu jsou dočasné a později vyměnitelné v administraci.

Pracovní strom obsahuje Go prototyp se šablonami A/B/C, porovnávací stránkou, dvojicí vložených JSON souborů a sestaveným Tailwind CSS. Přihlašovací formulář chrání náhled jako celek. Podle projektové paměti byl náhled nasazen na VPS za Nginx a Certbot. Aktuální stav serveru nebyl při této revizi ověřován. Repozitář je na větvi `main` bez prvního commitu. Prototyp nemá databázi, správu obsahu, upload ani Docker konfiguraci.

Znovu lze využít způsob serverového vykreslení, strukturu jazykových zdrojů pro systémové texty, část přístupného JS a testovací přístup přes `httptest`. Staré texty slouží jako rešeršní podklady. Do provozních dat se mají převést jen hodnoty ověřené se zákazníkem. U fotografií je nutné potvrdit práva podle [SOURCES.md](SOURCES.md). Odstranění šablon A/B/C a souvisejících lokálních tras patří do implementace. Vyřazení nasazených náhledů patří do samostatně schváleného přechodu na nový web.

## 2. Doporučená architektura

```mermaid
flowchart LR
    Browser["Návštěvník a editor"] --> Proxy["Nginx · HTTPS"]
    Proxy --> HTTP["Go · veřejné stránky a administrace"]
    HTTP --> Content["Výběr jazyka, pravidla publikace a validace"]
    Content --> DB[("SQLite · obsah a relace")]
    Content --> Media["Datový svazek · fotografie"]
    HTTP --> Views["html/template · veřejné a administrační šablony"]
```

- **Go, `net/http`, `html/template`, CSS a malé množství JS.** Jeden modul a jeden proces. Veřejný web a administrace mají vlastní obsluhu tras a šablony. Menu, přepínač jazyka, běžné formuláře a základní navigace fungují i bez JavaScriptu. CSS určuje vizuální identitu. Obsah včetně SEO načítá Go z databáze. Pro nový vzhled navrhuji vlastní CSS s proměnnými pro barvy a typografii. Tailwind má smysl ponechat, pokud se jeho utility aktivně využijí. Framework typu SPA by zde přidal další sestavení a klientskou správu stavu.
- **SQLite přes `database/sql` a verzované SQL migrace.** Rozsah jednoho baru a několika editorů odpovídá jedné instanci na lokálním disku. Návrh používá cizí klíče, transakce pro složené úpravy a krátké zápisy. WAL a čekání při zámku ověřit s vybraným ovladačem. PostgreSQL zvažovat při potřebě více nezávislých instancí nebo souběžných zápisů. [SQLite a WAL](https://sqlite.org/wal.html)
- **Docker Compose s jednou aplikační službou.** Vícefázový build, běh pod neprivilegovaným uživatelem a trvalý lokální svazek pro databázi i média. Na stávajícím VPS dává smysl využít Nginx a Certbot, pokud se potvrdí cílový hosting. Aplikaci zpřístupnit proxy přes loopback. Trasu pro kontrolu stavu držet interní.
- **Oddělení obsahu od prezentace.** Go předává šablonám data už vybraná pro daný jazyk a stav publikace. Editovatelné texty, názvy sekcí a metadata patří do SQLite. Výchozí obsah případného importu patří do samostatných datových souborů a inicializuje se jednorázově. Texty rozhraní jako „Uložit“, validace a systémová hlášení mají samostatný jazykový katalog.
- **Rozšíření podle typu obsahu.** Sekce mají pevné typy, formuláře a validační pravidla. Nový typ sekce znamená cílenou změnu modelu, formuláře a šablony. Změnu textů, cen, pořadí a viditelnosti zvládne editor přímo v administraci.

## 3. Navržené adresáře

```text
cmd/elinfierno/         start serveru a provozní příkazy
internal/content/       pravidla obsahu, validace, jazyky a publikace
internal/store/         SQLite, SQL dotazy a transakce
internal/media/         upload, převody, ukládání a dostupnost fotografií
internal/auth/          účty, relace a ochrana formulářů
internal/web/           trasy public/admin, šablony, CSS, JS a jazykové katalogy
migrations/             číslované SQL migrace
deploy/                 Dockerfile, Compose, konfigurace proxy a provozní postupy
```

Databáze, uploady, zálohy a tajné údaje mají vlastní úložiště mimo Git a obraz kontejneru. Testy patří k příslušným Go balíčkům. Rozdělení se zavádí postupně podle toho, jak jednotlivé části vznikají.

## 4. Databázový model

Návrh používá společný záznam pro provozní údaje a navázané překlady. Změna ceny nebo termínu se projeví v obou jazycích.

| Tabulky | Klíčové údaje a vazby |
| --- | --- |
| `site_settings`, `site_translations` | Jeden záznam pro název baru, adresu, telefon, e-mail, URL mapy a publikační stav jazyků. Překlady nesou titulek stránky, popis a text pro sdílení. Odkaz na obrázek pro sdílení může být společný, popisek lokalizovaný. |
| `sections`, `section_translations` | Jedinečný kód sekce, viditelnost, pořadí a volitelná hlavní fotografie. Překlad obsahuje nadpis, slogan, krátký a delší text, případně popisek tlačítka. Sekce s pevnou strukturou používají jen příslušná pole. |
| `menu_categories`, `menu_category_translations`, `menu_items`, `menu_item_translations` | Kategorie a položky mají pořadí a viditelnost. Položka odkazuje na kategorii, nese cenu v centech EUR a případně snímek nebo objem porce. Překlady nesou název a popis. `NULL` u ceny znamená bez zobrazené ceny, nikoli nulovou cenu. |
| `events`, `event_translations` | Začátek, volitelný konec, případná fotografie a stav koncept / zveřejněno / archiv. Stav zrušení lze zobrazit u publikované události. Překlady nesou název a popis a případně SEO pro samostatné stránky. |
| `opening_intervals`, `opening_exceptions`, `opening_exception_intervals` | Pravidelná doba podle dne v týdnu a samostatné výjimky pro konkrétní místní datum. Více intervalů za den. Výjimka nahrazuje pravidelný rozpis a může znamenat zavřeno. Příznak přesahu do dalšího dne řeší např. 19:00–02:00. |
| `social_links` | Platforma, ověřená URL, pořadí a viditelnost. |
| `media`, `media_variants`, `media_translations`, `gallery_items` | Identita souboru, stažený či nahraný zdroj, stav oprávnění k použití, stav viditelnosti, rozměry a odvozené velikosti. Překlady mají popisky a alternativní text. Galerie přiřazuje snímky v určeném pořadí. |
| `admin_users`, `admin_sessions`, `admin_audit_log` | Osobní účty, hash hesla, stav účtu, aktivní relace s expirací a záznam změn. Audit obsahuje kdo, kdy a co změnil nebo publikoval. |

Jednotlivé překlady mají unikátní dvojici záznam + jazyk, omezení na `es`/`en` a stav připravenosti. Reference na používané fotografie brání jejich smazání. Validace při ukládání kontroluje ceny, URL, časy, pořadí a povinná pole podle typu záznamu. Související údaje se ukládají v jedné transakci. Čas událostí se zadává v `Atlantic/Canary` a ukládá jako UTC. Nejednoznačný nebo neexistující čas při změně hodin musí editor upřesnit. U nočních hodin je třeba předem potvrdit pravidlo pro výjimku a přesah z předchozího dne. Praktický výchozí návrh je, aby výjimka pro místní datum měla přednost i před tímto přesahem.

## 5. Jazyky a SEO

- Veřejné URL `/` pro španělštinu a `/en/` pro angličtinu. Přepínač odkazuje na stejnou stránku nebo sekci, pokud má publikovaný ekvivalent. Když ho nemá, vede na hlavní stránku dostupného jazyka a je jako takový označen. Jazyk určuje URL, takže odkaz lze sdílet a robot prochází obě verze stejným způsobem. [Google Search Central k jazykovým URL](https://developers.google.com/search/docs/specialty/international/managing-multi-regional-sites)
- Ve formuláři jsou záložky **Español** a **English** se stavem připravenosti a jasně oddělená společná pole. Při ukládání systém vypíše chybějící povinné údaje pro daný jazyk. Před publikací lze otevřít chráněný náhled v obou jazycích.
- Španělská verze vyžaduje minimální sadu povinných textů. Anglická hlavní stránka se zveřejní, až budou připravené její povinné texty. Do té doby přímá žádost na `/en/` vrátí 404 s odkazem na španělskou verzi. Na publikované anglické stránce se skryje nepřeložený volitelný popis, položka nebo sekce podle toho, co chybí. U celé chybějící tematické sekce lze zobrazit stručný anglický odkaz na španělský obsah, pokud existuje. Adresa, ceny a časy zůstávají společné, formát je lokalizovaný. Pro významové fotografie je lokalizovaný alternativní text podmínkou zveřejnění v daném jazyce.
- Každá zveřejněná stránka má vlastní absolutní canonical, odpovídající HTML `lang`, vlastní titulek a meta popis, a metadata Open Graph. Chybějící vlastní SEO text se sestaví z veřejného obsahu stejného jazyka. Vzájemné `hreflang` `es` a `en` přidat včetně odkazu na sebe jen ke skutečně zveřejněným protějškům. `x-default` vede ve dvojici domovských stránek na španělský výchozí web. Sitemap obsahuje jen publikované kanonické URL. Náhledy jsou chráněné a mají `noindex`. [Google Search Central k lokalizovaným verzím stránek](https://developers.google.com/search/docs/specialty/international/localized-versions)

## 6. Administrace a zabezpečení

Administrace `/admin/` nabídne přehled rubrik s názvy **Obsah webu**, **Nápoje a ceny**, **Fotografie**, **Události**, **Kontakty a otevírací doba** a **SEO**. Ve formulářích budou příklady formátu, chyby u konkrétních polí, náhled fotografií, viditelné přepínače sekcí a ovládání pořadí i na klávesnici. U ceny editor zadá částku v EUR. U rozpisu uvidí, že noční interval končí následující den.

Pro první verzi doporučuji koncept nebo skrytý záznam, náhled a výslovné **Uložit a zveřejnit**. U publikovaného záznamu tato akce okamžitě uloží zadanou změnu a ponechá ho živý. Souběžně rozpracovanou verzi již publikované stránky a úplnou historii verzí lze doplnit, pokud ji zákazník potřebuje. Mazání aktivně používaných záznamů nahradit skrytím či archivací. Současné přepsání z téhož formuláře řešit kontrolou verze záznamu a upozorněním editorovi.

- Každý editor má vlastní účet. Pro první verzi stačí role správce obsahu. První účet i obnova přístupu přes provozní příkaz s ověřením vlastníka. Zákazníkovi potvrdit, zda potřebuje samoobslužný reset nebo MFA. Hesla ukládat jako saltované Argon2id hashe. [OWASP k ukládání hesel](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)
- Neprůhledné náhodné ID relace v hostitelské cookie `Secure`, `HttpOnly`, `SameSite=Lax`. V databázi ukládat hash ID a čas expirace. Změna hesla, odhlášení a deaktivace účtu ruší příslušné relace. Relaci po přihlášení vyměnit. Oddělit případný zákaznický náhled od oprávnění zapisovat do administrace. Přístup z prototypu není účet editora. [OWASP ke správě relací](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)
- Ověřit oprávnění u každé administrační trasy a každé operace. Pro stavové změny použít POST s CSRF tokenem, včetně uploadu. Omezovat pokusy o přihlášení, velikost požadavků a dobu zpracování. Ve formulářích povolit běžný text, výstup escapovat a používat parametrizované SQL. Citlivé odpovědi a náhledy vracet s `Cache-Control: no-store`. V protokolech uchovat stav a důvod provozních chyb bez hesel, tokenů a obsahu formulářů. [OWASP k ochraně proti CSRF](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)

## 7. Fotografie

Editor zvolí fotografii ze společné knihovny nebo nahraje novou. Vidí ořez či náhled, doplní oba alternativní popisky a stav oprávnění k použití. Poznámka o původu a oprávnění zůstane dohledatelná. Nové médium je interní, dokud není schválené pro veřejné použití a přiřazené k publikovanému obsahu.

Aplikace přijímá zpočátku JPEG, PNG a WebP. Kontroluje skutečný formát dekódováním, objem dat, počet pixelů i počet souběžných převodů. Limity sladit v Go a v proxy. Při převodu odstraní metadata včetně GPS, opraví orientaci a vytvoří rozměry pro mobil, galerii a velký obraz. Veřejné šablony využijí `srcset`, známé rozměry a odložené načítání mimo první obrazovku. Název souboru určuje aplikace. Originály a neveřejné varianty jsou mimo veřejný adresář. [OWASP k bezpečnému uploadu](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html)

Pro soulad souborů s databází vznikají varianty nejdřív v dočasném adresáři na stejném svazku. Teprve po úspěšném převodu se přesunou pod novou identitu a transakčně se zavede jejich evidence. Po chybě může úklid odstranit osiřelé soubory podle evidence a stáří. Výměna fotografie vytvoří novou identitu a přepne odkaz, aktivní soubor se nepřepisuje. Veřejná trasa ověřuje stav média a jeho použití, aby odvolání publikace fungovalo i pro přímou URL. Pro veřejná média začít s krátkou dobou platnosti cache. U trvale smazaných médií koordinovat úklid s dostupností záloh.

## 8. Provoz, zálohy a rozšiřitelnost

- **Nasazování:** oddělené prostředí pro kontrolu a provoz. Verze obrazu je dohledatelná. Migrace se spouštějí řízeně po záloze a před startem nové verze. Pokud je migrace nekompatibilní se starší aplikací, návrat zahrnuje obnovu dat, nikoli pouhé přepnutí obrazu. Při přechodu rozhodnout, zda zamítnuté URL vrátí 410, nebo povedou na nový náhled či web. Ověřit, že staré návrhy a jejich neveřejná média už nejsou dosažitelné.
- **Zálohy:** navrhuji denní konzistentní snímek SQLite přes podporovaný backup mechanismus, případně `VACUUM INTO`, plus všechna média odkazovaná snímkem. K záloze přiložit manifest souborů, jejich kontrolní součty, verzi aplikace a migrací. Během kopie médií pozastavit fyzické mazání, aby soubory evidované ve snímku zůstaly dostupné. Zálohu šifrovat, uložit mimo VPS a zaznamenávat její stáří a výsledek. Počáteční návrh je retence 30 dní a záloha před migracemi. [SQLite Backup API](https://sqlite.org/backup.html)
- **Obnova:** před spuštěním obnovit vybranou zálohu do odděleného prostředí. Ověřit integritu DB, stav migrací, čitelnost médií, obě jazykové verze, přihlášení a editaci. Po obnově zneplatnit importované relace. Zopakovat po významné změně a pravidelně podle dohodnutého intervalu. Potvrdit, kolik hodin změn může provoz ztratit a za jak dlouho má být web opět dostupný.
- **Údržba:** stručný návod pro editora a provozní postup pro založení účtu, reset přístupu, nasazení, obnovu a vyřazení fotografií. Sledovat dostupnost, volné místo, poslední zálohu a chyby aplikace. Další jazyk znamená nové překlady a úpravu pravidel publikace. Úložiště médií nebo databázi měnit až při konkrétní potřebě, například při více aplikačních instancích.

## 9. Etapy implementace po schválení

| Etapa | Výsledek k ověření |
| --- | --- |
| 1. Obsah a návrh | Zákazníkova inspirace, schválená struktura a první návrh mobilního rozložení v obou jazycích. Rozhodnutí, které údaje a fotografie lze převzít. |
| 2. Technický základ | Nová kostra Go, migrace SQLite, lokální Compose a bezpečné přihlášení. Jednoduchá editace úvodního nadpisu v obou jazycích ověří cestu od formuláře po vykreslení. Při výměně lokálních tras vyřadit A/B/C a jejich porovnání. |
| 3. Provozní údaje | Formuláře pro sekce, kontakty, rozpis, nápojové kategorie a ceny. Test, že změna ceny v jedné položce platí pro oba jazyky a že noční hodiny i výjimky dávají smysl. |
| 4. Média a události | Knihovna médií, galerie, zabezpečený upload, přístup podle publikace, události a jejich archivace. Ověření, že neveřejné médium nelze načíst bez oprávnění. |
| 5. Web, lokalizace a SEO | Schválený motiv a responzivní šablony, jazykový přepínač a fallback, lokalizovaná metadata a sitemap. Kontrola klávesnice, kontrastu, přirozeného zobrazení na mobilu a funkčnosti se skutečným obsahem. |
| 6. Kontrola a předání | Pilotní práce zákazníka s administrací, zkouška obnovy, ověření údajů a práv k fotkám. Po výslovném souhlasu nasazení, přesměrování nebo uzavření starých náhledů a předání přístupů. |

## 10. Body k rozhodnutí

| Otázka | Doporučený začátek |
| --- | --- |
| Odpovídá vizuální návrh dodaným referencím a které logo, texty a fotografie zákazník dodá? | Potvrdit [vizuální směr](DESIGN_PROPOSAL.md) a práva před zapracováním konkrétních podkladů. |
| Mají být menu a události samostatné stránky? | Začít sekcemi na domovské stránce obou jazyků. Samostatnou URL přidat tam, kde je potřeba vlastní sdílení nebo více obsahu. |
| Má zákazník po změně rovnou publikovat, nebo má úpravy schvalovat někdo další? | Samostatná publikace a chráněný náhled v obou jazycích. Potvrdit chování při chybějícím překladu z části 5. |
| Kolik lidí bude editovat a jak budou obnovovat přístup? | Samostatné účty pro skutečné editory. Potvrdit provozovatele, postup obnovy, MFA a jazyk administrace. |
| Co patří do nápojové nabídky, rozpisu a událostí? | Potvrdit ceny a formát porcí, výjimky pro noční provoz, případné rezervace a opakování akcí. |
| Kde a kdo web provozuje? | Ověřit vhodnost stávajícího VPS, cílové ztráty dat a dobu obnovy, místo mimo server pro zálohy a požadovanou životnost náhledů. |
