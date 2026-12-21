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
console.log('teilen: ok');
