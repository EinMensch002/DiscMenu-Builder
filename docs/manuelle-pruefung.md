# Manuelle Prüfung der Web-App

Die Web-App ist mit nachgebauten Diensten und im Browser-Druck getestet. Diese Punkte brauchen echte Dienste, echte Ordner, einen echten Drucker oder ein Tablet.

### Gemeinsame Seite und Projekt

- [ ] **Umschalten:** Oben zwischen "Menü" und "Hülle" wechseln (PC und Tab S10): Die Seite lädt nicht neu, Eingaben im jeweils anderen Bereich bleiben erhalten, die Knöpfe der Leiste passen sich an.
- [ ] **Alte Adressen:** `/disc-sleeve/` und `/cover/` öffnen direkt die Hülle, Neuladen bleibt im gewählten Bereich.
- [ ] **Einstellungen und Sprache:** "Einstellungen" öffnet in beiden Bereichen denselben Dialog. Schlüssel löschen, dann im anderen Bereich öffnen: auch dort leer. Die Sprache wechselt die Leiste und die Hülle (das Menü bleibt vorerst deutsch).
- [ ] **Verknüpfung:** Spielname im Menü ändern, zur Hülle wechseln: Titel geändert. Frontcover bei der Hülle setzen: im Menü als Cover des Spiels. Titel in der Hülle ändern: Spielname im Menü geändert.
- [x] **Neues Projekt:** Projekt → Neues Projekt leert Menü und Hülle. (Bestätigt vor v1.1: leert alles, Abschnitte eingeklappt.)
- [ ] **Projektdatei:** Speichern, Neues Projekt, Öffnen: Menü, Hülle und Bilder sind zurück. In der ZIP liegt nur eine `recipe.json` (keine menu.json, keine cover.json). Der Builder (`Builder.exe projekt.zip`) verarbeitet sie.
- [ ] **Alte Dateien:** Eine alte Rezept-ZIP, eine alte Hüllen-ZIP und eine Projektdatei der ersten Vorschau öffnen. Strg+S und "Speichern unter" zeigen zuerst den Hinweis "Neues Dateiformat", "Abbrechen" speichert nichts.
- [ ] **recipe.json bearbeiten:** Sonstiges → recipe.json bearbeiten: Reiter Gemeinsam, Menü, Hülle; den Titel unter "Gemeinsam" ändern, übernehmen: Menü und Hülle zeigen ihn.
- [ ] **Spielordner einlesen:** Daten übernehmen → Spielordner einlesen, einen echten Spielordner (z. B. DISK 1 mit base_game, extras, Patches …) wählen. Der Vorschlag stimmt im Wesentlichen, eine Zeile umstellen, übernehmen: Einträge stehen im Menü, "Disc-Ordner prüfen" findet alle Pfade.
- [ ] **Rückenlogo:** Spiel-Logo auf dem Rücken, dann Anbieter und Hülle (Normal, Slim, Blu-ray) wechseln: Das Logo springt nicht und sitzt sofort richtig.
- [x] **Erster Besuch:** In einem privaten Fenster öffnen: Alle Bereiche der Hülle sind eingeklappt, die Sprache folgt dem Browser (englischer Browser: Englisch). Nach dem Neuladen bleibt alles so, wie man es eingestellt hat. (Bestätigt vor v1.1 im privaten Fenster.)
- [ ] **Sprungleiste (auch auf dem Tablet):** Knöpfe oben im Formular zeigen den Abschnitt oben, nicht in der Mitte. (Auf dem Tablet sprang der Abschnitt zu tief, weil die zweizeilige Leiste die Sprungleiste verdeckte. Behoben: Die Sprungleiste hängt jetzt an der echten Höhe der Leiste, bitte erneut prüfen.)
- [ ] **Vorschau im frei verschiebbaren Fenster (#53):** Auf dem Tablet die Seite als schwebendes Fenster öffnen und die Fenstergröße mehrmals ändern: Das Cover füllt die Vorschau immer genau aus und wird weder breiter noch schmaler.
- [ ] **Sprache hin und zurück (#62):** Daten von Steam übernehmen, oben auf English und wieder auf Deutsch stellen: Die Beschriftung des Covers (Spielfunktionen, Mindestanforderungen, Rückseite) ist wieder deutsch. Wer selbst "English" als Beschriftung gewählt hat, behält sie.
- [ ] **Sofort sichern:** Etwas ändern und die Seite gleich neu laden (oder auf dem Tablet die App wechseln): Die Änderung ist noch da.
- [ ] **Veralteter Worker:** Mit einem alten Worker die SteamGridDB-Suche öffnen: Oben steht ein Hinweis mit Link zur Anleitung "Worker aktualisieren".
- [ ] **Design:** Menü und Hülle sehen gleich hell aus (Farben, Knöpfe, Felder), auch auf dem Tablet.
- [ ] **Drucken:** Aus dem Bereich "Hülle" erscheint nur das Blatt, nichts vom Menü.

### Bereich Disc-Menü

Diese Punkte lassen sich nicht automatisch testen, weil sie echte Dienste oder echte Browser brauchen. Abhaken, sobald geprüft, und Auffälligkeiten als Issue anlegen. Voraussetzung für die Dienste: ein eigener Proxy (siehe [steamgriddb.md](steamgriddb.md)) und ein SteamGridDB-Schlüssel.

### Beschreibungssuche (mit Proxy)

- [ ] **Steam:** "Beschreibung suchen" für ein bekanntes Spiel (z. B. Portal 2). Es erscheint ein deutscher Text.
- [ ] **GOG:** Suche liefert einen Treffer mit Text. Falls nicht: Fehlermeldung notieren, Antwortformat von `https://catalog.gog.com/v1/catalog?query=like:<Name>` und `https://api.gog.com/products/<id>?expand=description` prüfen.
- [ ] **Epic:** Suche liefert einen Treffer (läuft über die geratene Shop-Adresse bei `store-content.ak.epicgames.com`). Bei Spielen mit ungewöhnlichem Namen kann das scheitern, das ist bekannt.
- [ ] **Übersetzung:** Ein englischer Text wird über MyMemory ins Deutsche übersetzt, auch bei langen Texten (mehrere Teile).
- [ ] **Nur eine Quelle fällt aus:** Die übrigen Quellen zeigen weiterhin Treffer, die Fehlermeldung erscheint nur einmal.

### SteamGridDB

- [ ] Spiel hinzufügen (Suche, Cover und Hintergrund wählen).
- [ ] Bildsuche pro Feld (Cover, Hintergrund).
- [ ] Einstellungen sichern und wieder einlesen, einmal ohne und einmal mit Passwort.

### Browser

- [ ] **Chrome am Computer:** ZIP mit "Speichern unter" und mit "Überschreiben". Import über den Dateidialog verknüpft die Datei.
- [ ] **Chrome am Computer:** "Disc-Ordner prüfen" mit einem echten Disc-Ordner (oder einem Ordner, der so aufgebaut ist).
- [ ] **Android-Chrome:** Bedienung per Touch, Bilder per Antippen, Export als Download, Vorschau und JSON-Ansicht lesbar.
- [ ] **Firefox oder Safari:** Alles außer Dateiauswahl, Überschreiben und Disc-Prüfung funktioniert.

### Bereich Cover & Hülle

Diese Punkte brauchen echte Dienste und einen echten Drucker. Voraussetzung für die Dienste: derselbe Proxy und SteamGridDB-Schlüssel wie im Disc-Menü (Einstellungen im Cover & Hülle prüfen, auf Pages sollten sie schon da sein).

### Steam und SteamGridDB (mit Proxy)

- [x] **Steam:** "Anforderungen von Steam" mit einem bekannten Spiel (z. B. Portal 2). Die Suche liefert Treffer, die Anforderungen erscheinen (Windows-Versionen, Prozessor, Grafik, Speicher, DirectX), und "Übernehmen" füllt die Felder. (Bestätigt: Suche und Übernahme funktionieren mit dem echten Dienst und Proxy.)
- [ ] **Steam per Adresse:** Die Adresse einer Steam-Seite (oder die App-ID) in das Suchfeld einfügen führt direkt zu den Anforderungen.
- [x] **Verbindung testen** in den Einstellungen zeigt für Steam-Shop und SteamGridDB je ein Häkchen. (Bestätigt: alle Dienste zeigen ein Häkchen, mit Steam, SteamGridDB, GOG-Katalog, Wikidata und Brandfetch.)
- [ ] **Steam, Sonderfälle:** Ein altes Spiel ohne Angaben, ein Spiel nur mit Freitext bei den Anforderungen und eines mit deutschem Shop-Text. Notieren, was nicht erkannt wird.
- [ ] **Funktionen:** Die gesetzten Spielfunktionen stimmen mit dem Steam-Shop überein (Single-Player, Mehrspieler, Co-op, Erfolge, Cloud Saves, Controller).
- [ ] **SteamGridDB:** Suche über das 🔎 am Frontcover. Hochformat-Cover erscheinen, die Übernahme klappt (Bild wird über den Proxy geladen).
- [ ] **Rückseite und Logo:** Hintergründe (Hero) und Logos lassen sich laden und übernehmen.
- [ ] **Fehlerfälle:** Falscher Schlüssel, falsche Proxy-Adresse und ohne Proxy zeigen eine verständliche Meldung.
- [x] **Lokaler Proxy unter Windows 11:** `DiscMenu-Proxy.exe` per Doppelklick starten (SmartScreen: Trotzdem ausführen). Das Fenster zeigt die Adresse, Umlaute sind lesbar. In der Web-App "Lokalen Proxy eintragen", Speichern, "Verbindung testen": Chrome fragt nach dem Zugriff aufs lokale Netzwerk, nach "Zulassen" steht "Version 3 (aktuell, lokaler Proxy)" und im Fenster erscheinen die Anfragen. Steam-Import funktioniert. Fenster schließen: Die Web-App meldet "Der lokale Proxy antwortet nicht". (Bestätigt in der Vorschau zu #75: Verbindungstest, Steam-Suche und SteamGridDB-Bilder laufen über den lokalen Proxy, das Fenster zeigt die Anfragen.)
- [x] **USK-Raute abdunkeln und Spiele ab 1:** Haken "Auch die Raute abdunkeln" wirkt, im Disc-Menü heißen die Spiele "Spiel 1", "Spiel 2". (Bestätigt vor v1.1.)
- [x] **Einzeldatei mit lokalem Proxy:** `DiscMenu-Builder.html` vom PC geöffnet, ein ganzes Spiel mit dem lokalen Proxy erstellt (Steam, SteamGridDB, Beschreibungen). Port belegt: Meldung erscheint, mit anderem Port (z. B. 8788) läuft alles. (Bestätigt vor v1.1.)
- [ ] **Lokaler Proxy unter Linux:** `discmenu-proxy` und `start-proxy.sh` in einen Ordner, `./start-proxy.sh` starten (auch per Doppelklick), dann wie unter Windows prüfen. Zweites Fenster bei laufendem Proxy: meldet, dass Port 8787 belegt ist, und wartet auf Enter.

### Einstellungen und Projekt

- [ ] **Einstellungen sichern** (mit Dialog zur Dateiauswahl in Chrome oder Edge): Datei mit und ohne Passwort speichern, löschen, wieder einlesen.
- [ ] Eine im **Disc-Menü** gesicherte Einstellungsdatei lässt sich im Cover & Hülle einlesen (und umgekehrt).
- [ ] **Projekt exportieren** und wieder **importieren**: Einstellungen und Bilder sind danach wie vorher.

### Ausdruck

- [ ] **Naht:** Im Ausdruck ist zwischen Rücken und Vorderseite kein heller Strich zu sehen (besonders an der Kopfleiste).
- [ ] **Minimum und Empfohlen:** Steam-Spiel mit beiden Listen übernehmen. Die Tabelle auf der Rückseite zeigt beide Spalten, nichts ist abgeschnitten. Ausdrucken und prüfen, ob die kleine Schrift gut lesbar ist.
- [ ] **Steam-Übernahme:** Prozessor und Grafikkarte erscheinen als einzelne Einträge in den Auswahlfeldern (z. B. Cyberpunk 2077: GeForce GTX 1060 6 GB, Radeon RX 580 8 GB, Arc A380 als Text), jeder in einer eigenen Zeile.
- [ ] Hülle drucken (A4 quer, 100 %, Ränder "Keine", Hintergrundgrafiken an) und nachmessen: Cover 273 × 183 mm, Rücken 14 mm, Schnittmarken an den Ecken.
- [ ] Schnittmarken und Falzmarken treffen die Kanten der echten Hülle.
- [ ] **Slim:** 266 × 183 mm mit 7 mm Rücken.
- [ ] **Blu-ray-Vorlage:** Die Richtwerte (269 × 148 mm, 14 mm Rücken) passen zu deinem Einleger, sonst eigene Maße notieren und das Ergebnis melden.
- [ ] Der Titel auf dem Rücken liest sich in der Hülle richtig herum, USK vorn (35 mm) und das Motiv sind nicht abgeschnitten.
- [ ] Die Leiste und alle drei Anbieter (GOG in allen sechs Varianten) sehen gedruckt gut aus (Farben, Lesbarkeit). Bei der Leiste: Die Akzentlinie läuft sauber über den Rücken, das Logo oben ragt nirgends heraus.

- [ ] **Steam-Import mit Titel und Cover:** Nach dem Übernehmen steht der Spielname auf dem Rücken und das Steam-Hochformat-Cover vorn. Falls das Cover nicht lädt: Meldung lesen (meist ist der Proxy-Worker veraltet).
- [x] **Steam-Import bei noch nicht erschienenen Spielen (#72):** Mit Worker Version 3 ein Steam-Spiel übernehmen, das noch nicht erschienen ist ("Demnächst verfügbar"): Das Hochformat-Cover lädt. Hat Steam kein Logo, steht der Titel auf dem Rücken, ein grauer Hinweis (kein roter Fehler) sagt das, und der Knopf heißt "Fertig". (Cover in der Vorschau zu #74 bestätigt.)
- [x] **Links bei veraltetem Worker (#71):** Mit einem alten Worker (Version 2) eine Steam-Suche auslösen, die scheitert: "Anleitung zum Proxy" heißt dann "Anleitung: Worker aktualisieren" und führt dorthin. Auch im Verbindungstest steht bei "Proxy-Worker" der Link.
- [x] **SteamGridDB ohne Schlüssel (#70):** API-Schlüssel leeren, Proxy eingetragen, "Verbindung testen": SteamGridDB steht gelb mit ⚠ "Server erreichbar, kein API-Schlüssel eingetragen". (Bestätigt in der Vorschau zu #74: mit und ohne API-Schlüssel, mit altem und neuem Worker.)
- [ ] **Publisher-Logo (Wikidata):** 🔎 beim Publisher-Logo zeigt den Publisher aus dem Steam-Import vorbelegt, Logos erscheinen und lassen sich übernehmen (z. B. Valve, CD PROJEKT RED).
- [ ] **Symbole und Rücken:** Linien-Symbole, "PC" am Rückenfuß, mittiger Titel und das etwas größere Logo auf dem Ausdruck ansehen.
- [ ] **Steam und Epic Games:** Die dunkle Kopfleiste vorn (Logo, Schriftzug, Akzentlinie) und der dunkle Streifen mit den Spielfunktionen hinten gefallen auf dem Ausdruck, in beiden Stilen.
- [ ] **Speichern:** In Chrome/Edge: Speichern, etwas ändern, Strg+S, die Datei wird überschrieben (nicht neu angelegt) und wieder ladbar. In Firefox: Speichern lädt jedes Mal neu herunter.
- [ ] **Brandfetch:** Client-ID eintragen, im Publisher-Dialog die Quelle Brandfetch wählen (z. B. "Team Cherry"). Treffer erscheinen und das Logo lässt sich übernehmen. (Antwortformat und Bilder von Brandfetch wurden nur nachgebaut geprüft.)
- [ ] **GOG-Leiste:** Alle sechs Varianten auf dem Ausdruck zu hellen und dunklen Covern ansehen. Das Logo ist scharf, der Verlauf bei "durchscheinend" sieht gedruckt gut aus, "PC · DRM-FREI" ist lesbar. Auf einer Blu-ray-Hülle (148 mm hoch) reicht das Bild.
- [ ] **Rückenlogo und Publisher am Fuß:** Auf dem Ausdruck sind das gedrehte Logo und das Publisher-Logo unter "PC" gut lesbar. Bei einem Spiel mit Steam-Logo (`logo.png`) zeigt der Import es auf dem Rücken.
- [ ] **Bild über den Rücken:** Das Motiv geht an den Falzkanten ohne Sprung weiter, der Rücken ist nicht zu dunkel.
- [ ] **Hintergrund transparent (◧):** Bei Logos von Brandfetch verschwindet der weiße Hintergrund, die Kante hat keinen hellen Saum.
- [ ] **Breites Publisher-Logo (z. B. Valve):** Der Rücken bleibt 14 mm breit, das Logo steht gedreht über "PC", "PC" bleibt bei jedem Logo an derselben Stelle. Auf der Rückseite ragen Disc- und Publisher-Logo nicht unter den Rücken.
- [ ] **Falzmarken:** Die Falzmarken einschalten, das Blatt bleibt sichtbar (Vorschau und Druckansicht), kurze gestrichelte Striche stehen oben und unten außerhalb des Covers auf Höhe der Rückenkanten (nicht auf dem Cover).
- [ ] **Unterlage hinter dem Publisher-Logo:** Bei einem durchsichtigen Logo auf unruhigem Frontbild hilft Weiß oder Schwarz, auf dem Ausdruck gut lesbar.
- [ ] **Browser-Speicher:** Bilder laden, Seite neu laden, alles ist wieder da. Zurücksetzen leert ihn. (In Firefox und Safari ebenfalls prüfen.)
- [ ] **Rückenbild:** Ein breites Bild (SteamGridDB-Hintergrund) als Rückenbild laden, Ausschnitt und Abdunkeln einstellen, auf dem Ausdruck gut lesbar.
- [ ] **Rückseite:** Die schmale Spalte mit Publisher, Disc und USK wirkt aufgeräumt, die Angaben sind groß genug lesbar.
- [ ] **Minimum/Empfohlen:** "Minimum" und "Empfohlen" stehen mittig über ihrem Text, gleiche Sätze bei "Sonstiges" mittig über beiden Spalten, die Schrift ist gedruckt lesbar.
- [ ] **Frontbild einpassen:** Auf einer Blu-ray-Hülle (148 mm hoch) mit einem Hochformat-Cover: "Strecken" füllt die Fläche, "Zuschneiden" mit Zoom und Ausschnitt sieht gedruckt gut aus.
- [ ] **USK-Hintergrund:** Bei 0 % steht nur die Raute (kein roter Rand), bei 100 % wie gewohnt. Auf der Rückseite nur die Raute.
- [ ] **GOG-Varianten:** Weiß, Warmweiß, Durchsichtig weiß, Durchsichtig schwarz, Dunkel und Dunkel mit Violett-Hauch sehen gedruckt gut aus. Bei "durchscheinend" kein Strich links oder rechts oben in der Leiste (Linien im Bild selbst sind Teil des Covers). "Rücken hell" und die Farbe von "PC" (Weiß/Schwarz) wirken auf dem Ausdruck gut.
- [x] **Englische Oberfläche:** Sprache oben auf English stellen: alle Beschriftungen, Dialoge und Meldungen sind englisch, das Feld "Sprache der Beschriftung" fehlt, das Cover ist englisch beschriftet. (Oberfläche angesehen und für gut befunden.)
- [ ] **Standardstart:** Nach "Zurücksetzen" ist GOG, normale Hülle, DVD, Durchsichtig schwarz mit passendem dunklem Rücken und sichtbarem GOG.COM eingestellt, die Falzmarken stehen unten und oben außerhalb des Covers.
- [ ] **Negative Abstände am Rücken:** Ein Rückenlogo mit viel leerem Rand lässt sich mit negativen Abständen größer ziehen. Zur Seite wird abgeschnitten (nichts auf der Vorderseite), nach oben und unten prüfen, ob etwas Wichtiges überdeckt wird.
- [x] **Daten von GOG (echter Dienst):** Mit eingerichtetem Proxy ein GOG-Spiel suchen und übernehmen. Titel, Publisher, USK, Funktionen und Anforderungen stimmen, der Proxy-Worker ist aktuell. Das GOG-Cover ist erwartungsgemäß klein. (Bestätigt für Suche, Titel, Publisher, USK, Funktionen und Anforderungen von Cyberpunk 2077. Hinweis: Bei GOG sind die Anforderungen vieler Spiele knapp oder uneinheitlich geführt, das liegt an GOG. Offen: Logo und Hintergrund wirklich laden, siehe nächster Punkt.)
- [x] **dpi-Hinweis:** In der SteamGridDB-Auswahl steht zu jedem Bild die dpi auf der Hülle, die Werte passen zu den Bildmaßen. (Bestätigt: 600 × 900 zeigt rund 118 dpi.)
- [ ] **GOG-Bilder laden (echter Dienst):** Im Dialog "Daten von GOG" das Spiel-Logo und den Hintergrund ankreuzen und übernehmen: Das Logo erscheint als Rückenlogo (transparent), der Hintergrund als Rückseite oben.
- [ ] **Verbindung testen (neu):** In den Einstellungen stehen jetzt auch "GOG-Spieldaten" und "GOG-Bilder" mit Häkchen, im Disc-Menü zusätzlich Steam-Shop, GOG-Katalog, GOG-Spieldaten, Epic Games Store und Übersetzung. Ein veralteter Proxy-Worker zeigt dabei "Der Proxy erlaubt ... nicht".
- [ ] **Mods bleiben beim Import:** "Mods" bei den Spielfunktionen einschalten, danach Daten von Steam oder GOG übernehmen: "Mods" bleibt gesetzt, die anderen Funktionen kommen vom Laden.
- [ ] **Proxy-Worker-Version:** Mit dem alten (noch nicht aktualisierten) Worker zeigt "Verbindung testen" ein Kreuz bei "Proxy-Worker" mit dem Hinweis, den Code einzuspielen. Nach dem Einspielen von `worker.js` (Version 3) steht dort "Version 3 (aktuell)" mit Häkchen, auch im Disc-Menü.
- [ ] **Rückseiten-Editor:** Vorlage "Beschreibung und Bildleiste" wählen, echte Screenshots von Steam oder GOG hinzufügen (Galerie), Rand "Ausgerissen" und "Weicher Rand" ausprobieren, ausdrucken: Die Ränder sehen im Druck wie in der Vorschau aus, Text ist lesbar, nichts rutscht an die Kante oder unter den Rücken. Auf einer Blu-ray-Hülle (148 mm) die Höhen unten anpassen.
- [ ] **Schriften:** Die gewählten Schriftarten (Serif, Plakat, Schreibmaschine, Handschrift) erscheinen auf Windows, macOS und Linux; wo eine fehlt, fällt sie auf eine ähnliche zurück und der Text passt sich dem Platz an.
- [ ] **Spiele-Schriften:** Im Editor jede der 18 Schriften wählen und ausdrucken: Alle sehen anders aus, Umlaute und ß sind da, nichts wird abgeschnitten (Schrift passt sich dem Platz an). Auch in Firefox prüfen, ob das Dropdown die Schriften zeigt.
- [ ] **Bilder von Steam und GOG:** In der Galerie funktionieren Suche, Vorschaubilder und das Laden der großen Bilder auch mit dem echten Proxy (Steam-Screenshots, GOG-Screenshots und Hintergrund).
- [ ] **Eigene Vorlagen und Schriften zwischen Geräten:** Im Editor eine Vorlage speichern und eine echte Schriftdatei (z. B. von Google Fonts) hinzufügen, im Text benutzen. Unter Einstellungen alles sichern (mit Passwort) und auf einem anderen Rechner oder Browser einlesen: Vorlage und Schrift sind da, der Text sieht gleich aus, vorhandene Zugangsdaten werden nur nach Rückfrage überschrieben. Eine Datei nur mit Vorlagen darf die Zugangsdaten nicht verändern.
- [ ] **Rand von Formen:** Eine Form mit "Rand (mm)" (z. B. 1,5) und anderer Farbe ausdrucken: Der Rand sitzt innen an der Form, ist gleichmäßig dick (auch bei Dreieck, Stern, Kreis) und der orange Editor-Umriss ist nicht im Druck zu sehen.
- [ ] **Drehen und Vorlagen:** Ein Bild und einen Text drehen und ausdrucken (Rand "Ausgerissen" gedreht prüfen). Alle acht Vorlagen anwenden und mit echten Bildern füllen. "Durchgehendes Bild" einschalten und drucken: Das Bild geht über die ganze Rückseite, der Streifen unterbricht es, das weißliche Feld unten ist lesbar.
- [ ] **Eigene Schrift in der Projektdatei:** Eigene Schrift hinzufügen, in einem Text benutzen, Projekt als ZIP speichern. In einem anderen Browser (oder nach dem Löschen der Schrift in den Einstellungen) die ZIP öffnen: Die Schrift ist wieder da (Hinweis im Fenster), der Text sieht gleich aus. Nochmal öffnen: keine doppelte Schrift.
- [ ] **Issue-Formular:** Mit einem zweiten Konto ohne Rechte über "New issue" das Formular ausfüllen (Art, Bereich, "echtes Gerät" ankreuzen): Nach etwa einer Minute stehen die passenden Labels am Issue. Danach das Issue bearbeiten und einen Bereich abwählen: Das Label verschwindet, ein von Dir gesetztes `in arbeit` bleibt.
- [ ] **Vorschau für Pull Requests:** Im PR erscheint ein Kommentar mit Links, die Seite lädt nach ein bis zwei Minuten und zeigt die Änderung. Nach dem Schließen oder Mergen ist der Link weg (nach ein bis zwei Minuten 404).
- [ ] **Spielfunktionen mit allen elf Symbolen (Issue #23):** Alle Spielfunktionen wählen, einmal auf Deutsch, einmal auf Englisch, bei GOG, Epic und Steam: Keine Beschriftung ragt in die Nachbarn, alles bleibt lesbar. Ausdrucken und die Größe der Schrift prüfen (auf Englisch etwa 3,6 pt).
- [ ] **Durchgehendes Bild in der Vorschau:** Ein Bild bei "Rückseite oben" laden, Haken "Ein durchgehendes Bild" setzen: Das Bild ist in der Vorschau über die ganze Rückseite zu sehen, kein grauer Platzhalter darüber. Haken weg oder Bild entfernen: Platzhalter bzw. getrennte Bilder wie vorher. Ein neues Projekt startet mit zwei getrennten Bildern.
- [ ] **Auswahlrechteck:** Im Editor auf leerer Fläche (mit Maus und mit dem Finger auf dem Tablet) ein Rechteck aufziehen: Berührte Elemente werden gewählt, die Seite scrollt dabei nicht. Mit Strg/Umschalt bleibt die Auswahl erhalten. Gedrehte Elemente werden erfasst.
- [ ] **Mehrfachauswahl:** Mehrere Texte und Bilder mit Strg oder Umschalt wählen (auch auf dem Mac mit Cmd), gemeinsam verschieben und mit dem Griff drehen: Jedes Element dreht sich um die eigene Mitte, die Anordnung bleibt, nichts springt. Ausdrucken und prüfen.
- [ ] **Formen:** Dreieck, Stern und freie Fläche anlegen, Punkte ziehen (Einrasten prüfen), ein Bild in eine Form legen und im Ausschnitt verschieben und zoomen. Vorlage "Zersplittert" mit vier echten Bildern füllen und ausdrucken: Die schrägen Kanten schließen sauber aneinander, die graue Hilfsebene erscheint weder auf dem Cover noch im Druck.
# Manuelle Prüfung von Player und Builder

Der Player wurde bisher nur unter Linux (Xvfb) und als Windows-Build geprüft. Diese Punkte brauchen echte Systeme.

## Windows 10/11

- [ ] `Builder.exe` mit einer Projektdatei aus der Web-App: Menü-EXE entsteht. Drag-and-drop auf `Builder.exe` zeigt am Ende "Enter drücken".
- [ ] Die Menü-EXE startet per Doppelklick (SmartScreen-Warnung ist erwartet). Auswahlseite und Spielseite sehen aus wie im Disc-Menü-Vorschau.
- [ ] Hover- und Klick-Sound sind zu hören.
- [ ] **Normal installieren** mit einem echten GOG-Installer: Rechteabfrage erscheint, Installer läuft, das Menü zeigt danach "Fertig".
- [ ] **Still installieren** (Zielordner wählen): kein Installerfenster, Balken bewegt sich, Ergebnis stimmt, Spiel liegt im Zielordner.
- [ ] Installer abbrechen oder scheitern lassen: Meldung mit Exit-Code und Protokoll.
- [ ] "Durchsuchen ..." öffnet den Ordnerdialog, Strg+V fügt im Zielordner-Feld ein.
- [ ] Nach einer normalen Installation wird der Ordner in der Registry erkannt (siehe "Installiert nach") und für DLCs vorgeschlagen.
- [ ] Extras öffnen: Datei, Ordner und Link.
- [ ] Menü schließen, während ein Installer läuft: wird abgelehnt.
- [ ] Der Player sieht der Vorschau im Disc-Menü ähnlich (Layout, Farben, Abzeichen). Abweichungen als Issue melden, die Vorschau soll den Player abbilden.
- [ ] Hohe Bildschirmauflösung (150 % Skalierung): Schrift und Bedienelemente sind scharf und passend groß.

## Wine und Proton

- [ ] `wine Menue.exe -selftest` und `wine Menue.exe -version` geben Text aus.
- [ ] Das Fenster öffnet sich mit dem Standard (Direct3D 11). Sonst: `-graphics opengl`.
- [ ] Ohne Audiogerät startet das Menü trotzdem.
- [ ] Bedienung mit Maus, Mausrad und Tastatur.
- [ ] Installer starten, normal und still. Zielordner liegt im Präfix.
- [ ] Extras öffnen (Ordner und Link öffnen sich auf dem Linux-Desktop).
- [ ] Proton: als Nicht-Steam-Spiel gestartet, Disc-Wurzel stimmt (sonst `-disc`).
- [ ] CI-Job "Wine-Rauchtest" in GitHub Actions läuft grün.

## Echte Disc

- [ ] Menü-EXE und Inhalte brennen, finalisieren und von der Disc starten: Pfade stimmen, Installer sind erreichbar.
- [ ] `Builder.exe -disc <Disc-Ordner>` meldet keine fehlenden Dateien.

