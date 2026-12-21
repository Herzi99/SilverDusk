// Tests of the translation helpers (uebersetzen.js): node builder/uebersetzen_test.js
'use strict';
const assert = require('assert');
const U = require(require('path').join(__dirname, 'uebersetzen.js'));

// ---- language slots ----
// a German line comes into an English project; it has an English translation
const a = { text: 'Hallo!', tr: { text: { en: 'Hello!', '@en': U.ueHash('Hallo!'), fr: 'Salut !', '@fr': U.ueHash('Hallo!') } } };
assert.strictEqual(U.ueSlot(a, 'text', 'de', 'en'), 'getauscht');
assert.strictEqual(a.text, 'Hello!');
assert.strictEqual(a.tr.text.de, 'Hallo!');
assert.strictEqual(a.tr.text.en, undefined);
assert.strictEqual(a.tr.text['@de'], U.ueHash('Hello!'));
assert.strictEqual(a.tr.text['@fr'], U.ueHash('Hello!'), 'translations of the same line stay fresh');
// without one it waits for a translation
const b = { text: 'Geh nicht nach Norden.' };
assert.strictEqual(U.ueSlot(b, 'text', 'de', 'en'), 'offen');
assert.deepStrictEqual(b.trOffen, { text: 'de' });
assert.strictEqual(b.tr.text.de, 'Geh nicht nach Norden.');
// an outdated translation does not count
const c = { text: 'Neu', tr: { text: { en: 'Old', '@en': U.ueHash('Alt') } } };
assert.strictEqual(U.ueSlot(c, 'text', 'de', 'en'), 'offen');
assert.strictEqual(U.ueSlot({ text: 'x' }, 'text', 'de', 'de'), '');
const sc = { szene: [{ art: 'sagen', text: 'Eins' }, { art: 'sagen', text: 'Zwei', tr: { text: { en: 'Two', '@en': U.ueHash('Zwei') } } }, { art: 'warten' }] };
assert.deepStrictEqual(U.ueSlots(sc, 'de', 'en'), { getauscht: 1, offen: 1 });
// a walk along a way has no text: its points stay as they are
const sw = { szene: [{ art: 'gehen', wer: 'x', x: 3, z: 2, weg: [[1, 0], [2, 2]] }, { art: 'sagen', text: 'Hier' }] };
assert.deepStrictEqual(U.ueSlots(sw, 'de', 'en'), { getauscht: 0, offen: 1 });
assert.deepStrictEqual(sw.szene[0], { art: 'gehen', wer: 'x', x: 3, z: 2, weg: [[1, 0], [2, 2]] });

// ---- jobs and applying ----
const items = [{ acc: U.ueAcc(b, 'text'), label: 'b' }, { acc: U.ueAcc(a, 'text'), label: 'a' }];
const jobs = U.ueJobs(items, 'en', ['de', 'en', 'fr', 'it', 'es']);
assert.deepStrictEqual(jobs.map(j => [j.from, j.to]), [['de', ['en', 'fr', 'it', 'es']], ['en', ['it', 'es']]]);
U.ueApply(items[0].acc, 'en', "Don't go north.", 'en');
assert.strictEqual(b.text, "Don't go north.");
assert.strictEqual(b.trOffen, undefined);
assert.strictEqual(b.tr.text['@de'], U.ueHash("Don't go north."), 'the original is a fresh translation of the new text');
U.ueApply(items[0].acc, 'fr', "N'allez pas au nord.", 'en');
assert.strictEqual(b.tr.text['@fr'], U.ueHash("Don't go north."));
assert.deepStrictEqual(b.trAuto, { text: ['en', 'fr'] });
assert(U.ueIsAuto(items[0].acc, 'fr'));
U.ueUnmark(items[0].acc, 'fr', 'en');
assert.deepStrictEqual(b.trAuto, { text: ['en'] });
assert.deepStrictEqual(U.ueJobs(items, 'en', ['de', 'en', 'fr']), [], 'only what is still missing');

// ---- codes and terms are protected ----
const gloss = [{ namen: { de: 'Heiltrank', en: 'Herb', fr: 'Herbe' } }, { namen: { de: 'Kalay', en: 'Kalay' } }, { namen: { de: 'Psynergie', en: 'Psynergy', fr: 'Psynergie' } }, { namen: { de: 'id', en: 'id' } }];
const src = '{F015}5Nimm den Heiltrank, {F01C}¯!\nIn Kalay gibt es Heiltranke & mehr.';
const p = U.ueProtect(src, 'de', 'en', gloss, 'tags');
assert.strictEqual(p.text, '<x id="0"/>Nimm den <x id="1"/>, <x id="2"/>! In <x id="3"/> gibt es Heiltranke &amp; mehr.');
assert.deepStrictEqual(p.slots.map(s => s.orig), ['{F015}5', 'Herb', '{F01C}¯', 'Kalay']);
// an engine answers with reordered, rewritten tags
const r = U.ueRestore('<x id="0"/>Take the <x id="1"></x>, <x id=\'2\' />! There are herbs &amp; more in <x id="3"/>.', p, 'tags');
assert.strictEqual(r.text, '{F015}5Take the Herb, {F01C}¯! There are\nherbs & more in Kalay.');
assert.throws(() => U.ueRestore('<x id="0"/>Take the herb!', p, 'tags'), /Platzhalter/);
assert.throws(() => U.ueRestore('<x id="0"/><x id="0"/><x id="1"/><x id="2"/><x id="3"/>', p, 'tags'), /Platzhalter/);
// a language model gets the codes as ⟦k⟧ and the terms as a list
const q = U.ueProtect('{F01C}¯, nutze deine Psynergie!', 'de', 'fr', gloss, 'llm');
assert.strictEqual(q.text, '⟦0⟧, nutze deine Psynergie!');
assert.deepStrictEqual(q.terms, [{ von: 'Psynergie', nach: 'Psynergie' }]);
assert(U.uePrompt('de', 'fr', q.terms, { sprecher: 'Karis', profil: 'knapp' }).includes('"Psynergie" → "Psynergie"'));
const q2 = U.ueRestore('"⟦0⟧, utilise ta Psynergie !"', q, 'llm');
assert.strictEqual(q2.text, '{F01C}¯, utilise ta Psynergie !');
assert.deepStrictEqual(q2.fehlt, []);
assert.deepStrictEqual(U.ueRestore('⟦0⟧, utilise ton pouvoir !', q, 'llm').fehlt, ['Psynergie'], 'a missing term is named');
assert.throws(() => U.ueRestore('Utilise ta Psynergie !', q, 'llm'));
// line width: a name code counts 8
assert.strictEqual(U.ueWidth('{F01C}¯ ab'), 11);
assert.strictEqual(U.ueWrap('aaaa bbbb cccc', 9), 'aaaa bbbb\ncccc');

// ---- glossary entries a package needs ----
const Q = { glossar: [{ id: 'g1', de: 'Sonnenstein', en: 'Sunstone' }, { id: 'g2', de: 'Mondtor', en: 'Moon Gate' }] };
assert.deepStrictEqual(U.ueGlossUsed(Q, sc).map(e => e.id), []);
assert.deepStrictEqual(U.ueGlossUsed(Q, [{ text: 'Der Sonnenstein glüht.' }]).map(e => e.id), ['g1']);
const Q2 = { glossar: [{ id: 'x', de: 'Mondtor', en: 'Moongate' }] };
assert.strictEqual(U.ueGlossMerge(Q2, Q.glossar), 1, 'a term the project has under another id stays the project\'s');
console.log('uebersetzen: ok');
