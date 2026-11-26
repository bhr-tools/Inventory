// The ? help: keys (from the key table) and the search syntax.

import { h } from '../dom.js';
import { openModal } from '/kit/js/overlay.js';
import { helpGroups } from '/kit/js/keymap.js';

const SYNTAX = [
  ['cond 100nf', 'words, typos forgiven (condesateur works)'],
  ['A-12', 'what is in a slot'],
  ['#electronic', 'a tag and its sub-tags (#mcu finds electronic/mcu)'],
  ['@A', 'only box A'],
  ['-smd', 'without “smd”'],
  ['is:out  is:tobuy', 'quantity 0, or on the shopping list'],
  ['is:empty', 'free slots of the configured boxes'],
  ['is:untagged  is:unplaced', 'items without tags, or without a slot'],
  ['makita  sn12345', 'gear by brand, reference or serial (from its start)'],
  ['type:watch', 'gear of one type (is:tool for type:tool)'],
  ['is:archived', 'archived gear (broken, lost, sold), hidden from the list'],
  ['is:warranty  has:file', 'still under warranty; with attachments'],
];


/** The ? help: the keys in force (the table of keys.js), then the search syntax. */
export function openHelp(keyTable) {
  const keys = (list) => h('span', { class: 'help-keys' }, list.map((k) => h('kbd', null, k)));
  const table = (rows) => rows.map(([code, text]) => h('div', { class: 'help-row' }, h('code', null, code), h('span', null, text)));
  openModal({
    title: 'Keyboard shortcuts',
    className: 'help',
    autofocus: false,
    body: [
      h('div', { class: 'help-grid' }, helpGroups(keyTable).map(({ group, rows }) => h('section', { class: 'help-group' },
        h('h3', { class: 'help-title' }, group),
        rows.map((row) => h('div', { class: 'help-row' }, h('span', null, row.label), keys(row.keys)))))),
      h('h3', { class: 'help-title' }, 'Search syntax'),
      h('div', { class: 'help-syntax' }, table(SYNTAX)),
    ],
  });
}
