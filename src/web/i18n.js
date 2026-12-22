// DawnLab interface translation.
//
// The interface is written in English. When the builder runs in another
// language (the app keeps it, see /api/settings), every visible text,
// tooltip, placeholder, message and question is translated as it appears on
// screen (also text added later). Game data
// (enemy names, game text) is never touched: it comes from the ROM.
//
// To add a language: add a dictionary to I18N and patterns to I18P, and the
// language to the builder's menu.

const I18N = {de: {
"Hold to confirm": "Zum Bestätigen gedrückt halten",
"(hold to confirm)": "(gedrückt halten)",
"Are you sure?": "Wirklich?",
"Delete the selected object?": "Das gewählte Objekt löschen?",
"Reload everything from the ROM?": "Alles neu aus der ROM laden?",
"Back to the Silver Dusk builder": "Zurück zum Silver-Dusk-Baukasten",
"← ✦ Silver Dusk": "← ✦ Silver Dusk",
"Opening the file dialog … (if you don't see it, look in the taskbar)": "Dateiauswahl wird geöffnet … (falls du sie nicht siehst, schau in der Taskleiste nach)",
"cancelled": "abgebrochen",
"Everything the Silver Dusk extension adds to DawnLab": "Alles, was die Silver-Dusk-Erweiterung zu DawnLab hinzufügt",
"Extension for DawnLab": "Erweiterung für DawnLab",
"Silver Dusk adds a town builder, map building and more to DawnLab. Everything marked": "Silver Dusk ergänzt DawnLab um einen Stadtbaukasten, Kartenbau und mehr. Alles, was in den anderen Reitern mit",
"in the other tabs also comes from it. DawnLab itself is by NeomaMonroy.": "markiert ist, stammt ebenfalls daher. DawnLab selbst ist von NeomaMonroy.",
"Town builder": "Stadtbaukasten",
"Build your own towns, world map places, bridges and missions, and give the result to others as a patch.": "Baue eigene Städte, Weltkarten-Orte, Brücken und Missionen und gib das Ergebnis als Patch weiter.",
"Towns: ground, heights, paths, buildings, people": "Städte: Boden, Höhen, Wege, Gebäude, Figuren",
"World map: new places, links into your towns, bridges": "Weltkarte: neue Orte, Verbindungen in deine Städte, Brücken",
"Missions with talks, battles, riddles and rewards": "Missionen mit Gesprächen, Kämpfen, Rätseln und Belohnungen",
"Dark Dawn's own places: new people, buildings, movement": "Orte aus Dark Dawn: neue Figuren, Gebäude, Bewegung",
"Own characters with the character designer": "Eigene Figuren mit dem Figuren-Designer",
"Patch (.xdelta) for players, EU and US": "Patch (.xdelta) für Spieler, EU und US",
"Open the town builder": "Stadtbaukasten öffnen",
"Building on maps": "Auf Karten bauen",
"In the Map Editor, the cards marked ✦ Silver Dusk add new floors, walls, ramps and stairs to any field map, and paste objects and textures from other maps.": "Im Map-Editor fügen die mit ✦ Silver Dusk markierten Bereiche jeder Feldkarte neue Böden, Wände, Rampen und Treppen hinzu und übernehmen Objekte und Texturen aus anderen Karten.",
"Go to the Map Editor": "Zum Map-Editor",
"More from Silver Dusk": "Außerdem von Silver Dusk",
"Golden Sun: Dark Dawn Europe (all five languages) besides the US version": "Golden Sun: Dark Dawn Europa (alle fünf Sprachen) neben der US-Fassung",
"Interface in English and German": "Oberfläche auf Englisch und Deutsch",
"Collision files of maps": "Kollisionsdateien der Karten",
"Windows version (DawnLab.exe)": "Windows-Fassung (DawnLab.exe)",
"From the Silver Dusk extension": "Aus der Silver-Dusk-Erweiterung",
// --- header, tabs, start
"DawnLab · Golden Sun Dark Dawn Editor": "DawnLab · Golden Sun Dark Dawn Editor",
"No ROM loaded": "Keine ROM geladen",
"Language for enemy, item and Psynergy names. German and English also switch the interface.": "Sprache der Namen aus dem Spiel (Gegner, Gegenstände, Psynergie). Deutsch und Englisch schalten auch die Oberfläche um.",
"Open ROM": "ROM öffnen",
"Save ROM": "ROM speichern",
"Enemies": "Gegner",
"Map View": "Gebiete",
"Formations": "Formationen",
"Map Editor": "Map-Editor",
"Models": "Modelle",
"Music": "Musik",
"Text": "Text",
"Items & Moves": "Items & Psynergie",
"Characters": "Figuren",
"Camera": "Kamera",
"Difficulty": "Schwierigkeit",
"Save": "Speichern",
"Export patch": "Patch exportieren",
"choose where to save the patch": "Wähle, wo der Patch gespeichert werden soll",
"the patch did not check out, nothing was written": "Der Patch hat die Prüfung nicht bestanden, es wurde nichts geschrieben",
"Settings": "Einstellungen",
"● unsaved changes": "● ungespeicherte Änderungen",
"Golden Sun: Dark Dawn editor": "Golden Sun: Dark Dawn Editor",
"Open your Golden Sun Dark Dawn ROM (USA or Europe). Your original file is never changed, the edited game is saved as a new ROM.": "Öffne deine Golden-Sun-Dark-Dawn-ROM (USA oder Europa). Deine Originaldatei wird nie verändert, das bearbeitete Spiel wird als neue ROM gespeichert.",
"Browse": "Durchsuchen",
"Open": "Öffnen",
"ROM loaded": "ROM geladen",
"Reloaded from ROM": "Neu aus der ROM geladen",
"Drop all unsaved edits?": "Alle ungespeicherten Änderungen verwerfen?",
"Region and detection details": "Region und Erkennungsdetails",
"Language for enemy, item and Psynergy names": "Sprache der Gegner-, Item- und Psynergie-Namen",
"Reload everything from the ROM (drops unsaved edits)": "Alles neu aus der ROM laden (verwirft ungespeicherte Änderungen)",
"Pick a text file or search. Codes like {F013} are game control codes (names, numbers, colors, pauses). Keep them as they are.": "Wähle eine Textdatei oder suche. Codes wie {F013} sind Steuercodes des Spiels (Namen, Zahlen, Farben, Pausen). Lass sie, wie sie sind.",
"Caps how far and how steep the field camera can go. The world map camera is pulled in close like the town intro, while cutscenes that are already closer keep their own camera moves. 18 units and 21 degrees match the town intro look.": "Begrenzt, wie weit und wie steil die Feldkamera gehen kann. Die Weltkarten-Kamera rückt so nah heran wie beim Stadtintro, Zwischensequenzen, die schon näher sind, behalten ihre eigenen Kamerafahrten. 18 Einheiten und 21 Grad entsprechen dem Stadtintro.",
"Edit stats, then Apply changes and Save ROM. To make a new weapon, take an item slot you don't need (there are duplicates and unused slots), rename it and give it new stats. Element: 0 Venus, 1 Mercury, 2 Mars, 3 Jupiter, 4 none.": "Werte bearbeiten, dann „Änderungen übernehmen“ und „ROM speichern“. Für eine neue Waffe nimm einen Item-Platz, den du nicht brauchst (es gibt doppelte und unbenutzte Plätze), benenne ihn um und gib ihm neue Werte. Element: 0 Venus, 1 Merkur, 2 Mars, 3 Jupiter, 4 keins.",
"Fast-forward: while you hold Start, every text box is confirmed instantly so talking scenes race by until you can move. Start itself is then used only for this. The narration option makes the opening story text run about twice as fast while Start is held, it does not cut it completely.": "Vorspulen: Solange du Start hältst, wird jedes Textfenster sofort bestätigt, Gesprächsszenen laufen also durch, bis du dich wieder bewegen kannst. Start dient dann nur noch dazu. Die Erzähl-Option lässt den Einleitungstext etwa doppelt so schnell laufen, solange Start gehalten wird, sie überspringt ihn aber nicht ganz.",
"MIDI exports play in any MIDI player. Imported MIDI files play with the instruments of the bank you choose (program numbers pick instruments from that bank, not General MIDI sounds). Use a MIDI text marker named loopStart to set the loop point.": "Exportierte MIDIs laufen in jedem MIDI-Player. Importierte MIDI-Dateien spielen mit den Instrumenten der gewählten Bank (Programmnummern wählen Instrumente dieser Bank, keine General-MIDI-Klänge). Setze den Schleifenpunkt mit einem MIDI-Textmarker namens loopStart.",
"Pick the character to replace (Matthew is f_mut00 in the field and mut in battle), then pick who takes their place. Field model swaps work best between characters that walk around, NPCs may miss some animations.": "Wähle die Figur, die ersetzt werden soll (Matthew ist f_mut00 auf dem Feld und mut im Kampf), dann die Figur, die ihren Platz einnimmt. Feldmodelle tauschen klappt am besten zwischen Figuren, die herumlaufen, NPCs fehlen eventuell manche Animationen.",
// --- settings
"Interface language": "Sprache der Oberfläche",
"Language of buttons, labels and messages in DawnLab. Names and game text come from the ROM; their language is chosen at the top right.": "Sprache der Knöpfe, Beschriftungen und Meldungen in DawnLab. Namen und Spieltexte kommen aus der ROM, deren Sprache wählst du oben rechts.",
"Language changed": "Sprache geändert",
// --- save
"Save edited ROM": "Bearbeitete ROM speichern",
"Writes a new .nds with your changes. The original ROM is never overwritten.": "Schreibt eine neue .nds-Datei mit deinen Änderungen. Die Original-ROM wird nie überschrieben.",
"Notes": "Hinweise",
"Enemy pictures are rendered from the game's own 3D battle models. If a picture shows the wrong monster, pick the right model in the enemy page, the choice is remembered.": "Die Gegnerbilder werden aus den 3D-Kampfmodellen des Spiels gerendert. Zeigt ein Bild das falsche Monster, wähle auf der Gegnerseite das richtige Modell, die Wahl wird gemerkt.",
"Drop chance is 1 in 2 to the power of (rate - 1): rate 1 = always, 4 = 1/8, 8 = 1/128.": "Die Drop-Chance ist 1 zu 2 hoch (Rate − 1): Rate 1 = immer, 4 = 1/8, 8 = 1/128.",
"choose where to save the new ROM": "Wähle, wo die neue ROM gespeichert werden soll",
"that is your original ROM, pick a different file name so the original stays safe": "Das ist deine Original-ROM. Wähle einen anderen Dateinamen, damit das Original sicher bleibt",
// --- enemies
"Search enemies": "Gegner suchen",
"Search by name or #id": "Nach Name oder #Nummer suchen",
"Filter by enemy name or #id": "Nach Gegnername oder #Nummer filtern",
"All enemies": "Alle Gegner",
"In encounters": "In Zufallskämpfen",
"Bosses/other": "Bosse/Sonstige",
"Bosses / event / djinn": "Bosse / Ereignisse / Dschinn",
"bosses, event battles, djinn and unused monsters. Put them in a formation, then put that formation in an area table to make them show up.": "Bosse, Ereigniskämpfe, Dschinn und unbenutzte Monster. Setze sie in eine Formation und diese Formation in eine Gebietstabelle, damit sie auftauchen.",
"Not in any random encounter": "In keinem Zufallskampf",
"not in any random encounter (boss, event or unused)": "in keinem Zufallskampf (Boss, Ereignis oder unbenutzt)",
"Encounter enemies": "Zufallskampf-Gegner",
"Stats": "Werte",
"Level": "Stufe",
"Level flag": "Stufen-Flag",
"Actions per turn": "Aktionen pro Runde",
"Elements": "Elemente",
"Main element": "Hauptelement",
"Power": "Stärke",
"Resist": "Resistenz",
"Attacks (8 slots, each slot is a 1 in 8 chance per action)": "Angriffe (8 Plätze, jeder Platz hat pro Aktion eine Chance von 1 zu 8)",
"Rewards": "Belohnungen",
"Item drop": "Item-Drop",
"Drop chance": "Drop-Chance",
"Model (picture)": "Modell (Bild)",
"Use another game model here": "Hier ein anderes Spielmodell verwenden",
"Advanced": "Erweitert",
"These bytes are not fully understood yet. Leave them alone unless you are experimenting.": "Diese Bytes sind noch nicht ganz verstanden. Lass sie in Ruhe, außer du experimentierst.",
"Apply to enemies": "Auf Gegner anwenden",
"Apply changes": "Änderungen übernehmen",
"(empty)": "(leer)",
"(none)": "(keins)",
"(empty slot)": "(leerer Platz)",
"empty": "leer",
"empty slot": "leerer Platz",
"none": "keins",
"Pick monster": "Monster wählen",
"Copy which model into ": "Welches Modell kopieren nach ",
"Used by:": "Verwendet von:",
// --- areas / formations
"Each card is one encounter area of the game, with the maps that use it. The monster row shows everyone that can appear there. Click a formation to swap it, change weights to change how often it shows up, or change a table's area number to move it to another area.": "Jede Karte ist ein Begegnungsgebiet des Spiels mit den Maps, die es nutzen. Die Monsterzeile zeigt alle, die dort auftauchen können. Klicke eine Formation an, um sie zu tauschen, ändere die Gewichte, damit sie öfter oder seltener erscheint, oder ändere die Gebietsnummer einer Tabelle, um sie in ein anderes Gebiet zu verschieben.",
"Area": "Gebiet",
"Area code this table belongs to": "Gebietsnummer, zu der diese Tabelle gehört",
"Encounter rate": "Kampfrate",
"Table": "Tabelle",
"table": "Tabelle",
"weight": "Gewicht",
"Pick formation": "Formation wählen",
"no map list for this area code": "keine Map-Liste für diese Gebietsnummer",
"no monsters": "keine Monster",
"+ add formation": "+ Formation hinzufügen",
"All formations": "Alle Formationen",
"Used in encounter tables": "In Begegnungstabellen benutzt",
"Not used by any table": "Von keiner Tabelle benutzt",
"min": "min",
"max": "max",
"kind": "Art",
// --- map editor
"Search maps": "Maps suchen",
"Pick a map on the left.": "Wähle links eine Map.",
"Apply map changes": "Map-Änderungen übernehmen",
"Revert": "Zurücksetzen",
"Export OBJ": "Als OBJ exportieren",
"Textures": "Texturen",
"Drag objects to move them. Mouse wheel zooms, drag empty space to pan. Delete removes the selected object, Ctrl+D duplicates it.": "Objekte zum Verschieben ziehen. Mausrad zoomt, auf leerer Fläche ziehen verschiebt die Ansicht. Entf löscht das gewählte Objekt, Strg+D verdoppelt es.",
"Rotation (degrees)": "Drehung (Grad)",
"Scale X / Y / Z": "Größe X / Y / Z",
"Type": "Typ",
"type": "Typ",
"Duplicate": "Verdoppeln",
"Delete": "Löschen",
"Add object": "Objekt hinzufügen",
"Object type on this map": "Objekttyp dieser Map",
"Place on map": "Auf der Map platzieren",
"Click the map to drop it there. Hold Shift to place several.": "Klicke auf die Map, um es dort abzusetzen. Mit gedrückter Umschalttaste setzt du mehrere.",
"Click on the map to place it": "Klicke auf die Map, um es zu platzieren",
"Bring in an object type from another map": "Objekttyp aus einer anderen Map holen",
"type to search": "zum Suchen tippen",
"Add type to this map": "Typ zu dieser Map hinzufügen",
"Types from other maps may need that map's graphics, test them in game.": "Typen aus anderen Maps brauchen eventuell deren Grafiken. Teste sie im Spiel.",
"Pick a type from the list": "Wähle einen Typ aus der Liste",
"Already on this map": "Schon auf dieser Map",
"Type added, now place it on the map": "Typ hinzugefügt, jetzt auf der Map platzieren",
"Build": "Bauen",
"Show walkable ground (blue) and walls (red)": "Begehbaren Boden (blau) und Wände (rot) zeigen",
"Extend from wall": "An Wand anbauen",
"New floor": "Neuer Boden",
"Undo": "Rückgängig",
"Click a red wall. The ground behind it is continued outward with the same texture; the wall moves to the new edge.": "Klicke eine rote Wand an. Der Boden dahinter wird mit derselben Textur nach außen verlängert, die Wand wandert an den neuen Rand.",
"Length": "Länge",
"Height": "Höhe",
"1. Click a floor on the map to take its texture, or open the palette with the textures of all maps.": "1. Klicke einen Boden auf der Map an, um seine Textur zu übernehmen, oder öffne die Palette mit den Texturen aller Maps.",
"2. Drag a rectangle. It gets walls on all sides.": "2. Zieh ein Rechteck auf. Es bekommt ringsum Wände.",
"Take from this map": "Aus dieser Map nehmen",
"Texture palette…": "Texturpalette …",
"Texture palette": "Texturpalette",
"Texture": "Textur",
"Changes go into the ROM when you save it. Test the result in an emulator.": "Änderungen kommen beim Speichern in die ROM. Teste das Ergebnis in einem Emulator.",
"This map has no collision file.": "Diese Map hat keine Kollisionsdatei.",
"Click a red wall first": "Klicke zuerst eine rote Wand an",
"Pick a texture first": "Wähle zuerst eine Textur",
"Drag a rectangle on the map first": "Zieh zuerst ein Rechteck auf der Map auf",
"Set a height first": "Gib zuerst eine Höhe ein",
"Search by texture or map name (e.g. road, wall, ccho)": "Nach Textur- oder Map-Namen suchen (z. B. road, wall, ccho)",
"Collecting the floor textures of all maps…": "Sammle die Bodentexturen aller Maps …",
"Showing 400, search to narrow down.": "400 werden gezeigt, such genauer, um einzugrenzen.",
"Close": "Schließen",
"Edit textures": "Texturen bearbeiten",
"Download a texture, edit it in any paint program at the same size, then upload it back. Colors are reduced to fit the original format.": "Lade eine Textur herunter, bearbeite sie in einem Malprogramm in derselben Größe und lade sie wieder hoch. Die Farben werden an das Originalformat angepasst.",
"Upload": "Hochladen",
"Texture replaced": "Textur ersetzt",
"OBJ + textures": "OBJ + Texturen",
"PNG": "PNG",
"Wall": "Mauer",
"Ramp / stairs": "Rampe / Treppe",
"Wall texture…": "Wandtextur …",
"Floors": "Böden",
"Walls": "Wände",
"Click points on the map, the wall runs through them. It blocks from both sides.": "Klicke Punkte auf der Map an, die Mauer verläuft durch sie. Sie blockiert von beiden Seiten.",
"Foot height": "Fußhöhe",
"Wall height": "Mauerhöhe",
"Points": "Punkte",
"Remove last point": "Letzten Punkt entfernen",
"Drag a rectangle. The ramp rises in the direction you drag (arrow), along the longer side. Its two long sides get walls, both ends stay open.": "Zieh ein Rechteck auf. Die Rampe steigt in die Richtung an, in die du ziehst (Pfeil), entlang der längeren Seite. Die beiden Längsseiten bekommen Wände, beide Enden bleiben offen.",
"Start height": "Starthöhe",
"End height": "Endhöhe",
"Steps (stairs) instead of a smooth ramp": "Stufen (Treppe) statt glatter Rampe",
"Triangles": "Dreiecke",
"Texture memory": "Texturspeicher",
"The right-hand number is the largest original map of the game. Below it is known to be safe.": "Die rechte Zahl ist die größte Original-Map des Spiels. Darunter ist es nachweislich sicher.",
"Pick a wall texture first": "Wähle zuerst eine Wandtextur",
"Click at least two points on the map": "Klicke mindestens zwei Punkte auf der Map an",
"click at least two points": "klicke mindestens zwei Punkte an",
"the wall height must be between 0 and 32": "die Mauerhöhe muss zwischen 0 und 32 liegen",
"pick a wall texture from the palette first": "wähle zuerst eine Wandtextur aus der Palette",
"pick a texture from the palette first": "wähle zuerst eine Textur aus der Palette",
"the wall is too short": "die Mauer ist zu kurz",
"Copy piece": "Bauteil kopieren",
"Paste piece": "Bauteil einsetzen",
"Drag a rectangle around a part of this map: rocks, a bridge, stairs, a building front. Everything inside is copied with its textures, lighting and collision.": "Zieh ein Rechteck um einen Teil dieser Map, etwa Felsen, eine Brücke, eine Treppe oder eine Hausfront. Alles darin wird mit Texturen, Beleuchtung und Kollision kopiert.",
"Selection": "Auswahl",
"Copy": "Kopieren",
"Nothing copied yet. Use Copy piece in any map first.": "Noch nichts kopiert. Nutze zuerst „Bauteil kopieren“ in einer beliebigen Map.",
"Click on the map where the centre of the piece should go. Turn it, set the height of its floor, then build. Open edges of copied floor get walls; where it meets floor of the same height they open again.": "Klicke auf die Map, wo die Mitte des Bauteils hin soll. Dreh es, stell die Höhe seines Bodens ein und baue es. Offene Ränder bekommen Wände, wo es an Boden gleicher Höhe stößt, öffnen sie sich wieder.",
"Piece": "Bauteil",
"Floor height": "Bodenhöhe",
"Walls on open edges": "Wände an offenen Rändern",
"Drag a rectangle around the piece first": "Zieh zuerst ein Rechteck um das Bauteil auf",
"Piece copied. Open any map and use Paste piece.": "Bauteil kopiert. Öffne eine beliebige Map und nutze „Bauteil einsetzen“.",
"Copy a piece first": "Kopiere zuerst ein Bauteil",
"Click on the map where the piece should go": "Klicke auf die Map, wo das Bauteil hin soll",
"there is nothing to copy in this rectangle": "in diesem Rechteck gibt es nichts zu kopieren",
"nothing to add": "nichts hinzuzufügen",
"The model, textures and animations of the type are copied into this map. Behaviour and collision come with the type itself. Test in game.": "Modell, Texturen und Animationen des Typs werden in diese Map kopiert. Verhalten und Kollision bringt der Typ selbst mit. Teste im Spiel.",
"Model already in this map.": "Das Modell ist schon in dieser Map.",
"Now place it on the map.": "Platziere es jetzt auf der Map.",
// --- models / characters
"Search models": "Modelle suchen",
"Pick a model.": "Wähle ein Modell.",
"Import .cbarc": "Importieren (.cbarc)",
"Import .nsbmd": "Importieren (.nsbmd)",
"Export": "Exportieren",
"Model imported": "Modell importiert",
"Format: Nintendo DS NSBMD model with its textures, packed in a .cbarc archive together with the battle animations.": "Format: Nintendo-DS-Modell (NSBMD) mit seinen Texturen, zusammen mit den Kampfanimationen in einem .cbarc-Archiv verpackt.",
"An imported .nsbmd keeps this monster's animations, so it should use the same skeleton (bone names and count) as the original.": "Ein importiertes .nsbmd behält die Animationen dieses Monsters. Es sollte daher dasselbe Skelett (Knochennamen und -anzahl) wie das Original haben.",
"Field models (walking around)": "Feldmodelle (beim Herumlaufen)",
"Battle models (party)": "Kampfmodelle (Gruppe)",
"Pick a character model.": "Wähle ein Figurenmodell.",
"Replace with another character": "Durch eine andere Figur ersetzen",
"Replace": "Ersetzen",
"Who should replace ": "Wer soll ersetzen: ",
"Search, e.g. mut, terry, alex": "Suchen, z. B. mut, terry, alex",
"The whole model file is copied, including its animations, so the new character moves with their own walk and pose animations.": "Die ganze Modelldatei wird kopiert, samt Animationen. Die neue Figur bewegt sich also mit ihren eigenen Lauf- und Posenanimationen.",
// --- music
"Songs (sequenced music)": "Lieder (Sequenzmusik)",
"Summon audio streams": "Audiostreams der Beschwörungen",
"Play": "Abspielen",
"Play preview": "Vorschau abspielen",
"Rendering preview...": "Vorschau wird berechnet …",
"Remix": "Remix",
"MIDI": "MIDI",
"WAV": "WAV",
"Replace with MIDI": "Durch MIDI ersetzen",
"Replace with WAV": "Durch WAV ersetzen",
"Replace with any PCM WAV (mono or stereo). It is resampled to 32728 Hz.": "Ersetze durch eine beliebige PCM-WAV (mono oder stereo). Sie wird auf 32728 Hz umgerechnet.",
"Tick tracks to silence them in the preview, then press Play preview. Mute in game and Set instrument change the ROM. Preview sound is an approximation of the DS sound chip.": "Hake Spuren an, um sie in der Vorschau stummzuschalten, und drücke dann „Vorschau abspielen“. „Im Spiel stumm“ und „Instrument setzen“ ändern die ROM. Der Vorschauklang ist eine Annäherung an den DS-Soundchip.",
"Mute in game": "Im Spiel stumm",
"Set instrument": "Instrument setzen",
"silence in preview": "in der Vorschau stumm",
"Song replaced": "Lied ersetzt",
"Song settings changed": "Liedeinstellungen geändert",
"Stream replaced": "Stream ersetzt",
"Track": "Spur",
"bank": "Bank",
"drum kit": "Schlagzeug",
"split instrument": "geteiltes Instrument",
"square wave": "Rechteckwelle",
"tempo %": "Tempo %",
"vol": "Lautst.",
"pitch": "Tonhöhe",
"loop": "Schleife",
"notes": "Noten",
// --- text
"Search all text": "Gesamten Text durchsuchen",
"Click a line to edit it.": "Klicke eine Zeile an, um sie zu bearbeiten.",
"Apply text changes": "Textänderungen übernehmen",
"Text updated, save the ROM to keep it": "Text geändert, speichere die ROM, um ihn zu behalten",
"Add new line": "Neue Zeile hinzufügen",
"← back to files": "← zurück zu den Dateien",
"Line": "Zeile",
// --- items
"Items and weapons": "Items und Waffen",
"Moves and Psynergy": "Fähigkeiten und Psynergie",
"Items and moves updated, save the ROM to keep them": "Items und Fähigkeiten geändert, speichere die ROM, um sie zu behalten",
"Replaceable duplicate slots": "Ersetzbare doppelte Plätze",
"These slots are exact copies of another item, so they are the safest to turn into a new weapon or armor. Rename it, set stats, Apply changes, then give it out through an enemy drop in the Enemies tab. Test in game, the game might hand out one copy somewhere.": "Diese Plätze sind genaue Kopien eines anderen Items und lassen sich daher am gefahrlosesten zu einer neuen Waffe oder Rüstung machen. Benenne es um, setze die Werte, übernimm die Änderungen und verteile es dann über einen Gegner-Drop im Reiter „Gegner“. Teste im Spiel, vielleicht verteilt das Spiel irgendwo eine Kopie.",
"name": "Name",
"price": "Preis",
"attack": "Angriff",
"defense": "Abwehr",
"element": "Element",
"class": "Klasse",
"effect": "Effekt",
"target": "Ziel",
"range": "Reichweite",
"power": "Stärke",
"special": "Spezial",
"equip bits": "Ausrüstungs-Bits",
"use move": "Fähigkeit beim Benutzen",
"unused": "unbenutzt",
"system, leave alone": "System, nicht ändern",
"PP": "PP",
// --- camera
"Off (original camera)": "Aus (Originalkamera)",
"Original camera.": "Originalkamera.",
"Over the shoulder": "Über die Schulter",
"Close camera": "Nahe Kamera",
"Town intro look": "Wie beim Stadtintro",
"Normal town distance": "Normale Stadtentfernung",
"Max distance (units)": "Maximale Entfernung (Einheiten)",
"Max tilt (degrees)": "Maximale Neigung (Grad)",
"Apply camera": "Kamera übernehmen",
"Camera set, save the ROM to keep it": "Kamera gesetzt, speichere die ROM, um sie zu behalten",
"This ROM has a camera routine DawnLab does not recognize.": "Diese ROM hat eine Kameraroutine, die DawnLab nicht kennt.",
"Off": "Aus",
"On": "An",
"Enabled": "Aktiv",
// --- difficulty
"Bulk difficulty": "Schwierigkeit für alle",
"Percent values multiply the current numbers (100 = no change). Apply as many times as you like, then save the ROM.": "Prozentwerte multiplizieren die aktuellen Zahlen (100 = keine Änderung). Wende sie so oft an, wie du willst, und speichere dann die ROM.",
"Apply to": "Anwenden auf",
"All": "Alle",
"HP %": "KP %",
"PP %": "PP %",
"Attack %": "Angriff %",
"Defense %": "Abwehr %",
"Agility %": "Initiative %",
"Luck %": "Glück %",
"Elemental power %": "Elementstärke %",
"Elemental resist %": "Elementresistenz %",
"EXP %": "EP %",
"Coins %": "Münzen %",
"Encounter rate %": "Kampfrate %",
"Extra turns per round": "Zusätzliche Züge pro Runde",
"HP regen add": "KP-Regeneration plus",
"Item drops (steps rarer)": "Item-Drops (Stufen seltener)",
"Extra enemies per slot": "Zusätzliche Gegner pro Platz",
"Extra enemies raises the max count of every enemy in random formations (up to 9 total per slot). The battle screen still has a limit on how many enemies it can show.": "„Zusätzliche Gegner“ erhöht die Höchstzahl jedes Gegners in Zufallsformationen (bis zu 9 pro Platz). Der Kampfbildschirm kann trotzdem nur begrenzt viele Gegner zeigen.",
"Apply to encounters": "Auf Zufallskämpfe anwenden",
"Preset: Hard": "Vorlage: Schwer",
"Preset: Brutal": "Vorlage: Brutal",
"Preset loaded, press Apply to enemies": "Vorlage geladen, drücke „Auf Gegner anwenden“",
"Speed-ups": "Beschleunigungen",
"Hold Start to fast-forward dialogue": "Start halten, um Dialoge vorzuspulen",
"Faster opening narration (hold Start)": "Schnellere Eröffnungserzählung (Start halten)",
"Apply speed-ups": "Beschleunigungen übernehmen",
"Speed-ups set, save the ROM to keep them": "Beschleunigungen gesetzt, speichere die ROM, um sie zu behalten",
"Narration option not available for this ROM.": "Die Erzähl-Option ist für diese ROM nicht verfügbar.",
"Fast-forward not available for this ROM.": "Vorspulen ist für diese ROM nicht verfügbar.",
// --- generic
"Search": "Suchen",
"Back": "Zurück",
"Set": "Setzen",
"from": "aus",
"matches": "Treffer",
"lines": "Zeilen",
"cancelled": "abgebrochen",
"no ROM loaded": "keine ROM geladen",
"open a ROM first": "öffne zuerst eine ROM",
"no file dialog found, type the path instead": "Kein Dateidialog gefunden, gib den Pfad stattdessen ein",
// --- server errors
"Golden Sun Dark Dawn (Japan, BO5J) uses a different text system and is not supported": "Golden Sun Dark Dawn (Japan, BO5J) nutzt ein anderes Textsystem und wird nicht unterstützt",
"Psynergy table not found in this ROM": "Psynergie-Tabelle in dieser ROM nicht gefunden",
"item table not found in this ROM": "Item-Tabelle in dieser ROM nicht gefunden",
"enemy table not found in this ROM": "Gegnertabelle in dieser ROM nicht gefunden",
"enemy group table not found in this ROM": "Formationstabelle in dieser ROM nicht gefunden",
"encounter tables not found in this ROM": "Begegnungstabellen in dieser ROM nicht gefunden",
"enemy table not where expected": "Gegnertabelle nicht an der erwarteten Stelle",
"no game text found in this ROM": "keine Spieltexte in dieser ROM gefunden",
"camera code in this ROM is not the one DawnLab knows": "der Kamera-Code dieser ROM ist nicht der, den DawnLab kennt",
"the button code in this ROM is not the one DawnLab knows": "der Tasten-Code dieser ROM ist nicht der, den DawnLab kennt",
"the intro code in this ROM is not the one DawnLab knows": "der Intro-Code dieser ROM ist nicht der, den DawnLab kennt",
"intro code not found": "Intro-Code nicht gefunden",
"file too small": "Datei zu klein",
"file not found": "Datei nicht gefunden",
"bad path": "ungültiger Pfad",
"SMPTE timing MIDI files are not supported": "MIDI-Dateien mit SMPTE-Timing werden nicht unterstützt",
"not a MIDI file": "keine MIDI-Datei",
"the MIDI file has no notes": "die MIDI-Datei enthält keine Noten",
"not a WAV file": "keine WAV-Datei",
"WAV is empty": "die WAV ist leer",
"WAV must be mono or stereo": "die WAV muss mono oder stereo sein",
"WAV must be plain PCM, 8 or 16 bit": "die WAV muss einfaches PCM mit 8 oder 16 Bit sein",
"unsupported channel count": "nicht unterstützte Kanalanzahl",
"instrument number must be 0 to 127": "die Instrumentnummer muss zwischen 0 und 127 liegen",
"this track never picks an instrument, it uses instrument 0": "diese Spur wählt nie ein Instrument, sie nutzt Instrument 0",
"no such track": "diese Spur gibt es nicht",
"no such instrument": "dieses Instrument gibt es nicht",
"unknown song": "unbekanntes Lied",
"unknown stream": "unbekannter Stream",
"sound archive not found": "Soundarchiv nicht gefunden",
"could not read the PNG": "das PNG konnte nicht gelesen werden",
"could not decode texture": "die Textur konnte nicht dekodiert werden",
"no palette found for this texture": "keine Palette für diese Textur gefunden",
"this texture uses 4x4 compression, which can't be imported yet": "diese Textur nutzt 4×4-Kompression, die noch nicht importiert werden kann",
"compressed (4x4) textures cannot be copied yet": "komprimierte (4×4) Texturen können noch nicht kopiert werden",
"that file is not an NSBMD model": "diese Datei ist kein NSBMD-Modell",
"that is not a .cbarc model archive": "das ist kein .cbarc-Modellarchiv",
"model not found": "Modell nicht gefunden",
"unknown model": "unbekanntes Modell",
"no model": "kein Modell",
"no map model": "kein Map-Modell",
"this map has no model": "diese Map hat kein Modell",
"this map has no object file": "diese Map hat keine Objektdatei",
"this map has no object list to extend": "diese Map hat keine erweiterbare Objektliste",
"this map has no collision file": "diese Map hat keine Kollisionsdatei",
"this map has no texture file": "diese Map hat keine Texturdatei",
"this map has no geometry to attach to": "diese Map hat keine Geometrie zum Anbauen",
"this map has too many materials or shapes": "diese Map hat zu viele Materialien oder Formen",
"too many textures in this map": "zu viele Texturen in dieser Map",
"texture memory of this map is full": "der Texturspeicher dieser Map ist voll",
"object types do not match this map": "die Objekttypen passen nicht zu dieser Map",
"object with unknown type": "Objekt mit unbekanntem Typ",
"unknown text file": "unbekannte Textdatei",
"nothing to undo on this map": "auf dieser Map gibt es nichts rückgängig zu machen",
"no such wall": "diese Wand gibt es nicht",
"length must be between 0 and 64": "die Länge muss zwischen 0 und 64 liegen",
"no visible floor next to this wall to take the texture from": "neben dieser Wand gibt es keinen sichtbaren Boden, von dem die Textur übernommen werden kann",
"pick a texture by clicking a visible floor first": "wähle zuerst eine Textur, indem du einen sichtbaren Boden anklickst",
"pick a floor surface as texture source": "wähle eine Bodenfläche als Texturquelle",
"the source surface has no texture": "die Quellfläche hat keine Textur",
"the area is too small": "die Fläche ist zu klein",
"no floor here": "hier ist kein Boden",
"unknown interface language": "unbekannte Oberflächensprache",
// grouped tabs, save menu and hints on Silver Dawn
"← Builder": "← Baukasten",
"Save the edited game as a ROM or as a patch": "Das geänderte Spiel als ROM oder als Patch speichern",
"Save ROM ▾": "ROM speichern ▾",
"Writes a new file with your changes. The original ROM is never overwritten.": "Schreibt eine neue Datei mit deinen Änderungen. Die Original-ROM wird nie überschrieben.",
"Save as ROM (.nds)": "Als ROM speichern (.nds)",
"Save as patch (.xdelta)": "Als Patch speichern (.xdelta)",
"Editors change the ROM directly; the builder builds on top of it.": "Editoren ändern die ROM direkt; der Baukasten baut darauf auf.",
"Battles": "Kämpfe",
"World": "Welt",
"Content": "Inhalt",
"Gameplay": "Spielablauf",
"Difficulty & encounters": "Schwierigkeit & Begegnungen",
"In Silver Dawn, “Skip intro” is enough.": "In Silver Dawn reicht ‚Vorspann überspringen‘.",
"Silver Dawn also has “Random battles”; both work together.": "Silver Dawn hat auch ‚Zufallskämpfe‘; beides wirkt zusammen.",
"Editors": "Editoren",
"Encounters": "Begegnungen",
"This ROM has a camera routine the editors do not recognize.": "Diese ROM hat eine Kameraroutine, die die Editoren nicht kennen."
}};

// Patterns for texts that are put together at run time.
const I18P = {de: [
  [/^(\d+) lines$/, "$1 Zeilen"],
  [/^(\d+) matches$/, "$1 Treffer"],
  [/^(\d+) textures$/, "$1 Texturen"],
  [/^Undo \((\d+)\)$/, "Rückgängig ($1)"],
  [/^Objects \((\d+)\)$/, "Objekte ($1)"],
  [/^Texture: (.+)\. Now drag a rectangle on the map\.$/, "Textur: $1. Zieh jetzt ein Rechteck auf der Map auf."],
  [/^Texture: (.+)\. Now click points on the map\.$/, "Textur: $1. Klicke jetzt Punkte auf der Map an."],
  [/^(\d+) KB \/ (\d+) KB$/, "$1 KB / $2 KB"],
  [/^Model copied from (.+) with (\d+) textures\.$/, "Modell aus $1 mit $2 Texturen kopiert."],
  [/^Animations: (.+)$/, "Animationen: $1"],
  [/^This map has no animation file of type (.+), those animations are left out\.$/, "Diese Map hat keine Animationsdatei vom Typ $1, diese Animationen fehlen."],
  [/^no map has a model called "(.+)"$/, "keine Map hat ein Modell namens „$1“"],
  [/^the model of "(.+)" is not in this map; add the type through “Bring in an object type” so it is copied$/, "das Modell von „$1“ ist nicht in dieser Map. Füge den Typ über „Objekttyp aus einer anderen Map holen“ hinzu, damit es kopiert wird"],
  [/^(\d+) triangles, (\d+) collision triangles, floor height (.+)$/, "$1 Dreiecke, $2 Kollisionsdreiecke, Bodenhöhe $3"],
  [/^(.+), (\d+) triangles$/, "$1, $2 Dreiecke"],
  [/^Saved (.+)$/, "Gespeichert: $1"],
  [/^Patch saved (.+)\. The opened ROM is not the clean Europe dump, the patch only fits that exact file\.$/, "Patch gespeichert: $1. Die geöffnete ROM ist nicht der saubere Europa-Dump, der Patch passt nur auf genau diese Datei."],
  [/^Patch saved (.+)$/, "Patch gespeichert: $1"],
  [/^Changed (.+)$/, "Geändert: $1"],
  [/^Encounter rates scaled, (\d+) formation slots changed$/, "Kampfraten angepasst, $1 Formationsplätze geändert"],
  [/^Map objects updated \((\d+)\), save the ROM to keep them$/, "Map-Objekte geändert ($1), speichere die ROM, um sie zu behalten"],
  [/^Silence track (\d+) in the game\?$/, "Spur $1 im Spiel stummschalten?"],
  [/^Track (\d+)$/, "Spur $1"],
  [/^New line (.+)$/, "Neue Zeile $1"],
  [/^Remixed \((.+)$/, "Remix erstellt ($1"],
  [/^showing 150, search to narrow$/, "150 werden gezeigt, such genauer, um einzugrenzen"],
  [/^(.+) ROM \((\w+)\): tables were located automatically\. Test-play your edits before sharing\.$/, (m, a, b) => `${a === "Europe" ? "Europa" : a}-ROM (${b}): Die Tabellen wurden automatisch gefunden. Spiel deine Änderungen an, bevor du sie weitergibst.`],
  [/^Europe · (\w+)$/, "Europa · $1"],
  [/^appears in area (.+)$/, "kommt vor in Gebiet $1"],
  [/^#(\d+) · appears in area (.+)$/, "#$1 · kommt vor in Gebiet $2"],
  [/^#(\d+) · not in any random encounter \(boss, event or unused\)$/, "#$1 · in keinem Zufallskampf (Boss, Ereignis oder unbenutzt)"],
  [/^in tables (.+)$/, "in Tabellen $1"],
  [/^maps (.+)$/, "Maps $1"],
  [/^Area (\d+)$/, "Gebiet $1"],
  [/^(\d+) tables?$/, (m, n) => n === "1" ? "1 Tabelle" : `${n} Tabellen`],
  [/^copy of #(\d+), replaceable$/, "Kopie von #$1, ersetzbar"],
  [/^Same item as slot (\d+)$/, "Gleiches Item wie Platz $1"],
  [/^copy of #(\d+)$/, "Kopie von #$1"],
  [/^this ROM is "(\w+)", DawnLab needs Golden Sun Dark Dawn \(USA BO5E or Europe BO5P\)$/, "Diese ROM ist „$1“, DawnLab braucht Golden Sun Dark Dawn (USA BO5E oder Europa BO5P)"],
  [/^point \(([-\d. ]+)\) is outside this model's range$/, "der Punkt ($1) liegt außerhalb des Bereichs dieses Modells"],
  [/^texture "(.+)" not found$/, "Textur „$1“ nicht gefunden"],
  [/^the PNG must be (\d+)x(\d+) \(same size as the original texture\)$/, "das PNG muss $1×$2 groß sein (so groß wie die Originaltextur)"],
  [/^the Windows file dialog could not be opened \((.*)\); type the path instead$/, "Die Windows-Dateiauswahl ließ sich nicht öffnen ($1). Gib den Pfad bitte direkt ein."],
  [/^overlay (\d+) missing$/, "Overlay $1 fehlt"],
  [/^(.+): names and texts from the game\. The interface is available in English and German \(Settings\)\.$/, "$1: Namen und Texte aus dem Spiel. Die Oberfläche gibt es auf Deutsch und Englisch (Einstellungen)."],
  [/^(battle|kernel) text: (.+)$/, (m, a, b) => `Spieltext (${a}): ${trText(b)}`],
]};

let UIL = "en";
const I18_ORIG = new WeakMap();      // text node -> {orig: English text, shown: what is on screen}
const I18_ATTR = new WeakMap();      // element -> {attr: {orig, shown}}

function trText(s) {
  if (UIL === "en" || !s) return s;
  const D = I18N[UIL] || {};
  const m = s.match(/^(\s*)([\s\S]*?)(\s*)$/);
  const core = m[2];
  if (!core) return s;
  let t = D[core];
  if (t === undefined) {
    for (const [re, rp] of I18P[UIL] || []) {
      if (re.test(core)) { t = core.replace(re, rp); break; }
    }
  }
  if (t === undefined) {
    // multi-line messages: translate line by line
    if (core.includes("\n")) {
      const parts = core.split("\n").map(trText);
      t = parts.join("\n");
    } else return s;
  }
  return m[1] + t + m[3];
}

function i18Skip(el) {
  return el && (el.nodeName === "SCRIPT" || el.nodeName === "STYLE" || el.nodeName === "TEXTAREA" || (el.closest && el.closest("[data-noi18n]")));
}

function trNode(n) {
  if (n.nodeType === 3) {
    if (i18Skip(n.parentElement)) return;
    let st = I18_ORIG.get(n);
    // text the app wrote since we last touched it is the new original
    if (!st || n.nodeValue !== st.shown) { st = {orig: n.nodeValue}; I18_ORIG.set(n, st); }
    const t = trText(st.orig);
    st.shown = t;
    if (n.nodeValue !== t) n.nodeValue = t;
    return;
  }
  if (n.nodeType !== 1 || i18Skip(n)) return;
  for (const a of ["placeholder", "title"]) {
    if (!n.hasAttribute(a)) continue;
    const all = I18_ATTR.get(n) || {};
    const cur = n.getAttribute(a);
    let st = all[a];
    if (!st || cur !== st.shown) st = all[a] = {orig: cur};
    I18_ATTR.set(n, all);
    const t = trText(st.orig);
    st.shown = t;
    if (cur !== t) n.setAttribute(a, t);
  }
  for (const c of n.childNodes) trNode(c);
}

function i18Apply() {
  trNode(document.body);
  document.documentElement.lang = UIL;
}

const i18Obs = new MutationObserver(ms => {
  for (const m of ms) {
    if (m.type === "childList") m.addedNodes.forEach(trNode);
    else trNode(m.target);
  }
});

function i18Start() {
  i18Apply();
  i18Obs.observe(document.body, {childList: true, subtree: true, characterData: true, attributes: true, attributeFilter: ["placeholder", "title"]});
}

// questions asked with confirm() are translated too
const i18Confirm = window.confirm.bind(window);
window.confirm = msg => i18Confirm(trText(String(msg)));

async function setUILang(l, save) {
  UIL = I18N[l] || l === "en" ? l : "en";
  i18Apply();
  try { localStorage.setItem("dawnlab.uiLang", UIL); } catch (e) {}
  if (save) {
    try { await fetch("/api/settings", {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify({uiLang: UIL})}); } catch (e) {}
  }
  const sel = document.getElementById("uilang");
  if (sel) sel.value = UIL;
}

async function i18Init() {
  let l = "";
  try { const j = await (await fetch("/api/settings")).json(); l = j.uiLang || ""; } catch (e) {}
  if (!l) { try { l = localStorage.getItem("dawnlab.uiLang") || ""; } catch (e) {} }
  if (!l) l = (navigator.language || "en").toLowerCase().startsWith("de") ? "de" : "en";
  UIL = l;
  i18Start();
  const sel = document.getElementById("uilang");
  if (sel) sel.value = UIL;
  i18Ready = true;
  // a ROM may have been opened before the saved language was known
  if (typeof syncGameLang === "function") syncGameLang();
}
let i18Ready = false;
