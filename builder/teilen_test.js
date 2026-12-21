// Tests of the scene packages (teilen.js): node builder/teilen_test.js
// (run by src/teilen_test.go). Owner → helper → owner with id clashes.
'use strict';
const assert = require('assert');
const path = require('path');
const T = require(path.join(__dirname, 'teilen.js'));

const owner = {
  projektId: 'prOWNER', autorName: 'Dennis', textSprache: 'de', merkerNext: 0x1010,
  merkerNamen: { 0x1003: 'Karis getroffen' },
  figurDesigns: [{ id: 'gba_hama', name: 'Hama', base: 675, farben: { 1: '#9a70d8' } }, { id: 'fX', name: 'Fremder', base: 300, farben: {} }],
  steckbriefe: [{ id: 'k1', name: 'Karis', spricht: 'knapp, spöttisch' }],
  stilregeln: 'Matthew spricht nie.',
  staedte: [{ name: 'Hafenstadt', platz: 3, x0: 0, z0: 0, w: 4, h: 4, boden: ['....'], hoehe: ['4444'], objekte: [], marken: [],
    figuren: [{ id: 'f1', char: 10, x: 1, z: 1, dir: 0, text: 'geheimes Wissen' }],
    ausloeser: [{ x: 1, z: 1, radius: 1, merker: 0x1004, szene: [{ art: 'sagen', text: 'noch geheimer' }] }] }],
  ddOrte: [{ ort: 'dd:69', figuren: [{ id: 'd1', char: 354, x: 2, z: 2, dir: 0, text: 'Hallo vom Ort', design: 'fX' }, { id: 'd2', char: 355, x: 3, z: 3, dir: 0, text: 'unbenutzt' }] }],
  story: [
    { id: 'sB', name: 'Der Verrat', ort: 'stadt:Hafenstadt', start: { art: 'betreten' }, merker: 0x1001, ausMerker: 0x1002, figuren: [], szene: [{ art: 'sagen', wer: 'f1', text: 'Spoiler!' }] },
    { id: 'sA', name: 'Am Brunnen', ort: 'dd:69', start: { art: 'betreten', nach: 'sB', bedingung: 0x1001 }, merker: 0x1005, ausMerker: 0x1006,
      figuren: [{ id: 'pM', wer: 'matthew', x: 0, z: 0, dir: 180 }, { id: 'pG', design: 'fX', x: 1, z: 0, dir: 0 }, { id: 'pD', wer: 'd1', x: 2, z: 2, dir: 0 }],
      szene: [{ art: 'sagen', wer: 'pG', text: 'Hallo!', tr: { text: { en: 'Hello!', '@en': 'abc' } } }, { art: 'blick', wer: 'pD', wen: 'pG' },
        { art: 'merker', merker: 0x1003 }, { art: 'musik', musik: 12, dauer: 30 }],
      brief: { wer: 'Matthew, ein Fremder', ziel: 'Der Fremde warnt Matthew', profile: ['k1'] } }]
};

// ---- export for a helper ----
const pkg = T.tlExport(owner, ['sA'], { helfer: true, stil: true });
const txt = JSON.stringify(pkg);
assert.strictEqual(pkg.format, 'silverdusk-szene');
assert.strictEqual(pkg.version, 1);
assert.strictEqual(pkg.szenen.length, 1);
assert.deepStrictEqual(pkg.szenen[0].ursprung, { projekt: 'prOWNER', id: 'sA' });
for (const secret of ['Der Verrat', 'Spoiler', 'geheim', 'unbenutzt', 'Hallo vom Ort', 'Hafenstadt'])
  assert(!txt.includes(secret), 'helper package leaks ' + secret);
assert.deepStrictEqual(pkg.orte, [{ ort: 'dd:69', figuren: [{ id: 'd1', char: 354, design: 'fX', x: 2, z: 2, dir: 0 }] }]);
assert.deepStrictEqual(pkg.designs.map(d => d.id), ['fX']);
assert.deepStrictEqual(pkg.steckbriefe.map(p => p.id), ['k1']);
assert.strictEqual(pkg.stilregeln, 'Matthew spricht nie.');
assert.deepStrictEqual(pkg.musik, [{ nr: 12 }]);
const byNr = Object.fromEntries(pkg.merker.map(f => [f.nr, f]));
assert.deepStrictEqual(Object.keys(byNr).map(Number).sort(), [0x1001, 0x1003, 0x1005, 0x1006]);
assert.strictEqual(byNr[0x1001].extern, true);              // the condition: no name
assert(/^Merker von außen/.test(byNr[0x1001].name));
assert.strictEqual(byNr[0x1003].name, 'Karis getroffen');
assert.strictEqual(byNr[0x1003].benannt, true);
assert.strictEqual(byNr[0x1005].key, 'prOWNER:' + 0x1005);
assert.strictEqual(pkg.szenen[0].szene[0].tr.text.en, 'Hello!');
assert.strictEqual(pkg.szenen[0].start.nach, 'sB');           // the id only

// ---- the helper's project: the same scene id and a figure id are taken ----
const helper = {
  projektId: 'prHELPER', autorName: 'Lena', textSprache: 'de', merkerNext: 0x1001,
  figurDesigns: [{ id: 'gba_hama', name: 'Hama', base: 675, farben: { 1: '#9a70d8' } }],
  staedte: [], story: [{ id: 'sA', name: 'Eigene Szene', ort: 'dd:1', start: { art: 'betreten' }, merker: 0x1000, figuren: [{ id: 'pG', wer: 'matthew', x: 0, z: 0, dir: 0 }], szene: [] }]
};
const r1 = T.tlImport(helper, T.tlParse(JSON.stringify(pkg)), { ersetzen: true });
assert.strictEqual(helper.story.length, 1, 'the project given is not changed');
const H = r1.Q;
assert.strictEqual(H.story.length, 2, 'no replace: the helper never had this scene');
const hs = H.story[1];
assert.notStrictEqual(hs.id, 'sA');
assert.deepStrictEqual(hs.ursprung, { projekt: 'prOWNER', id: 'sA' });
const guest = hs.figuren.find(f => f.design === 'fX');
assert.notStrictEqual(guest.id, 'pG', 'figure id clash remapped');
assert.strictEqual(hs.szene[0].wer, guest.id);
assert.strictEqual(hs.szene[1].wen, guest.id);
assert.strictEqual(hs.szene[1].wer, 'pD');
assert(hs.merker >= 0x1001 && hs.merker !== 0x1005);
assert.strictEqual(hs.start.nach, undefined);
assert.strictEqual(hs.paketNach, 'sB');
const hdd = H.ddOrte.find(o => o.ort === 'dd:69');
assert.deepStrictEqual(hdd.figuren.map(f => f.id), ['d1']);
assert.strictEqual(hdd.figuren[0].text, undefined);
assert(H.figurDesigns.some(d => d.id === 'fX'));
assert.strictEqual(H.steckbriefe[0].von, 'prOWNER');
assert.strictEqual(H.fremdeStilregeln.prOWNER.text, 'Matthew spricht nie.');
const allFlags = [hs.merker, hs.ausMerker, hs.start.bedingung, hs.szene[2].merker];
assert.strictEqual(new Set(allFlags).size, 4, 'four different flags');
assert(!allFlags.includes(0x1000), 'the helper\'s own flag stays free');

// ---- the helper builds on: one more line and a flag of their own ----
hs.szene.push({ art: 'sagen', wer: 'pD', text: 'Pass auf dich auf.' });
const newFlag = T.tlAllocFlag(H);
hs.szene.push({ art: 'merker', merker: newFlag });
H.steckbriefe[0].spricht = 'geändert beim Helfer';
const back = T.tlExport(H, [hs.id], { helfer: true });
assert.strictEqual(back.autor, 'Lena');
assert.strictEqual(back.szenen[0].start.nach, 'sB');
assert.deepStrictEqual(back.szenen[0].ursprung, { projekt: 'prOWNER', id: 'sA' });

// ---- back into the owner's project, replacing the scene ----
const r2 = T.tlImport(owner, T.tlParse(JSON.stringify(back)), { ersetzen: true });
const O = r2.Q;
assert.strictEqual(O.story.length, 2);
const os = O.story[1];
assert.strictEqual(os.id, 'sA');
assert.strictEqual(os.ursprung, undefined);
assert.strictEqual(os.merker, 0x1005);
assert.strictEqual(os.ausMerker, 0x1006);
assert.strictEqual(os.start.bedingung, 0x1001);
assert.strictEqual(os.start.nach, 'sB');
assert.strictEqual(os.szene[2].merker, 0x1003);
const nf = os.szene[5].merker;
assert(nf >= 0x1010, 'the helper\'s new flag gets a new number in the owner\'s project');
assert.strictEqual(os.szene[4].text, 'Pass auf dich auf.');
assert.strictEqual(os.szene[0].wer, 'pG', 'figure ids of the replaced scene are free again');
assert.strictEqual(os.autor, 'Lena');
assert.deepStrictEqual(O.credits, [{ name: 'Lena', beitrag: 'Am Brunnen' }]);
assert.strictEqual(O.steckbriefe[0].spricht, 'knapp, spöttisch', 'own profiles are not overwritten');
assert.strictEqual(O.fremdeStilregeln, undefined);
assert.strictEqual(O.ddOrte[0].figuren.find(f => f.id === 'd1').text, 'Hallo vom Ort');
assert.strictEqual(O.figurDesigns.length, 2);
assert(r2.notes.some(n => n.art === 'ersetzt'));
assert(T.tlCreditsText(O).includes('Lena – Am Brunnen'));

// the same package again: nothing doubles, the new flag is found by its key
const r3 = T.tlImport(O, back, { ersetzen: true });
assert.strictEqual(r3.Q.story.length, 2);
assert.strictEqual(r3.Q.story[1].szene[5].merker, nf);
assert.deepStrictEqual(r3.Q.credits, [{ name: 'Lena', beitrag: 'Am Brunnen' }]);

// without replacing: a second scene with new ids
const r4 = T.tlImport(owner, back, { ersetzen: false });
assert.strictEqual(r4.Q.story.length, 3);
const copy = r4.Q.story[2];
assert.notStrictEqual(copy.id, 'sA');
assert.notStrictEqual(copy.figuren.find(f => f.design === 'fX').id, 'pG');
assert.strictEqual(copy.merker, 0x1005, 'flags of the owner keep their numbers');

// a full package (not for helpers) carries the town with texts and names
const full = T.tlExport(owner, ['sB'], { helfer: false });
assert.strictEqual(full.orte[0].plan.figuren[0].text, 'geheimes Wissen');
assert.strictEqual(full.orte[0].plan.platz, undefined);
const intoHelper = T.tlImport(helper, full, {}).Q;
const town = intoHelper.staedte.find(c => c.name === 'Hafenstadt');
assert(town && town.ausloeser[0].merker !== 0x1004 && town.ausloeser[0].merker >= 0x1001);

// a changed design comes as a copy
const h2 = JSON.parse(JSON.stringify(helper)); h2.figurDesigns.push({ id: 'fX', name: 'Fremder', base: 301, farben: {} });
const r5 = T.tlImport(h2, pkg, {}).Q;
const fx2 = r5.figurDesigns.filter(d => d.base === 300);
assert.strictEqual(fx2.length, 1); assert.notStrictEqual(fx2[0].id, 'fX');
assert.strictEqual(r5.story[1].figuren.find(f => f.design === fx2[0].id).x, 1);

// bad files
assert.throws(() => T.tlParse('nope'));
assert.throws(() => T.tlParse(JSON.stringify({ format: 'x', szenen: [] })));
assert.throws(() => T.tlParse(JSON.stringify(Object.assign({}, pkg, { version: 99 }))), /neueren/);
assert.strictEqual(T.tlPackageName(pkg), 'Am Brunnen.sdszene');

// ---- stage sets: a scene in an own town goes with the town, its room, its world map place ----
const o2 = JSON.parse(JSON.stringify(owner));
o2.staedte[0].objekte = [{ typ: 'haus', x: 1, z: 1, innen: { typ: 'stadt', stadt: 'Hafenstube' } }];
o2.staedte[0].marken = [{ typ: 'eingang', id: 0, x: 0, z: 0, dir: 0 }, { typ: 'ausgang', id: 1, x: 3, z: 3, dir: 0, ziel: { typ: 'stadt', stadt: 'Bergdorf', eingang: 0 } },
  { typ: 'ausgang', id: 2, x: 3, z: 0, dir: 0, ziel: { typ: 'welt', ort: 'neu1' } }];
o2.staedte.push({ name: 'Hafenstube', x0: 0, z0: 0, w: 2, h: 2, boden: ['..'], hoehe: ['44'], objekte: [], marken: [{ typ: 'ausgang', id: 0, x: 0, z: 0, dir: 0, ziel: { typ: 'tuer' } }], figuren: [{ id: 'f9', char: 3, x: 0, z: 0, dir: 0, text: 'Stubengeheimnis' }] });
o2.staedte.push({ name: 'Bergdorf', x0: 0, z0: 0, w: 2, h: 2, boden: ['..'], hoehe: ['44'], objekte: [], marken: [], figuren: [{ id: 'f8', char: 3, x: 0, z: 0, dir: 0, text: 'Bergdorfgeheimnis' }] });
o2.welt = { orte: { 12: { label: 'Hafen', ziel: { typ: 'stadt', stadt: 'Hafenstadt' } }, 13: { label: 'Berg', ziel: { typ: 'stadt', stadt: 'Bergdorf' } } },
  neu: [{ label: 'Anderes' }, { label: 'Hafen Süd', ziel: { typ: 'stadt', stadt: 'Hafenstadt' } }] };
o2.story.push({ id: 'sC', name: 'Im Hafen', ort: 'stadt:Hafenstadt', start: { art: 'betreten' }, merker: 0x1007, figuren: [], szene: [] });
assert.deepStrictEqual(T.tlStageTowns(o2, 'Hafenstube'), ['Hafenstube', 'Hafenstadt']);
const kp = T.tlExport(o2, ['sC'], { helfer: true });
assert.deepStrictEqual(kp.orte.map(o => o.ort), ['stadt:Hafenstadt', 'stadt:Hafenstube']);
assert(kp.orte.every(o => o.plan.kulisse.von === 'prOWNER'));
const kt = JSON.stringify(kp); for (const secret of ['Bergdorfgeheimnis', 'Stubengeheimnis', 'geheimes Wissen']) assert(!kt.includes(secret), secret);
assert.deepStrictEqual(Object.keys(kp.welt.orte), ['12']);
assert.deepStrictEqual(kp.welt.neu.map(n => n.k), [1]);
const hk0 = JSON.parse(JSON.stringify(helper)); hk0.welt = { orte: {}, neu: [{ label: 'Eigener Ort' }] };
const rk = T.tlImport(hk0, kp, {}); const HK = rk.Q;
const hafen = HK.staedte.find(c => c.name === 'Hafenstadt');
assert(hafen.kulisse && HK.staedte.find(c => c.name === 'Hafenstube').kulisse);
assert.strictEqual(hafen.marken[1].ziel.stadt, 'Bergdorf', 'the exit stays; the build leads it back as a placeholder');
assert.strictEqual(hafen.marken[2].ziel.ort, 'neu1', 'new world place renumbered');
assert.strictEqual(HK.welt.neu[1].label, 'Hafen Süd');
assert(HK.welt.orte[12]);
assert(rk.notes.some(n => n.art === 'warn' && /Bergdorf/.test(n.t)));
// back to the owner: the owner's towns stay as they are
const kb = T.tlExport(HK, [HK.story.find(s => s.name === 'Im Hafen').id], { helfer: true });
const ok2 = T.tlImport(o2, kb, { ersetzen: true }).Q;
assert.deepStrictEqual(ok2.staedte, o2.staedte);
assert.deepStrictEqual(ok2.welt, o2.welt);

// ---- proposals: the helper moved the owner's person and gave them a line ----
const hp2 = JSON.parse(JSON.stringify(H));
const d1 = hp2.ddOrte.find(o => o.ort === 'dd:69').figuren.find(f => f.id === 'd1');
assert.strictEqual(d1.paketVon, 'prOWNER');
d1.x = 5; d1.text = 'Neuer Satz vom Helfer';
const pb = T.tlExport(hp2, [hs.id], { helfer: true });
const rp = T.tlImport(owner, pb, { ersetzen: true });
assert.strictEqual(rp.vorschlaege.length, 1);
assert.deepStrictEqual(rp.vorschlaege[0].felder.map(f => f[0]).sort(), ['text', 'x']);
assert.strictEqual(rp.Q.ddOrte[0].figuren[0].x, 2, 'nothing changes before it is accepted');
T.tlApplyProposals(rp.Q, rp.vorschlaege, [0]);
assert.strictEqual(rp.Q.ddOrte[0].figuren[0].x, 5);
assert.strictEqual(rp.Q.ddOrte[0].figuren[0].text, 'Neuer Satz vom Helfer');
assert.strictEqual(rp.Q.ddOrte[0].figuren[0].paketVon, undefined);
// a helper writing in English: the accepted line waits for a German translation
const hp3 = JSON.parse(JSON.stringify(hp2)); hp3.textSprache = 'en';
hp3.ddOrte.find(o => o.ort === 'dd:69').figuren.find(f => f.id === 'd1').text = 'Welcome, traveller.';
const rq = T.tlImport(owner, T.tlExport(hp3, [hs.id], { helfer: true }), { ersetzen: true });
T.tlApplyProposals(rq.Q, rq.vorschlaege, [0]);
const d1q = rq.Q.ddOrte[0].figuren[0];
assert.deepStrictEqual(d1q.trOffen, { text: 'en' });
assert.strictEqual(d1q.tr.text.en, 'Welcome, traveller.');
// ---- items, vortexes and recaps go along ----
const o3 = JSON.parse(JSON.stringify(owner));
o3.gegenstaende = [{ id: 'gBrief', basis: 240, name: 'Brief von Karis', beschreibung: 'Ein versiegelter Brief.', art: 'brief', brief: 'Komm nach Belinsk.', slot: 270, farbe: { ton: 0, saett: 0, hell: 0 } },
  { id: 'gAnders', basis: 12, name: 'Unbenutzt', beschreibung: '' }];
o3.ddOrte[0].objekte = [{ typ: 'r:wirbel', x: 4, z: 4, rot: 0, wirbel: { id: 'w1', merker: 0x1008, aus: true } }, { typ: 'kiste', x: 1, z: 1 }];
const sA3 = o3.story.find(s => s.id === 'sA');
sA3.szene.push({ art: 'gegenstand', gegenstandNeu: 'gBrief', merker: 0x1009 }, { art: 'wirbel', wirbel: 'w1', modus: 'erscheint', merker: 0x1008, loeschen: true });
sA3.zusammenfassung = { titel: 'Ein Brief', text: 'Karis schreibt aus Belinsk.' };
const p3 = T.tlExport(o3, ['sA'], { helfer: true });
assert.deepStrictEqual(p3.gegenstaende.map(g => g.id), ['gBrief'], 'only the items the scene gives');
assert.deepStrictEqual(p3.orte[0].objekte.map(o => o.typ), ['r:wirbel'], 'the place\'s vortexes, nothing else of it');
assert.strictEqual(p3.szenen[0].zusammenfassung.titel, 'Ein Brief');
const f3 = Object.fromEntries(p3.merker.map(f => [f.nr, f]));
assert(f3[0x1008] && !f3[0x1008].extern, 'the vortex\'s flag is set by the scene');
assert(f3[0x1009] && !f3[0x1009].extern, 'the item\'s flag is set by the scene');
// into a helper writing English with one item of the same id (another item) and three more
const h3 = JSON.parse(JSON.stringify(helper)); h3.textSprache = 'en';
h3.gegenstaende = [{ id: 'gBrief', basis: 5, name: 'Own thing', beschreibung: '' }];
h3.ddOrte = [{ ort: 'dd:69', figuren: [], objekte: [{ typ: 'r:wirbel', x: 0, z: 0, wirbel: { id: 'w2' } }] }];
const r6 = T.tlImport(h3, p3, {}); const H3 = r6.Q; const hs3 = H3.story[H3.story.length - 1];
assert.strictEqual(H3.gegenstaende.length, 2);
const gi = H3.gegenstaende[1];
assert.notStrictEqual(gi.id, 'gBrief', 'an item id clash gets a new id');
assert.strictEqual(gi.slot, 270);
assert.strictEqual(gi.paketVon, 'prOWNER');
const giv = hs3.szene.find(x => x.art === 'gegenstand');
assert.strictEqual(giv.gegenstandNeu, gi.id);
const vstep = hs3.szene.find(x => x.art === 'wirbel');
const hv = H3.ddOrte[0].objekte.find(o => o.wirbel.id === 'w1');
assert(hv, 'the vortex comes along');
assert.strictEqual(hv.wirbel.merker, vstep.merker, 'vortex and step keep one flag');
assert.notStrictEqual(vstep.merker, 0x1008);
assert.strictEqual(giv.merker !== vstep.merker && giv.merker >= 0x1001, true);
assert.deepStrictEqual(gi.trOffen, { name: 'de', beschreibung: 'de', brief: 'de' }, 'item texts wait for an English translation');
assert.deepStrictEqual(hs3.zusammenfassung.trOffen, { titel: 'de', text: 'de' });
// back to the owner: the owner's item and vortex stay, the step finds them again
const b3 = T.tlExport(H3, [hs3.id], { helfer: true });
const O3 = T.tlImport(o3, b3, { ersetzen: true }).Q;
assert.deepStrictEqual(O3.gegenstaende, o3.gegenstaende);
const os3 = O3.story.find(s => s.id === 'sA');
assert.strictEqual(os3.szene.find(x => x.art === 'gegenstand').gegenstandNeu, 'gBrief');
assert.strictEqual(os3.szene.find(x => x.art === 'wirbel').merker, 0x1008);
assert.strictEqual(O3.ddOrte[0].objekte.filter(o => o.typ === 'r:wirbel' && o.wirbel.id === 'w1').length, 1, 'the vortex is not doubled');
assert(O3.ddOrte[0].objekte.some(o => o.wirbel && o.wirbel.id === 'w2'), 'a vortex the helper placed there comes along');
// a place with only a vortex (no people of its own) comes too
const o5 = JSON.parse(JSON.stringify(o3)); o5.ddOrte[0].figuren = []; o5.story.find(s => s.id === 'sA').figuren = o5.story.find(s => s.id === 'sA').figuren.filter(f => f.id !== 'pD');
o5.story.find(s => s.id === 'sA').szene = o5.story.find(s => s.id === 'sA').szene.filter(x => x.wer !== 'pD');
const p5 = T.tlExport(o5, ['sA'], { helfer: true });
assert.deepStrictEqual(p5.orte[0].figuren, undefined);
assert.strictEqual(T.tlImport(helper, p5, {}).Q.ddOrte[0].objekte[0].wirbel.id, 'w1');
// a project with four items already: the item cannot come
const h4 = JSON.parse(JSON.stringify(helper)); h4.gegenstaende = [1, 2, 3, 4].map(i => ({ id: 'x' + i, basis: i, name: 'X' + i }));
const r7 = T.tlImport(h4, p3, {});
assert.strictEqual(r7.Q.gegenstaende.length, 4);
assert(r7.notes.some(n => n.art === 'warn' && /vier freie Plätze/.test(n.t)));
// ---- bosses go with the scenes that fight or follow them ----
const o6 = JSON.parse(JSON.stringify(owner));
o6.bosse = [{ id: 'bX', name: 'Wächter', ort: 'dd:70', x: 1, z: 1, dir: 180, char: 108, start: 'zone', radius: 2, merker: 0x100a, zoneMerker: 0x100b, bedingung: 0x1001, text: 'Halt!', gegner: [{ gegner: 18, hp: 300, wirbel: 'versiegeln' }] },
  { id: 'bY', name: 'Unbeteiligt', ort: 'dd:70', x: 0, z: 0, merker: 0x100c, gegner: [] }];
const sA6 = o6.story.find(s => s.id === 'sA');
sA6.szene.push({ art: 'kampf', boss: 'bX' });
o6.story.push({ id: 'sD', name: 'Nach dem Sieg', ort: 'dd:70', start: { art: 'betreten', nach: 'boss:bX' }, merker: 0x100d, figuren: [], szene: [] });
const p6 = T.tlExport(o6, ['sA', 'sD'], { helfer: true });
assert.deepStrictEqual(p6.bosse.map(b => b.id), ['bX'], 'only the bosses the scenes name');
assert(p6.orte.some(o => o.ort === 'dd:70'), 'the boss\'s place goes along');
const f6 = Object.fromEntries(p6.merker.map(f => [f.nr, f]));
assert(f6[0x100a] && !f6[0x100a].extern && f6[0x100b] && !f6[0x100b].extern, 'the boss\'s own flags');
const h6 = JSON.parse(JSON.stringify(helper)); h6.textSprache = 'en'; h6.bosse = [{ id: 'bX', name: 'Fremd', ort: 'dd:1', x: 0, z: 0, merker: 0x1000, gegner: [] }];
const r8 = T.tlImport(h6, p6, {}); const H6 = r8.Q;
const hb = H6.bosse.find(b => b.name === 'Wächter');
assert(hb && hb.id !== 'bX' && hb.paketId === 'bX', 'a boss id clash gets a new id');
const hsA = H6.story.find(s => s.name === 'Am Brunnen'), hsD = H6.story.find(s => s.name === 'Nach dem Sieg');
assert.strictEqual(hsA.szene.find(x => x.art === 'kampf').boss, hb.id);
assert.strictEqual(hsD.start.nach, 'boss:' + hb.id);
assert(hb.merker !== 0x100a && hb.zoneMerker !== hb.merker && hb.merker >= 0x1001);
assert.deepStrictEqual(hb.trOffen, { text: 'de' });
// back to the owner: the owner's boss stays, the scenes find it again
const b6 = T.tlExport(H6, [hsA.id, hsD.id], { helfer: true });
assert.deepStrictEqual(b6.bosse.map(b => b.id), ['bX']);
const O6 = T.tlImport(o6, b6, { ersetzen: true }).Q;
assert.deepStrictEqual(O6.bosse, o6.bosse);
assert.strictEqual(O6.story.find(s => s.id === 'sA').szene.find(x => x.art === 'kampf').boss, 'bX');
assert.strictEqual(O6.story.find(s => s.id === 'sD').start.nach, 'boss:bX');
// ---- a walk along a way keeps its points, there and back ----
const o7 = JSON.parse(JSON.stringify(owner));
const way = { art: 'gehen', wer: 'pG', x: 4, z: 1, weg: [[1, 1], [2.5, -0.5], [4, -0.5]], zugleich: true };
o7.story.find(s => s.id === 'sA').szene.push(JSON.parse(JSON.stringify(way)), { art: 'richtung', wer: 'pM', wert: 90 });
const p7 = T.tlExport(o7, ['sA'], { helfer: true });
assert.deepStrictEqual(p7.szenen[0].szene.find(x => x.art === 'gehen').weg, way.weg);
const h7 = JSON.parse(JSON.stringify(helper)); h7.textSprache = 'en';
const H7 = T.tlImport(h7, T.tlParse(JSON.stringify(p7)), {}).Q;
const hw = H7.story.find(s => s.name === 'Am Brunnen').szene.find(x => x.art === 'gehen');
assert.deepStrictEqual(hw.weg, way.weg, 'the way survives the import (also with the language swap)');
assert.strictEqual(hw.zugleich, true);
const O7 = T.tlImport(o7, T.tlExport(H7, [H7.story.find(s => s.name === 'Am Brunnen').id], { helfer: true }), { ersetzen: true }).Q;
const ow = O7.story.find(s => s.id === 'sA').szene.find(x => x.art === 'gehen');
assert.deepStrictEqual(ow.weg, way.weg, 'and comes back to the owner');
assert.strictEqual(ow.wer, 'pG');
console.log('teilen: ok');
