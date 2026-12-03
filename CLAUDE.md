# DiscMenu-Builder: Hinweise für Claude

Kurzer Überblick, damit eine neue Sitzung ohne den ganzen Verlauf weiterarbeiten kann. Ausführliches steht in `README.md` (Roadmap) und `docs/`.

## Zusammenarbeit
- Der Nutzer schreibt **Deutsch** und wird mit **"Du"** angesprochen. Antworten, Oberfläche, Doku und Commit-Texte sind deutsch.
- Der Nutzer arbeitet in kleinen Runden, gibt Rückmeldung mit Screenshots und ist neu bei Claude Code: Befehle kurz und einfach erklären.
- **Gemergt wird nur auf ausdrückliches "mergen"**. Vorher einen PR anlegen, CI abwarten, Stand berichten und fragen. Kein Force-Push (wird blockiert): bei einem bereits gemergten Branch `origin/main` per Merge zurückholen und normal pushen.
- Jeder PR bekommt eine Vorschau-Seite (`/pr/<Nummer>/`, `.github/workflows/preview.yml`), die beim Schließen oder Mergen gelöscht wird. Der Link steht im PR-Kommentar.
- Issues kommen über das Formular `.github/ISSUE_TEMPLATE/issue.yml`, `issue-labels.yml` setzt daraus Labels (Art, Bereich, `manuell testen`) und passt sie beim Bearbeiten an. Nur Labels aus `FORM` werden verwaltet, Besitzer-Labels (wontfix, in arbeit …) nie. Neue Auswahl braucht einen Eintrag in `FORM` (Test prüft das).
- Entwickelt wird auf dem in der Sitzung vorgegebenen Branch, ein neuer PR nur auf Wunsch.

## Aufbau
| Ordner | Inhalt |
|---|---|
| `app/` | **Gemeinsame Web-App** (eine `index.html`, reines HTML/CSS/JS ohne Build): Bereich **Menü** (früher Konfigurator: `menu.js`, `menu-core.js`, `menu.css`) und Bereich **Hülle** (DiscSleeve, früher Cover-Tool). `shell.js` schaltet ohne Neuladen um (`body[data-view]`, Adresse `#menue`/`#huelle`) |
| `src/`, `schema/`, `examples/` | Go-Builder und -Player, JSON-Schema des Menüs |
| `tools/cors-proxy/` | Cloudflare-Worker (Proxy für SteamGridDB, Steam, GOG, Epic), `VERSION` im Worker und `WORKER_VERSION` in `online.js` müssen übereinstimmen |
| `src/Proxy/` | Lokaler Proxy **DiscMenu-Proxy** (Go, Windows 11 und Linux, Port 8787, Fenster mit Log). `Version` und `allowedHosts` müssen dem Worker gleichen (`go test ./src/Proxy/` prüft das): Wer `worker.js` ändert, ändert hier mit. Gebaut mit `scripts/build.sh` |
| `tests/` | `*.test.js` (Node), `tests/ui/*.check.js` (Playwright) |
| `docs/` | Doku, u. a. `web-app.md` (die ganze Web-App) und `manuelle-pruefung.md` |

### Gemeinsame Seite und Hülle (`app/`)
- `index.html`: Leiste (`header.top`, Teile mit `data-view="menu"`/`"cover"` erscheinen nur im jeweiligen Bereich), `<section id="viewMenu">` (Disc-Menü, übersetzt; die nachgebaute Player-Ansicht `.stage` bleibt deutsch), `<section id="viewCover">`.
- CSS: `menu.css` nur unter `#viewMenu`, `style.css` nie dort (`:where(:not(#viewMenu, #viewMenu *))` an jeder Regel, neue Regeln genauso schreiben). Doppelte IDs vermeiden: der Menü-Teil nutzt `mDlg`, `mSave`, `mToast`.
- **Ein Projekt:** `extras.js` (Abschnitt "Gemeinsames Projekt") speichert Menü (`window.MenuApp` aus `menu.js`) und Hülle (`CoverApp`) zusammen: Browser-Speicher IndexedDB `discmenu-projekte`, Projektdatei über `project.js` (`pack`/`read`, Node-testbar): eine `recipe.json` (`format: discmenu-recipe`, Bereiche `game` = gemeinsam, `menu`, `cover`) plus `assets/`, `fonts/`. Der Builder liest sie (`src/Shared/recipe.go` `MenuFromRecipe`, gleiche Regel wie `menuJsonFromRecipe`). Ältere Dateien (menu.json, cover.json) werden gelesen, beim Speichern fragt die Seite vorher (`legacyKind`). Verknüpfte Felder (Spielname = Titel, Anbieter, Beschreibung, Größe, Cover = Frontcover) gleicht `fromMenu`/`fromCover` ab. Einstellungen: ein Dialog (`extras.js` `openSettings`).
- Reihenfolge: `extras.js` lädt nach `menu.js` und `project.js` (braucht `MenuApp`, `DiscProject`).
- `core.js`: Zustand und Regeln ohne Oberfläche (Hüllenmaße in **mm**, Anbieter, Vorlagen, `normalizeItem`/`normalizeBack`, `imageSpecs`). Hier liegt die Prüfung aller gespeicherten Werte.
- `app.js`: Formular, Vorschau (`transform: scale(var(--k))`), Bilder (IndexedDB, Datei-URLs), `CoverApp`-Schnittstelle.
- `back-design.js`: zeichnet Elemente der Rückseite (Text, Bild, Form) für Cover und Editor.
- `back-editor.js`: Rückseiten-Editor (Pop-up): Ziehen, Skalieren, Drehen, Formen mit Punkten, Vorlagen, Steam/GOG-Bildergalerie, Rückgängig.
- `extras.js`: Menüs und Dialoge (Daten von Steam/GOG, Projekt als ZIP, Einstellungen, SteamGridDB).
- `online.js`: Zugriffe auf Steam, GOG, SteamGridDB, Wikidata, Proxy. `files.js`/`zip.js`: Projektdatei (`cover.json` plus `images/`).
- `i18n.js` + `lang-en.js`: Oberfläche Deutsch/Englisch. **Jeder neue deutsche Text braucht einen englischen Eintrag** (`dict` für ganze Texte, `parts`/`rules` für zusammengesetzte). Der Test prüft das und dass jeder Schlüssel wirklich im Code vorkommt.
- Reihenfolge der Skripte in `index.html`: `i18n`, `lang-en`, `core`, `zip`, `online`, `files`, `back-design`, `app`, `back-editor`, `menu-core`, `menu`, `project`, `extras`, `shell`.
- Gedruckt wird A4 quer, Druckregeln in `style.css` (`@media print`).

## Tests (vor jedem Push ausführen)
```bash
npm test          # Logik-Tests, schnell
npm run test:ui   # Browser-Tests mit Playwright (Chromium ist vorinstalliert), dauert einige Minuten, läuft auch in der CI
npm run build     # Ein-Datei-Build: dist/DiscMenu-Builder.html
```
- Neue Funktion: Logik-Test in `tests/cover.test.js` oder `tests/cover-files.test.js`, Bedienung in `tests/ui/cover-back.check.js` (Dienste mit `page.route` nachbauen, keine echten Verbindungen).
- Nach Änderungen warten Tests auf den nächsten Frame (`waitForFunction`), nicht sofort `textContent` prüfen.
- Doku mitpflegen: `docs/web-app.md`, Roadmap in `README.md`, neue manuelle Prüfpunkte in `docs/manuelle-pruefung.md`.

## Roadmap (kurz, Details in `README.md`)
- Web-App zusammengeführt (eine Seite, ein Projekt, `recipe.json`), Englisch, Ein-Datei-Build und Release v1.0 sind fertig. Offene Punkte stehen als Issues mit Meilensteinen im GitHub Project (https://github.com/users/EinMensch002/projects/1). Issue-Kommentare an Tester schreibt Claude mit dem Hinweis, dass sie von Claude im Auftrag von EinMensch002 stammen.
- Browser-Tests setzen per `addInitScript` die Markierung `discmenu-seen` (sonst wäre beim "ersten Besuch" alles eingeklappt) und Deutsch als Sprache, falls keine gewählt ist (die CI hat einen englischen Browser).
- Rückseite: Umriss, eigene Vorlagen, eigene Schriften, Sichern/Einlesen mit Auswahl und 18 mitgelieferte Spiele-Schriften sind fertig (Format und Regeln: `files.js` `packBundle`/`planImport`/`applyImport`, Schriftliste in `back-design.js` `FONTS`, Dateien und Lizenzen in `app/assets/fonts/games/`). Eigene Schriften reisen in der Projektdatei (ZIP, Ordner `fonts/`, `files.js` `packProject`/`unpackProject`) mit. Offen: Raster im Editor. Ein-Datei-Build: `npm run build` (`scripts/build-single.js`), Bilder im Code immer über `asset()`/`setImg()` setzen, sonst fehlen sie in der einen Datei.
- Offene manuelle Prüfungen (echter Druck, Firefox/Safari, echter Proxy) stehen in `docs/manuelle-pruefung.md`.
