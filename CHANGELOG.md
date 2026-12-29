# Changelog

Alle Änderungen an Silver Dusk, die neuesten oben. / All changes, newest first.

## 0.2.16 Beta (2026-12-29)
- **Die Küste an der Endlosen Mauer nach dem Ende sauber gezeichnet:** Im Tageslicht-Panorama (bg1b, links der Landzunge) blendet das Meer, wo es flache Stellen und Schollen an der Küste übernimmt, auf zwei Texel zu beiden Seiten seines Randes ein wie die übrige Küste, statt in Treppenstufen; kleine Teile im Farbton des Landes auf dem Meer (höchstens 24 Texel, ringsum Meer), die von den 5-Bit-Farbstufen der Palette kommen, werden Meer statt sandfarbener Flecken. Inseln, Felsen und Glitzer bleiben. Weiter beim Bauen aus der ROM, durch den Paletten-Quantisierer; EU und US byte-gleich. Getestet in melonDS, EU und US. / The Endless Wall's coast after the end drawn cleanly: in the daylight panorama (bg1b, left of the headland) the sea fades in over two texels on either side of its edge where it takes over shallows and floes at the coast, like the rest of the coast, instead of in stair steps; small parts of the land's hue on the sea (at most 24 texels, sea all around), made by the palette's 5-bit steps, become sea instead of sand-coloured specks. Islands, rocks and sparkles stay. Still built from the ROM through the palette quantizer; EU and US byte-identical. Tested in melonDS, EU and US.
- **Die Innenbucht der Landzunge an der Endlosen Mauer:** Im Tageslicht-Panorama (bg2a) kam das dunkle Band am unteren Rand unter der Innenbucht in Blöcken aus Land und Meer nebeneinander, und der Rand der Bucht zeigte die Quadrate der vom Land gehaltenen Flecken. Das Band ist jetzt ein glatter Übergang: jeder Texel behält seine Dunkelheit und nimmt den Landanteil über dem Band, entlang der Zeile geglättet; eine Scholle bleibt auch dort Meer. Die vom Land gehaltenen Ränder blenden über zwei Texel. EU und US byte-gleich, getestet in melonDS. / The headland's inner bay at the Endless Wall: in the daylight panorama (bg2a) the dark band at the bottom came out below the inner bay in blocks of land and sea side by side, and the bay's edge showed the squares of the patches the land holds. The band is now one smooth fade: each texel keeps its darkness and takes the land share above the band, smoothed along the row; a floe stays sea there too. The rims the land holds blend over two texels. EU and US byte-identical, tested in melonDS.

## 0.2.15 Beta (2026-12-28)
- **Die Endlose Mauer bei Tageslicht nach dem Ende, das Meer frei von Eis:** Mit „Nach dem Ende offen“ zeigen Turm und Panorama der Endlosen Mauer nach dem Abspann den Taghimmel des Spiels, ein blaues Meer ohne Eis (die Eisschollen gehörten zur Finsternis) und keine Blitze; während der Geschichte bleibt die Mauer, wie sie ist. Zwei Zwillingsgebiete (457, 460) mit Tageslicht-Kopien, nur Daten. Getestet in melonDS und DeSmuME, EU und US. / The Endless Wall in daylight after the end, the sea free of ice: with "Open after the end" the tower and the panorama show the game's daylight sky, a blue sea free of ice (the floes were the eclipse's) and no lightning after the credits; during the story the wall stays as it is. Two twin areas (457, 460) with daylight copies, data only. Tested in melonDS and DeSmuME, EU and US.
- **Mod-Export als Dateipaket:** „Als Dateipaket exportieren (für andere Patcher)“ speichert die geänderten und neuen ROM-Dateien als `.sdexport`; `silverdusk export` / `apply-export` auf der Kommandozeile, auf der sauberen ROM byte-gleich mit dem eigenen Build. docs/EXPORT.md. / Mod export as a file package: "Export as file package (for other patchers)" saves the changed and added ROM files as `.sdexport`; `silverdusk export` / `apply-export` on the command line, byte for byte the builder's own build on the clean ROM. docs/EXPORT.md.
- **Mod-Liste** docs/MODS.md und Issue-Formular „Mod einreichen“. / Mod list docs/MODS.md and the issue form "Submit a mod".
- **NooDS nach dem Ende getestet** (Weltkarte, Konpa-Höhle, Treibeis; EU und US), Kompatibilitätstabelle in docs/EMULATOREN.md. / NooDS tested after the end (world map, Konpa Cave, drift ice; EU and US), compatibility table in docs/EMULATOREN.md.

## 0.2.14 Beta (2026-12-28)
- **Die Finsternis endet nach dem Ende überall:** Mit „Nach dem Ende offen“ sieht und klingt nach dem Abspann jeder Ort wieder wie vor der Finsternis (z. B. Champa), auch die Kampfmusik; Belinsk bleibt wie vom Ende hinterlassen, Nebenaufgaben behalten ihren Stand. Über die Finsternis-Merker des Spiels, rund 40 Code-Eingriffe weniger. Getestet in melonDS, DeSmuME und NooDS, EU und US. / The Grave Eclipse ends everywhere after the end: with "Open after the end" every place looks and sounds as before the eclipse after the credits, battle music included; Belinsk stays as the ending leaves it, side quests keep their state. Done by the game's eclipse flags, about 40 fewer code patches. Tested in melonDS, DeSmuME and NooDS, EU and US.
- **Konpa-Höhle auf Emulatoren** ohne Code-Eingriff. / Konpa Cave on emulators without a code change.
- **Merker-Liste** docs/FLAGS_ECLIPSE_POSTGAME.md. / Flag list docs/FLAGS_ECLIPSE_POSTGAME.md.

## 0.2.13 Beta (2026-12-27)
- **Fassung für Emulatoren und Handys:** Im Projekt-Tab gibt es jetzt „Zielsystem“: Silver Dawn (wie bisher), „Für Emulatoren / Handy“ oder „Beide“. Die Emulator-Fassung hält die Grenzen eines echten DS ein (Texturspeicher, Heap, Figuren, Dreiecke); passt etwas nicht, packt der Builder Texturen kleiner oder nennt den Grund. „Für Emulatoren prüfen“ testet das, ohne zu speichern. Getestet in melonDS, DeSmuME und NooDS, EU und US. / A build for emulators and phones: "Target" in the project tab: Silver Dawn (as before), "For emulators / phone" or "Both". The emulator build keeps a real DS's limits; "Check for emulators" tests it without saving. Tested in melonDS, DeSmuME and NooDS, EU and US.
- **Übungskämpfe im Emulator:** Der Wärter bietet dort ein Menü mit 4 Stärken und 4 Gegnergruppen des Spiels; das freie Zusammenstellen bleibt Silver Dawn vorbehalten. / Practice battles on emulators: the keeper offers 4 strengths × 4 of the game's enemy groups.

## 0.2.12 Beta (2026-12-27)
- **Treibeis nach dem Ende:** Ist „Nach dem Ende offen“ eingeschaltet, sind die Eisschollen auf der Weltkarte nach dem Abspann weg und das Schiff kommt wieder überall durch: zum Hafen von Rago, an die Küste am Grenzwall, an Kolimas Nordküste und in die Bucht von Belinsk. Vor dem Ende bleibt alles wie im Original. / Drift ice after the end: with "Open after the end" on, the ice floes on the world map are gone after the credits and the ship gets through again (Port Rago, the Barrier Wall coast, Kolima's north coast, the bay of Belinsk). Nothing changes before the end.

## 0.2.11 Beta (2026-12-22)
- **Lebendigere Oberfläche:** Baukasten und Editoren haben jetzt sanfte Animationen: Schalter, die nachgeben, Reiter, deren Markierung gleitet, Menüs, die dort aufgehen, wo man klickt, Suchfelder, die sich öffnen, Ladeanzeigen und Fortschrittsknöpfe. Wer weniger Bewegung will, stellt „Animationen reduzieren“ ein; die Einstellung des Computers wird beachtet. / A livelier interface: gentle animations in the builder and editors (toggles, gliding tab marks, menus that open from where you click, search fields, loading and progress buttons). "Reduce animations" turns them down; the computer's setting is respected.
- **Löschen geht wieder sofort:** Kleine Dinge sind mit einem Klick weg, „Rückgängig“ holt sie zurück. / Deleting is quick again: one click, and undo brings it back.

## 0.2.10 Beta (2026-12-21)
- **Trainingsgelände auch in der US-Fassung:** Die eigenen Übungskämpfe beim Wärter in Tüftlers Laden werden jetzt auch in die amerikanische ROM (BO5E) gebaut, nicht nur in die europäische. / The keeper's own practice battles are now built into the American ROM (BO5E) too.

## 0.2.9 Beta (2026-12-20)
- **Gebaute Städte nachträglich bearbeiten:** Eine mit Silver Dusk gebaute ROM wird neu gebaut, wenn sich der Baukasten geändert hat; eine Stadt aus einer älteren Version lässt sich weiter bearbeiten.
- **Platzhalter-Texturen für Silver Dawn** (abschaltbar): sparen Texturspeicher in großen Städten.
- **Kollision überall:** Häuser blockieren bis unter die Traufe, Bäume unter der Krone, alle Teile entlang ihres Umrisses; an Hausfronten kann man entlanglaufen.
- **Mauern im Mauerwerk der Originalorte** (Belinsk, Kaocho, Ayuthay, Passaj, Tonfan, Yamata, Port Rago, Te'rya, Champa, Harapa).
- **Deko einzeln:** Laternen, Zäune und mehr aus den Orten des Spiels; der Katalog ist nach Ort sortiert, mit den richtigen Ortsnamen.
- **Brunnen mit fließendem Wasser**, runde gemalte Wege ohne Nähte, Häuser ohne lose Teile, Marktstand und Zelt drehbar und ohne Wand dahinter.
- **Weltkarte:** Wer eine Stadt verlässt, kommt auf der Seite heraus, auf der er sie verlassen hat; neue Orte betritt man an ihrem Rand.
- **Figuren:** Wer keine Laufanimation hat, leiht sich eine; laufende Figuren stehen auch als Doppelgänger.
- **Trainingsgelände (Tüftlers Laden):** Nach den Grundprüfungen bietet der Mann am Tor auch eigene Kämpfe an (mit Silver Dawn: Gegner, Stärke und Gruppe frei wählbar).
- **Übersichtlicher Baukasten:** Stadt, Weltkarte, Missionen, Projekt und alle Editoren an einem Ort, mit schlankerem Kopf und gruppierten Editoren.
- **Übersetzungsseite:** jeder Text der Mod in jeder Spielsprache, geprüft gegen die offiziellen Namen; Übersetzungen werden nur verlangt, wenn die Mod für andere ist („Sprachen der Mod“).
- **Platzwart und Stadtleute:** Texte des Platzwarts in allen Spielsprachen; Stadtleute bleiben stehen, wenn man sie anspricht.
- **Drehen:** Der Drehregler folgt R und dem Mausrad, auch für Stände, Zelte und den Ziehbrunnen.

## 0.2.8 Beta (2026-12-11)
- **„Nach dem Ende wieder alles erreichbar" ist zurück – und funktioniert.** Die Bau-Option ist wieder im Baukasten anklickbar (pro Projekt). Mit einem Spielstand nach dem Abspann von Dark Dawn: Die Grabfinsternis ist vorbei – kein violetter Schleier mehr auf der Weltkarte, wieder normale Gegner und Musik statt der Schatten-Monster (auch in Gebieten wie dem Kanal von Port Rago), und die betroffenen Orte (Harapa, Kaocho, Ayuthay, Passaj-Bergweg) sind befreit. Der eingestürzte Gang in der Konpa-Höhle ist wieder frei (von Harapa zu den Konpa-Ruinen auf der Goma-Seite, so erreichst du wieder Tüftlers Laden und das Goma-Gebirge). Belinsk kannst du nach dem Endkampf wieder verlassen und das wiederhergestellte (goldene) Belinsk frei begehen; über das Südtor geht es zurück auf die Weltkarte, und das Schloss ist über die Haupthalle betretbar. Die Abschieds-Cutscene beim Verlassen entfällt. Vor dem Ende bleibt alles wie im Original.
  - Technisch: Der Belinsk-Weltkarten-Eingang führt nach dem Ende ins Epilog-Belinsk (Gebiet 424), Ankunft am Südtor; die Finsternis wird für Kämpfe und Musik auch in der Engine (ovl0, an Ort und Stelle gewrappt) als beendet gelesen; Endsequenz-/Cutscene-Skripte sind nach dem Ende abgeschaltet; der Schloss-Eingang führt wie im normalen Belinsk in die Erdgeschoss-Haupthalle.
- So gewollt: Die **Oper** in Belinsk bleibt nach dem Ende verschlossen (der Epilog riegelt sie ab).
- Bekanntes Problem (unverändert, in Arbeit): Gebaute Orte zeigen auf dem oberen Bildschirm noch die Weltkarte statt einer eigenen Minimap und tragen einen falschen, geteilten Namen („Ghoma Highlands").

## 0.2.7 Beta (2026-12-10)
- **„Nach dem Ende wieder alles erreichbar" vorerst entfernt.** Die Bau-Option (und alles, was daran hängt) ist raus, bis sie zuverlässig funktioniert. In Tests war die wiederhergestellte Welt nach dem Endkampf nicht verlässlich erreichbar: Belinsk nach dem Kampf zu verlassen löst weiter die Abschieds-Cutscene aus, die das Spiel beendet, statt in die schleierfreie Welt zu führen. Der nötige „Nach dem Ende"-Zustand (Story-Merker 0x711) wird im Nach-dem-Kampf-Belinsk noch nicht gesetzt, und der Versuch, ihn beim Betreten per Code zu setzen, war nicht stabil. Deshalb nehmen wir das Feature vorerst heraus. Ältere Projekte, die die Option gesetzt hatten, bauen weiter – nur eben ohne die Nach-dem-Ende-Änderungen. Kommt zurück, sobald es dafür eine saubere Lösung gibt.
- **Bekanntes Problem (unverändert, in Arbeit): Oberkarte und Name gebauter Orte.** Gebaute Städte zeigen auf dem oberen Bildschirm noch die Weltkarte statt einer eigenen Orts-Minimap und tragen einen falschen, von allen geteilten Namen (aktuell „Ghoma Highlands"). Grund ist, dass gebaute Gebiete bisher keinen eigenen Datensatz-Index für Minimap und Banner-Name bekommen. Das Bauen, Betreten und Spielen der Orte funktioniert davon unberührt normal.

## 0.2.6 Beta (2026-12-09)
- **Mitlaufende Gruppe vorerst entfernt.** Die Bau-Optionen „Gruppe läuft hinter Matthew" und „Hauptfigur wechseln" sind raus, bis sie zuverlässig funktionieren. In Tests standen die Begleiter nicht richtig: Blickrichtung und Steh-/Lauf-Animation ließen sich an ihren Modellen nicht verlässlich setzen (sie schauten immer in dieselbe Richtung und blieben in der Lauf-Animation stecken). Ältere Projekte, die diese Optionen gesetzt hatten, bauen weiter – nur eben ohne die mitlaufende Gruppe. Kommt zurück, sobald wir dafür eine saubere Lösung haben.
- **Bekanntes Problem (in Arbeit): Oberkarte und Name gebauter Orte.** Gebaute Städte zeigen auf dem oberen Bildschirm noch die Weltkarte statt einer eigenen Orts-Minimap und tragen einen falschen, von allen geteilten Namen (aktuell „Ghoma Highlands"). Grund ist, dass gebaute Gebiete bisher keinen eigenen Datensatz-Index für Minimap und Banner-Name bekommen; woher dieser Index je Gebiet gesetzt wird, ist noch nicht gefunden. Das Bauen, Betreten und Spielen der Orte funktioniert davon unberührt normal.

## 0.2.5 Beta (2026-12-09)
- Löschen fragt überall einmal nach: Übergänge, Anlegestellen, Brücken, Kacheln und Orte auf der Weltkarte verlangen jetzt wie Städte und Missionen einen zweiten Klick, bevor sie löschen.
- Englisch-Modus: vier Texte wurden noch auf Deutsch gezeigt (Register-Tab, zwei Buttons, eine Truhen-Warnung); ergänzt. „Rätsel" heißt im Katalog und in Missionen jetzt einheitlich „Puzzle". „Ort/Orte/Gebiet" werden je nach Stelle groß oder klein geschrieben (Überschrift „Places", Zähltext „3 places").
- Desktop-App: Ein interner Fehler beim Bauen zeigt jetzt eine Meldung, statt die Verbindung abzubrechen (wie in der Browser-Version schon).

## 0.2.4 Beta (2026-12-09)
- **Fehler behoben: Einfrieren auf der größeren Weltkarte.** Das Spiel gab geladene Kacheln nur wieder frei, wenn ihre Nummer unter 192 lag (altes Raster). Im größeren Raster blieb so jede besuchte Kachel im Speicher, bis er voll war. Danach schrieb das Spiel Daten auf Adresse 0 und überschrieb eigenen Code. Jetzt bleiben wie im Original nur die Kacheln um die Gruppe geladen (EU und US).
- Das größere Raster ist nur noch so groß, wie die gemalten Kacheln es brauchen (z. B. eine Spalte im Westen statt 16). Malen kann man weiter im ganzen Bereich.
- Bei großen Rastern (über 240 Kacheln) sind die Kampfgebiete in Felder von 8 statt 4 Einheiten eingeteilt, damit sie nicht mehr Speicher brauchen als im Original.

## 0.2.3 Beta (2026-12-09)
- Weltkarte: Wählt man bei einem Ort „in eine Baukasten-Stadt“ und es gibt noch keine Stadt, legt der Baukasten sie gleich an (mit dem Namen des Ortes) und verbindet sie. In der Stadt-Auswahl gibt es außerdem „+ Neue Stadt anlegen“.

## 0.2.2 Beta (2026-12-09)
- **Neue Projekte starten leer:** keine vorgebaute Stadt Kalay, kein Anleger. Beim Bauen bleiben Kalay, sein Hafen und die Brücke dorthin dann von der Weltkarte weg. Bestehende Projekte mit Kalay bleiben, wie sie sind.
- Wählt man bei einem Ort der Weltkarte „in eine Baukasten-Stadt“, ist jetzt die erste Stadt ohne Ort vorgewählt (bisher immer die erste Stadt, z. B. Kalay – die neue Stadt blieb dann ohne Verbindung).
- Neue Orte auf der Weltkarte führen erst nirgendwohin (statt automatisch in die gerade offene Stadt); rechts steht ein Hinweis, die Stadt zu wählen.
- Dialog „Neue Stadt“: Feld „Gebietsart“ (auf Englisch stand fälschlich „Child“), Vorname auf Englisch „New town“.
- Fehler behoben: Neue Orte auf neu gemalten Kacheln waren in der Weltkarte des Baukastens unsichtbar (die Kacheln wurden darübergemalt).
- Eine Anlegestelle knapp neben dem Strand bricht den Bau nicht mehr ab: Sie wird auf den nächsten Strand am Meer gerückt.
- Orte aus Dark Dawn: Gebäude mit Tür sind jetzt auch fest (die Tür führt dort nirgendwohin; der Baukasten sagt das beim Gebäude).

## 0.2.1 Beta (2026-12-09)
- Fehler behoben: Wer früh im Spiel an einem Hafen oder einer Anlegestelle ablegte, sah auf der Weltkarte kein Schiff, nur Wasser. Das Spiel zeigt das Schiff erst, wenn es der Gruppe gehört; jetzt auch, solange die Gruppe darauf fährt (EU und US getestet).
- **Anlegestellen:** Geht die Gruppe an Land, bleibt das Schiff sichtbar dort liegen; zurück ins Wasser laufen bringt sie wieder an Bord (ganze Runde EU und US getestet). Das zusätzliche Schiffsmodell aus 0.2.0 ist dafür nicht mehr nötig und wurde zurückgenommen.
- Fehler behoben: Neben der Mitte einer Haustür (eigene Häuser) konnte Matthew ins Haus hineinlaufen, statt durch die Tür zu gehen (EU und US getestet). Eigene Häuser sind jetzt auch in der US-Fassung getestet.
- **Palme** im Katalog wieder mit Stamm (es fehlte eine Textur).
- **Neue Bäume** im Katalog: Tanne, Tanne mit Schnee, Laubbaum, kahler Baum, kahler Baum mit Schnee (aus Orten von Dark Dawn; EU und US im Spiel geprüft).
- Fehler behoben: Durch Palmen und Bäume konnte man in gebauten Orten hindurchlaufen; jetzt stoppt Matthew am Stamm (etwa am Rand der Krone).
- **Truhen in Orten aus Dark Dawn** stehen nach dem Öffnen jetzt auch offen da (EU und US geprüft).
- Gegenstände aus dem Katalog lassen sich auch in Häuser aus Dark Dawn setzen (geprüft: Bett in einem Haus in Harapa). Passt dort keine Truhe oder Figur mehr hinein, sagt der Bau das jetzt deutlich. Dort gesetzte Gegenstände haben jetzt Kollision: Der Boden darunter wird ausgeschnitten und sein Rand zur Wand (EU und US geprüft: Bett in Harapa, Tanne in Ayuthays Wald).
- Missionen bekommen Merker jetzt bis 0x1d7e (0x1d7f merkt sich, dass die Gruppe schon gesegelt ist).

## 0.2.0 Beta (2026-12-08)
- **Für alle offen:** kein Zugangscode mehr für App, Downloads und die Seite auf GitHub. Silver Dusk ist eine Beta; was noch nicht überall getestet ist, steht im Baukasten unter ❓ Hilfe → Beta und in Arbeit.
- **Anlegestellen:** Das Schiff soll auf der Weltkarte sichtbar liegen bleiben, während die Gruppe an Land ist (Beta; Anzeige geprüft, das Anlegen selbst wird gerade untersucht).
- **Truhen** in gebauten Gebieten stehen nach dem Öffnen offen da, auch wenn man wiederkommt (EU und US getestet). In Orten aus Dark Dawn bleiben sie noch geschlossen.
- Stadtplätze 7 bis 12 jetzt auch in der US-Fassung geprüft (alle zwölf Plätze EU und US).
- Fehler behoben: Beim Bauen vieler Städte (mit „Gruppe läuft mit“) brach das Zusammensetzen der ROM ab.
- **Eigene Häuser** (🏡 unter „Bauen“): Breite, Tiefe, 1 bis 3 Stockwerke, Wand (grauer Stein, rote Ziegel, Backstein mit Bögen, Holz, grüner Stein) und Dach (rotes Stroh, Stroh, blaue Schindeln, Blech) selbst wählen, mit Tür, Fenstern und Balken; die Tür kann in einen eigenen Raum führen. (Beta, getestet EU und US)
- **Eigene Innenräume:** neue Gebietsart „Raum (innen)“ mit Holzboden und Innenwänden, Möbel im Katalog (Bett, Tische, Schrank, Regal, Kochstelle, Kisten, Wandschirm); bei Häusern „Tür führt in“ einen eigenen Raum, als Ausgang „zurück durch die Haustür“. (Beta)
- **Gebäude aus anderen Städten:** innen keine alten Bewohner mehr, es spielt die Musik der neuen Stadt.
- **Psynergy-Rätsel:** Move (Fels schieben), Growth (Ranke wachsen lassen und hochklettern), Crush (Säule zertrümmern). Lift gibt es in Dark Dawn nicht; der Felsbrocken ist ein Hindernis.
- Kamera in gebauten Gebieten folgt Matthew bis zum Südrand; Schalter dort ansprechbar und ohne sichtbaren Schatten.
- Repository: MIT-Lizenz, Downloads als GitHub-Release (automatisch gebaut), unterstützte ROMs mit SHA-1, dieser Changelog.

## 0.1.0 Vorschau / Preview (2026-12-08)
- Baukasten und App mit persönlichem Zugangscode; Sprachwahl Deutsch/Englisch im Startfenster.
- Beta- und In-Arbeit-Kennzeichnung im Baukasten, Hilfe auf Deutsch und Englisch.
- Größere Weltkarte (16 Spalten im Westen, 12 Reihen im Süden): Kacheln malen, Inseln, Übergänge, Anlegestellen, Kämpfe je Kachel.
- Gebietsarten Höhle und Ruine, Zufallskämpfe in gebauten Gebieten.
- Truhen, Schalter und Sperren.
- Eigene Städte, Missionen, neue Orte auf der Weltkarte, Orte aus Dark Dawn bebauen, Editoren aus DawnLab.
