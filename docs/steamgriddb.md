# SteamGridDB, Beschreibungen und Übersetzung

Die Web-App kann Spiele und Bilder bei [SteamGridDB](https://www.steamgriddb.com/) suchen und Beschreibungstexte aus dem Steam-Shop, von GOG und aus dem Epic Games Store holen. Das spart das Heraussuchen von Covern und das Abtippen von Texten.

## Was möglich ist

1. **Spiel über SteamGridDB hinzufügen** (Knopf in der Spieleliste):
   - Titel eingeben, Spiel aus den Treffern wählen.
   - Ein Cover aus den Bildern des Spiels auswählen (Hochformat, Querformat oder alle Formate). Bilder mit deutscher Sprache stehen zuerst.
   - Eine Beschreibung wird gesucht (siehe unten) und lässt sich vor dem Übernehmen ändern.
   - Das Spiel wird mit Name, Cover und Beschreibung angelegt. Ist nur das leere Standard-Spiel vorhanden, wird dieses ersetzt.
2. **Normal hinzufügen** (Knopf "+ Spiel hinzufügen") und danach bei jedem Bildfeld auf **"Bei SteamGridDB suchen"** klicken. Das geht für das Cover eines Spiels, für Bilder von DLCs, Patches und Extras und für das Hintergrundbild der Disc (dort werden "Heroes" angeboten).
3. **Beschreibung suchen:** Bei jedem Beschreibungsfeld (Spiele und Einträge) gibt es den Knopf "Beschreibung suchen". Er braucht keinen SteamGridDB-Schlüssel, aber den Proxy (siehe unten).

Die gewählten Bilder werden wie selbst hinzugefügte Bilder verkleinert und im Rezept gespeichert. Es werden keine Links gespeichert, die ZIP funktioniert also auch ohne Internet.

## Beschreibungen

Die Suche fragt drei Quellen gleichzeitig ab und zeigt deutsche Texte zuerst. Pro Quelle gibt es bis zu drei Treffer. Die Reihenfolge richtet sich danach, wie genau der Titel passt (genauer Treffer, Titel beginnt mit dem Suchbegriff, Titel enthält ihn). Die Treffer lassen sich in einer Auswahl wechseln, der Text ist immer bearbeitbar. Unter dem Textfeld stehen Titel und Adresse des Treffers, damit man erkennt, ob es das richtige Spiel ist.

| Quelle | Inhalt | Hinweise |
|---|---|---|
| Steam-Shop | Kurzbeschreibung, auf Deutsch angefragt (gibt es keinen deutschen Text, kommt der englische) | Läuft die Suche über SteamGridDB, wird zuerst die dort hinterlegte Steam-Kennung des Spiels benutzt. |
| GOG | Beschreibung aus dem GOG-Katalog, auf Deutsch angefragt, auf etwa 700 Zeichen gekürzt | Inoffizielle Schnittstellen, die auch der GOG-Shop selbst nutzt. Sie können sich ändern. Besonders sinnvoll für GOG-Klassiker. |
| Epic Games Store | Beschreibung der Shop-Seite, auf Deutsch angefragt | Es gibt keine öffentliche Suche. Die Web-App rät die Adresse der Shop-Seite aus dem Titel (z. B. "Cyberpunk 2077" wird zu `cyberpunk-2077`). Das klappt nur bei Spielen, deren Adresse so heißt. Inoffiziell. |

Alle drei Quellen brauchen im Browser den Proxy (siehe unten). Die Antwortformate von GOG und Epic stammen aus öffentlichen Beschreibungen inoffizieller Programmbibliotheken und wurden nur mit nachgebauten Antworten getestet. Liefert eine Quelle nichts, steht der Grund unter dem Textfeld.

Die Spracherkennung ist eine einfache Wortprüfung und kann bei sehr kurzen Texten danebenliegen.

**Übersetzen:** Bei englischen Texten erscheint der Knopf "Ins Deutsche übersetzen". Die Übersetzung läuft über den kostenlosen Dienst MyMemory, ohne Schlüssel und ohne Proxy. Sie ist maschinell und eher einfach, also kurz prüfen. Der Dienst hat ein Tageslimit. Ist es aufgebraucht, kommt eine Meldung, und es klappt später wieder. Der Text wird dafür an MyMemory gesendet.

Die Texte gehören den jeweiligen Shops und Rechteinhabern. Wer Discs veröffentlicht oder weitergibt, sollte das beachten.

Nicht jedes Spiel steht in allen drei Shops. Findet keine Quelle etwas, bleibt das Feld zum Selbstschreiben.

## Einrichten (SteamGridDB)

1. Kostenloses Konto bei [SteamGridDB](https://www.steamgriddb.com/) anlegen und auf der Seite [API-Schlüssel](https://www.steamgriddb.com/profile/preferences/api) im Profil einen Schlüssel erzeugen.
2. In der [Web-App](https://einmensch002.github.io/DiscMenu-Builder/) oben auf **Einstellungen** klicken, den Schlüssel eintragen und mit **Verbindung testen** prüfen.

Der Schlüssel liegt nur im lokalen Speicher des Browsers und wird nie in die ZIP oder `menu.json` geschrieben. Hinweis: Der lokale Speicher gilt pro Adresse. Auf `einmensch002.github.io` können auch andere Seiten desselben GitHub-Kontos darauf zugreifen. Wer das nicht möchte, öffnet die Web-App als lokale Datei.

## Einstellungen in einer Datei sichern

> Disc-Menü und Cover & Hülle nutzen denselben Dialog **Einstellungen** und dieselben Werte, einmal eintragen genügt. Beschreibung des Dialogs: [web-app.md](web-app.md#einstellungen-und-dienste).

Damit Schlüssel und Proxy-Adresse nicht jedes Mal neu eingetragen werden müssen (z. B. nach dem Löschen der Browserdaten oder auf einem anderen Gerät), gibt es im Dialog **Einstellungen** den Abschnitt "Einstellungen sichern":

- **In Datei sichern** öffnet ein Auswahlfenster (Zugangsdaten, eigene Vorlagen, eigene Schriften) und schreibt dann `discmenu-einstellungen.json`. Bietet der Browser eine Dateiauswahl an, kann man Ziel und Name wählen, sonst wird die Datei heruntergeladen.
- **Aus Datei einlesen** zeigt vorher eine Vorschau, bei schon gesetzten Werten wird gefragt.
- **Passwort (optional):** Ist ein Passwort eingetragen, wird die Datei verschlüsselt (AES-256 mit einem aus dem Passwort abgeleiteten Schlüssel, PBKDF2). Zum Einlesen wird dasselbe Passwort gebraucht, ein vergessenes Passwort lässt sich nicht wiederherstellen. Ohne Passwort steht der Schlüssel im Klartext in der Datei.

Die Datei enthält deinen API-Schlüssel. Sie gehört nicht in ein Repo und nicht in eine Rezept-ZIP. Im Repo ist `discmenu-einstellungen*.json` deshalb in der `.gitignore` eingetragen.

## Proxy (CORS)

Browser erlauben Anfragen an fremde Dienste nur, wenn diese es ausdrücklich erlauben. Bei SteamGridDB und dem Steam-Shop hat die direkte Anfrage aus dem Browser nicht funktioniert (Meldung in der Web-App). GOG und Epic sind ähnlich. Mit einem kleinen eigenen Proxy läuft die Anbindung. Nur die Übersetzung über MyMemory braucht keinen Proxy.

### Proxy einrichten (Cloudflare Worker)

1. Kostenloses Konto bei [Cloudflare](https://dash.cloudflare.com/sign-up) anlegen.
2. Im [Cloudflare-Dashboard](https://dash.cloudflare.com/) links in der Seitenleiste zuerst auf **Compute** (bzw. **Compute (Workers)**) klicken und darunter **Workers & Pages** öffnen. **Workers & Pages** steht nicht mehr direkt in der Seitenleiste, sondern unter Compute. Dort einen neuen Worker erstellen (Knopf **Create application** bzw. **Anwendung erstellen**).
3. Als Startpunkt **Mit Hello World beginnen** (englisch: *Start with Hello World!*) wählen. Das legt einen Worker mit einem kleinen Beispielcode an, den wir gleich ersetzen.
   **Nicht** die anderen Möglichkeiten wählen: weder ein Repository importieren (damit würde der Worker mit Git und einem Repo verbunden) noch eine Vorlage verwenden. Beides ist für den Proxy nicht nötig und führt nur zu Verwirrung.
4. Dem Worker einen Namen geben, z. B. `discmenu-proxy`, und auf **Deploy** (Bereitstellen) klicken. Der Beispielcode wird damit zum ersten Mal veröffentlicht.
5. Danach auf **Edit code** (Code bearbeiten) klicken. Im Editor den gesamten Beispielcode löschen.
6. Die Datei [tools/cors-proxy/worker.js](../tools/cors-proxy/worker.js) auf GitHub öffnen und den **ganzen** Inhalt kopieren (am einfachsten mit dem Kopieren-Knopf oben rechts über dem Code). Im Editor von Cloudflare einfügen und wieder auf **Deploy** klicken.
7. Die Adresse des Workers notieren, z. B. `https://discmenu-proxy.dein-konto.workers.dev`.
8. In der Web-App unter **Einstellungen** als Proxy-Adresse eintragen: `https://discmenu-proxy.dein-konto.workers.dev/?url={url}`. Das `{url}` am Ende muss genau so mitgeschrieben werden.
9. Mit **Verbindung testen** prüfen, ob es klappt.

Die Oberfläche von Cloudflare ändert sich gelegentlich, die Bezeichnungen können daher leicht abweichen. Die Schritte bleiben aber gleich.

### Worker aktualisieren

> **Lokaler Proxy (DiscMenu-Proxy)?** Dann gilt das hier nicht: einfach das Fenster schließen, die neue Datei aus dem [Release](https://github.com/EinMensch002/DiscMenu-Builder/releases/latest) holen und neu starten, siehe [Lokaler Proxy](#lokaler-proxy-windows-11-und-linux).

Ändert sich `worker.js` (z. B. für neue Dienste), muss der eigene Worker den neuen Code bekommen. **Verbindung testen** in den Einstellungen zeigt das an: In der Zeile **Proxy-Worker** steht dann ein rotes Kreuz mit "Bitte den aktuellen Worker-Code einspielen" (siehe unten). So geht es, die Proxy-Adresse in der Web-App bleibt dabei gleich:

1. Bei [Cloudflare](https://dash.cloudflare.com/) anmelden.
2. Links in der Seitenleiste auf **Compute** (bzw. **Compute (Workers)**) und dann auf **Workers & Pages** klicken.
3. In der Liste den eigenen Worker anklicken (z. B. `discmenu-proxy`).
4. Oben rechts auf **Edit code** (Code bearbeiten) klicken. Der Editor zeigt den bisherigen Code des Workers.
5. Den Code ersetzen, eine der beiden Möglichkeiten:
   - **Kopieren und einfügen:** Im Editor mit **Strg+A** alles markieren und löschen. Die Datei [tools/cors-proxy/worker.js](../tools/cors-proxy/worker.js) auf GitHub öffnen, den ganzen Inhalt kopieren (Kopieren-Knopf oben rechts über dem Code) und im Editor einfügen.
   - **Datei ersetzen:** `worker.js` von GitHub herunterladen (Knopf **Download raw file** über dem Code), im Editor links die bisherige Datei löschen und die heruntergeladene hochladen bzw. hineinziehen.
6. Oben rechts auf den blauen Knopf **Deploy** klicken. Nach zwei bis drei Sekunden läuft der neue Code.
7. In der Web-App unter **Einstellungen → Verbindung testen** prüfen: In der Zeile **Proxy-Worker** steht jetzt **Version … (aktuell)** mit grünem Häkchen. Steht noch die alte Version da, die Seite mit Strg+F5 neu laden und noch einmal testen.

Die Variable `ALLOWED_ORIGIN` (siehe unten) bleibt beim Aktualisieren erhalten, sie gehört zu den Einstellungen des Workers, nicht zum Code.

**Ist der Worker aktuell?** Der Worker meldet seine **Version** und die Liste der erlaubten Hosts (Abfrage `https://<dein-worker>/?info=1`). In den Einstellungen zeigt **"Verbindung testen"** dazu eine Zeile **"Proxy-Worker"**: **Version 3 (aktuell)** mit Häkchen, oder ein **Kreuz**, wenn der Worker zu alt ist (auch ein alter Worker ganz ohne Versionsangabe) oder einen Host nicht erlaubt, den die Tools brauchen, mit dem Hinweis, den aktuellen Code einzuspielen. Ein Worker mit einer **neueren** Version als die Seite kennt, steht **gelb** da (⚠): Die Seite funktioniert trotzdem, weil ein neuerer Worker nur Hosts dazubekommt. Meist ist dann die Seite veraltet (Zwischenspeicher: mit Strg+F5 neu laden, oder eine alte Einzeldatei: Link **Neueste Version** zum aktuellen Release). Häkchen sind **grün**, Kreuze **rot**. Zusätzlich steht jeder Dienst, der nicht erreichbar ist, einzeln mit Kreuz und Meldung da, und die Zeile oben nennt, wie viele und welche es sind. Beim Ändern von `worker.js` wird `VERSION` dort und `WORKER_VERSION` in `app/online.js` erhöht (ein Test prüft, dass beide gleich sind und der Worker alle Hosts der Web-App erlaubt).

Der Proxy leitet nur GET-Anfragen an `steamgriddb.com` (mit Unterdomains), `store.steampowered.com`, `api.steampowered.com` (Bildadressen neuerer Spiele), `steamcommunity.com` (vorgesehen für den Workshop), die Steam-Bildserver `*.steamstatic.com`, `catalog.gog.com`, `api.gog.com` und `store-content.ak.epicgames.com` weiter, ergänzt die CORS-Header und reicht den API-Schlüssel durch. Ändert SteamGridDB seinen Bild-Host, muss die Liste `ALLOWED_HOSTS` angepasst werden. Das Kontingent des kostenlosen Cloudflare-Tarifs reicht für diesen Zweck nach bisherigem Wissen aus, die aktuellen Grenzen stehen bei Cloudflare.

### Proxy auf die eigene Seite beschränken (empfohlen)

Ohne weitere Einstellung kann jede Webseite den Proxy benutzen und das Kontingent verbrauchen. Das lässt sich abstellen: Im Worker unter **Settings → Variables and Secrets** eine Variable `ALLOWED_ORIGIN` vom Typ Text anlegen, mit der Adresse der Seite, z. B. `https://einmensch002.github.io`. Mehrere Adressen werden mit Komma getrennt. Danach akzeptiert der Proxy nur noch Anfragen von dort. Wird die Web-App als lokale Datei geöffnet, geht das nicht mehr, dafür muss die Variable leer bleiben. Die Variable gibt es erst in der aktuellen Version von `worker.js`, ein älterer Worker muss dafür den neuen Code bekommen (einfügen und veröffentlichen).

Bilder werden zuerst direkt geladen und nur bei einem Fehler über den Proxy. Scheitert auch das, lässt sich das Bild bei SteamGridDB herunterladen und wie gewohnt in das Bildfeld ziehen.

### Lokaler Proxy (Windows 11 und Linux)

Statt des Cloudflare-Workers geht auf dem PC auch ein kleines Programm, das auf demselben Gerät läuft: **DiscMenu-Proxy**. Ein Cloudflare-Konto ist dafür nicht nötig. Er gilt aber **nur für den Browser auf diesem PC**. Auf Tablet oder Handy braucht es weiter den Worker.

1. Aus dem neuesten [Release](https://github.com/EinMensch002/DiscMenu-Builder/releases/latest) herunterladen:
   - **Windows 11:** `DiscMenu-Proxy.exe`. Beim ersten Start warnt Windows eventuell (SmartScreen): **Weitere Informationen → Trotzdem ausführen**.
   - **Linux:** `discmenu-proxy` und `start-proxy.sh` in denselben Ordner legen.
2. Starten:
   - **Windows:** Doppelklick auf `DiscMenu-Proxy.exe`.
   - **Linux:** `./start-proxy.sh` im Terminal (oder per Doppelklick, dann öffnet das Skript selbst ein Terminal).

   Es öffnet sich ein Fenster. Oben steht die Adresse, darunter erscheint jede Anfrage als eigene Zeile (`OK 200`, `GESPERRT` bei nicht erlaubten Adressen, `FEHLER`). **Solange das Fenster offen ist, läuft der Proxy.** Fenster schließen oder Strg+C beendet ihn.
3. In der Web-App unter **Einstellungen** auf **Lokalen Proxy eintragen** klicken (oder die Adresse `http://localhost:8787/?url={url}` selbst eintragen), **Speichern** und **Verbindung testen**. In der Zeile **Proxy-Worker** steht dann **Version … (aktuell, lokaler Proxy)**.
4. **Chrome und Edge fragen beim ersten Mal**, ob die Seite auf Geräte im lokalen Netzwerk zugreifen darf (Hinweis oben links an der Adressleiste). Mit **Zulassen** bestätigen. Wurde es abgelehnt, lässt es sich über das Symbol links in der Adressleiste (Website-Einstellungen) wieder erlauben. Ohne Erlaubnis meldet die Seite "Der lokale Proxy antwortet nicht".

Der Port ist immer **8787**, damit die Adresse gleich bleibt. Ist er belegt (das Fenster sagt das), lässt sich ein anderer angeben, z. B. `DiscMenu-Proxy.exe 8788` bzw. `./start-proxy.sh 8788`. Dann in der Web-App die Adresse anpassen. Der lokale Proxy ist nur auf diesem Gerät erreichbar, nicht aus dem Netzwerk. Er erlaubt dieselben Adressen wie der Worker (gleiche Versionsnummer, ein Test prüft das) und versteht auch `ALLOWED_ORIGIN` (als Umgebungsvariable). Ist die Web-App neuer als der lokale Proxy, steht im Verbindungstest ein Kreuz. Dann die neue Datei aus dem Release holen.

Für Entwickler: Der Code liegt in `src/Proxy` (Go), gebaut wird er mit `scripts/build.sh`.

## Verwendete Dienste

| Zweck | Anfrage | Proxy nötig |
|---|---|---|
| Spiel suchen | `GET https://www.steamgriddb.com/api/v2/search/autocomplete/{Titel}` | ja |
| Cover | `GET .../grids/game/{id}` mit `types=static`, `nsfw=false` und optional `dimensions` | ja |
| Hintergründe | `GET .../heroes/game/{id}` mit `types=static`, `nsfw=false` | ja |
| Steam-Kennung des Spiels | `GET .../games/id/{id}?platformdata=steam` | ja |
| Steam-Suche | `GET https://store.steampowered.com/api/storesearch/?term={Titel}&l=german&cc=DE` | ja |
| Steam-Beschreibung | `GET https://store.steampowered.com/api/appdetails?appids={id}&l=german` | ja |
| Steam-Bildadressen (nur wenn die alte feste Adresse fehlt, z. B. bei noch nicht erschienenen Spielen) | `GET https://api.steampowered.com/IStoreBrowseService/GetItems/v1/?input_json={"ids":[{"appid":id}],"data_request":{"include_assets":true}}` | ja |
| GOG-Suche | `GET https://catalog.gog.com/v1/catalog?query=like:{Titel}&locale=de-DE&countryCode=DE&currencyCode=EUR&productType=in:game,pack,dlc` | ja |
| GOG-Beschreibung | `GET https://api.gog.com/products/{id}?expand=description&locale=de-DE` | ja |
| Epic-Beschreibung | `GET https://store-content.ak.epicgames.com/api/de/content/products/{Adresse}` | ja |
| Übersetzung | `GET https://api.mymemory.translated.net/get?langpair=en|de&q={Text}` | nein |

Die Anmeldung bei SteamGridDB erfolgt mit `Authorization: Bearer {Schlüssel}`.

## Ideen für später

- Epic-Suche mit echter Suchabfrage statt Adressraten (die Suchschnittstelle ist nicht öffentlich dokumentiert und ändert sich).
- Bessere Übersetzung, z. B. mit DeepL (eigener Schlüssel, läuft über den Proxy).

## Hinweise

- Die Bilder gehören ihren Urhebern auf SteamGridDB. Wer die Discs weitergibt oder veröffentlicht, sollte das beachten.
- Die Suche von SteamGridDB liefert auch Titel mit nicht jugendfreien Namen. Die Bilder sind per `nsfw=false` gefiltert.
