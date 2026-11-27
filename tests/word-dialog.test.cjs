const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');

const script = fs.readFileSync(path.join(__dirname, '../hugo/assets/js/word-dialog.js'), 'utf8');

function setup() {
  const listeners = {};
  const word = { textContent: '' };
  const binary = { replaceChildren(...children) { this.children = children; } };
  const close = { addEventListener(type, handler) { listeners['close:' + type] = handler; } };
  const dialog = {
    open: false,
    querySelector(selector) {
      return { '#dialog-word': word, '.dialog-binary': binary, '.dialog-close': close }[selector];
    },
    addEventListener(type, handler) { listeners['dialog:' + type] = handler; },
    showModal() { this.open = true; },
    close() { this.open = false; },
  };
  const table = {
    addEventListener(type, handler) { listeners['table:' + type] = handler; },
    contains(button) { return button.inTable; },
  };
  const document = {
    querySelector(selector) { return { 'main table': table, '.word-dialog': dialog }[selector]; },
  };
  vm.runInNewContext(script, { document });
  function clickWord(text, bits) {
    const node = { cloneNode() { return { textContent: bits }; } };
    const row = { querySelector() { return { childNodes: [node] }; } };
    const button = { inTable: true, textContent: text, closest() { return row; } };
    listeners['table:click']({ target: { closest() { return button; } } });
  }
  return { listeners, word, binary, dialog, clickWord };
}

test('opens with the chosen word and a copy of its bits', () => {
  const { word, binary, dialog, clickWord } = setup();
  clickWord('abandon', '0000 0000 0000');
  assert.equal(dialog.open, true);
  assert.equal(word.textContent, 'abandon');
  assert.equal(binary.children[0].textContent, '0000 0000 0000');
});

test('preserves words from other languages', () => {
  const { word, clickWord } = setup();
  clickWord('あいこくしん', '0000 0000 0000');
  assert.equal(word.textContent, 'あいこくしん');
});

test('closing and opening another word replaces the content', () => {
  const { listeners, word, binary, dialog, clickWord } = setup();
  clickWord('abandon', '0000 0000 0000');
  listeners['close:click']();
  assert.equal(dialog.open, false);
  clickWord('zoo', '0111 1111 1111');
  assert.equal(word.textContent, 'zoo');
  assert.equal(binary.children[0].textContent, '0111 1111 1111');
  listeners['dialog:click']({ target: dialog });
  assert.equal(dialog.open, false);
});

test('clicking inside the dialog does not close it', () => {
  const { listeners, dialog, clickWord } = setup();
  clickWord('abandon', '0000 0000 0000');
  listeners['dialog:click']({ target: {} });
  assert.equal(dialog.open, true);
});

test('clicking elsewhere in the table does not open the dialog', () => {
  const { listeners, dialog } = setup();
  listeners['table:click']({ target: { closest() { return null; } } });
  assert.equal(dialog.open, false);
});
