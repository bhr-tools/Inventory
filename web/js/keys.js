// Inventory's key table, run by the kit (keys.js): Escape, dialogs and
// fields first, then these bindings, for the result list. The ? help is
// built from it (views/help.js adds the search syntax).

import { initKeys as kitKeys } from '/kit/js/keys.js';
import { openHelp } from './views/help.js';
import { openTags } from './views/tags.js';

const VIEWS = ['parts', 'gear', 'shopping'];

export function initKeys(app) {
  const enter = () => {
    const row = app.cursorRow();
    if (row?.kind === 'empty') app.add({ slot: row.slot });
    else app.edit();
  };
  // Pairs are one line of the help, run by their hidden halves.
  const table = () => [
    { keys: ['/'], label: 'Search (from anywhere)', group: 'Search', run: () => app.focusSearch() },
    { keys: ['i'], hidden: true, run: () => app.focusSearch() },
    { keys: ['↓', '↑'], label: 'Move while typing (or Ctrl+J/K)', group: 'Search' },
    { keys: ['Enter'], label: 'Leave the search, keep the results', group: 'Search' },
    { keys: ['Esc'], label: 'Leave the search; again clears it', group: 'Search' },

    { keys: ['j', 'k'], label: 'Next / previous', group: 'Results' },
    { keys: ['j', 'ArrowDown'], hidden: true, run: () => app.moveCursor(1) },
    { keys: ['k', 'ArrowUp'], hidden: true, run: () => app.moveCursor(-1) },
    { keys: ['gg', 'G'], label: 'First / last', group: 'Results' },
    { keys: ['gg'], hidden: true, run: () => app.moveCursorTo(0) },
    { keys: ['G'], hidden: true, run: () => app.moveCursorTo(-1) },
    { keys: ['Enter', 'e'], label: 'Edit the item', group: 'Results', run: enter },
    { keys: [' '], label: 'Select (then act on the selection)', group: 'Results', run: () => app.toggleSelection() },
    { keys: ['a', 'q'], label: 'Add an item (the same form as edit)', group: 'Results', run: () => app.add() },
    { keys: ['+', '-'], label: 'One more / one less', group: 'Results' },
    { keys: ['+', '='], hidden: true, run: () => app.changeQuantity(app.cursorItem(), 1) },
    { keys: ['-'], hidden: true, run: () => app.changeQuantity(app.cursorItem(), -1) },
    { keys: ['x'], label: 'Type the quantity', group: 'Results', run: () => app.setQuantity() },
    { keys: ['f'], label: 'Attach files (or drop them on the details)', group: 'Results', run: () => app.pickFiles() },
    { keys: ['o'], label: 'Open the first file', group: 'Results', run: () => app.openFirstFile() },
    { keys: ['m'], label: 'Move, on the map of the box', group: 'Results', run: () => app.moveTargets() },
    { keys: ['s'], label: 'Swap: tap a used slot on the map', group: 'Results', run: () => app.swap() },
    { keys: ['t'], label: 'Add or remove tags', group: 'Results', run: () => app.tagTargets() },
    { keys: ['A'], label: 'Archive gear (broken, lost, sold), or restore it', group: 'Results', run: () => app.toggleArchive() },
    { keys: ['d'], label: 'Delete', group: 'Results', run: () => app.remove() },
    { keys: ['u'], label: 'Undo', group: 'Results', run: () => app.undo() },

    { digit: true, label: 'Parts / gear / to buy', group: 'Views', helpKeys: ['1', '2', '3'], run: (n) => VIEWS[n - 1] && app.setView(VIEWS[n - 1]) },
    { keys: ['b'], label: 'Boxes, as grids', group: 'Views', run: () => app.openGrid() },
    { keys: ['T'], label: 'Tags', group: 'Views', run: () => openTags(app) },
    { keys: ['?'], label: 'This help', group: 'Views', run: () => openHelp(table()) },
    { keys: ['Escape'], hidden: true, run: () => app.escape() },

    // Handled by the box grid dialog itself: listed for the help.
    { keys: ['h', 'j', 'k', 'l'], label: 'Move', group: 'Box grid' },
    { keys: ['[', ']'], label: 'Previous / next box', group: 'Box grid' },
    { keys: ['Enter'], label: 'Show the slot', group: 'Box grid' },
    { keys: ['a'], label: 'Add to the slot', group: 'Box grid' },
    { keys: ['s'], label: 'Swap: on the first slot, then the second', group: 'Box grid' },
    { keys: ['D'], label: 'Delete the box (only when empty)', group: 'Box grid' },
  ];
  app.keyTable = table;
  kitKeys({ table, onMode: () => app.renderStatus() });
}
