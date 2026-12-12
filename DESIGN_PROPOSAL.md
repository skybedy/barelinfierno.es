# Vizuální návrh Bar El Infierno

**Stav k 12. 12. 2026** · Pracovní směr schválen uživatelem pro implementaci

Všech devět dodaných záběrů Nocturne se zobrazilo a tvoří souvislý průchod desktopovou stránkou. Mobilní verze mezi podklady není. Návrh pro mobil proto vychází z potřeb návštěvníka baru a z priorit v zadání.

## Rozbor záběrů a jejich využití

| Záběr | Co je vidět | Jak to promítnout do El Infierno |
| --- | --- | --- |
| 1 · Hlavička a úvod | Nízká hlavička má značku vlevo, navigaci uprostřed a červenou rezervaci vpravo. Uprostřed vysokého úvodu je údaj o dnešním provozu, velký bílý název, červený druhý řádek, krátký text a dvojice tlačítek. Adresa a sociální sítě jsou v klidném řádku dole. Pozadí tvoří rozptýlené červené a fialové světlo. | Název a krátký úvod zarovnat vlevo, za ně do pravé poloviny zasáhne červené světlo. Primární akce otevře nabídku, vedle bude odkaz na trasu. Dnešní hodiny zobrazit blízko akcí. Jazykový přepínač umístit do hlavičky. |
| 2 · O baru | Dva přibližně stejně široké sloupce. Vlevo výrazný nadpis, odstavec a tři menší karty s ikonami. Vpravo velký panel VIP s tenkým svítícím okrajem a krátkým seznamem. | Vedle stručného představení umístit větší fotografii skutečného prostoru. Pod textem použít krátký odkaz do galerie. Vlastní motiv vytvoří červené linky inspirované kovovými spoji v interiéru. |
| 3 · Začátek nabídky | Vycentrované záhlaví, dvě kategorie v přepínači a tři karty vedle sebe. Nad názvy jsou malé výrazné štítky a ceny mají pevné místo vpravo. Složení odděluje jemná linka. | Kategorie zobrazit jako odkazy na čitelné části nabídky. Nabídku zpracovat jako dva sloupce s tenkými dělicími linkami, zřetelným názvem, krátkým popisem a cenou v EUR vpravo. |
| 4 · Pokračování nabídky | Druhá řada zachovává zarovnání první. Opakování karet usnadňuje srovnání. Záběr při posunu stále ukazuje hlavičku a pod nabídkou je velká mezera. | Sdílené zarovnání položek bude fungovat i pro delší názvy v obou jazycích. Mezi rubrikami ponechat velkorysý odstup a použít nízkou hlavičku, která při posunu ponechá čitelný prostor. |
| 5 · Shisha Lounge | Vlevo nadpis, vpravo krátký úvod. Pod nimi čtyři stejně široké panely s ikonou, názvem, cenou a údajem o síle. Okraje střídají červenou a fialovou. | Pokud bar shishu nabízí, může mít vlastní kategorii s krátkými údaji u položek. Samostatnou sekci má smysl potvrdit až podle nabídky zákazníka. |
| 6 · Doplňky a přechod | V širokém panelu jsou doplňky jako krátké cenové štítky, hlavní akce má samostatné místo vpravo. Následuje velká mezera, jemná linka a nový nadpis uprostřed. | Převzít rytmus výrazných přechodů mezi částmi. Případné doplňky patří k příslušné kategorii v nabídce a řídí se schválenou cenou a dostupností. |
| 7 · Hororové ikony | Čtyři vysoké karty mají nahoře kruhové symboly, pod nimi jméno, barevné označení zóny a krátký popis. Atmosféru nese ikonografie. | Příběh prostoru vyprávět galerií vlastních detailů baru. Na desktopu jedna široká fotografie a dvojice menších záběrů. K obrázkům volitelné krátké popisky. |
| 8 · Kontakty a rezervace | Širší levý sloupec nese adresu, kontakt, otevírací dobu a sítě. Pravý sloupec vyplňuje formulář se jménem, termínem, počtem lidí a telefonem. Červená odesílací akce je dobře vidět. | Na závěr seskupit návštěvnické údaje, dát výrazný odkaz na trasu a kontakty zobrazit jako přímé odkazy. Rezervační akce získá vlastní prostor po potvrzení kanálu a způsobu vyřizování. |
| 9 · Patička | Po velkém odstupu končí stránka nízkou patičkou. Značka je vlevo, drobný právní text uprostřed a sociální ikony vpravo. Podklad je o odstín tmavší. | Použít střídmou patičku se značkou, odkazy na sítě a ověřenými právními údaji. Na mobilu se prvky seřadí pod sebe. |

Na snímcích nejsou fotografie. Atmosféru vytváří skoro černé plochy, lokální záře, tenké okraje a střídání velkých bílých patkových nadpisů s drobnějšími bezpatkovými popisky. Desktopová hlavička zabírá přibližně 80 px. Mezery uvnitř skupin jsou v řádu desítek pixelů a odstupy mezi sekcemi několikanásobně větší. Pro El Infierno navrhuji podobné střídání hustoty obsahu a klidného prostoru.

## Navržená kompozice

- **Pořadí stránky.** Úvod → O baru → Nabídka → Galerie → Události → Návštěva a kontakty → Patička. Události se zobrazí, když bar zveřejní aktuální program a zapne sekci. Dnešní otevírací doba v úvodu odkazuje na úplný rozpis u kontaktů.
- **Úvod.** Vlevo velký název El Infierno, několik řádků textu a dvě praktické akce. Vpravo přechází měkké červené světlo do černého pozadí. První velkou fotografii umístit vedle představení baru. Tím si začátek udrží jasnou typografickou hierarchii a prostor dostane vlastní obrazový moment.
- **Barvy a detaily.** Pracovní paleta má černé pozadí `#100E0F`, tmavší povrch pro seskupené údaje `#1A1718`, bílou s mírně teplým tónem `#F5F1ED` a červený akcent `#BD242D`. Červená zvýrazní hlavní akce, linky a několik drobných značek. Pro dlouhé texty a malé štítky se barva zvolí podle ověřeného kontrastu. Motiv kovových spojů se může opakovat v rámech fotografií a na dělicích linkách.
- **Typografie.** Pro nadpisy vyzkoušet ostré patky a méně ornamentální tvary než v referenci, například Gloock k posouzení. Pro text, ceny a navigaci vyzkoušet Instrument Sans. První návrh prověřit s delšími španělskými a anglickými nadpisy i se španělskou diakritikou. Typografické zobrazení názvu je součástí návrhu a čeká na podklady ke značce.
- **Mobil.** Kompaktní hlavička se značkou, přepínačem jazyka a tlačítkem nabídky stránek. Úvod, galerie i seznam nápojů přejdou do jednoho sloupce. Nabídka a trasa jsou dostupné už z úvodu. Ceny zůstanou čitelné vedle názvů nebo pod nimi podle dostupného místa. Skoky na sekce zohlední výšku hlavičky.

## Obsah a rozhodnutí k posouzení

Potvrzené jsou černá, červená a bílá, důraz na mobil, španělština jako výchozí jazyk a nezávislá editace angličtiny. Konkrétní barvy, typografie, pořadí sekcí a hlavní akce jsou návrh. Španělské a anglické obsahové texty včetně tlačítek se spravují v administraci. Fotografie, alternativní text a volitelné popisky používají knihovnu z [návrhu architektury](ARCHITECTURE.md). Všechny ukázkové texty a snímky zůstávají dočasné.

K posouzení je potřeba potvrdit důraz na typografický úvod a fotografický blok o baru, skutečné kategorie nabídky, případné rezervace a podklady ke značce i fotografiím. Referenční seznam drinků, kontaktní údaje a filmové postavy se berou jako ilustrace struktury Nocturne.
