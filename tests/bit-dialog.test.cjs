const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');

const script = fs.readFileSync(path.join(__dirname, '../hugo/assets/js/bit-dialog.js'), 'utf8');

// Column 0 (value 2048) never changes, so it is disabled in the header and the dialog.
function makeButton(index) {
  return {
    disabled: index === 0,
    dataset: { value: String(2 ** (11 - index)) },
    setAttribute(name, value) { this[name] = value; },
    addEventListener(type, handler) { if (type === 'click') this.click = handler; },
  };
}

function setup() {
  const listeners = {};
  const words = ['w0', 'w1', 'w2', 'w3'];
  const rows = [0, 1, 2, 3].map((number, i) => {
    const text = number.toString(2).padStart(12, '0');
    const bits = Array.from(text, (textContent) => ({ textContent }));
    return {
      querySelectorAll(selector) { return selector === '.bit' ? bits : []; },
      querySelector(selector) {
        if (selector === '.word-button') return { textContent: words[i] };
        if (selector === 'td.bin') {
          return { childNodes: [{ cloneNode() { return { textContent: text }; } }] };
        }
      },
    };
  });
  const headers = Array.from({ length: 12 }, (_, index) => makeButton(index));
  const buttons = Array.from({ length: 12 }, (_, index) => makeButton(index));
  const word = { textContent: '' };
  const binary = { replaceChildren(...children) { this.children = children; } };
  const close = { addEventListener(type, handler) { listeners['close:' + type] = handler; } };
  const dialog = {
    open: false,
    querySelector(selector) {
      return { '#bit-dialog-word': word, '.dialog-binary': binary, '.dialog-close': close }[selector];
    },
    querySelectorAll(selector) { return selector === '.bit-head' ? buttons : []; },
    addEventListener(type, handler) { listeners['dialog:' + type] = handler; },
    showModal() { this.open = true; },
    close() { this.open = false; },
  };
  const table = {
    addEventListener(type, handler) { listeners['table:' + type] = handler; },
    contains(button) { return headers.includes(button); },
    querySelectorAll(selector) {
      if (selector === 'thead .bit-head') return headers;
      if (selector === 'tbody tr') return rows;
      return [];
    },
  };
  const document = {
    querySelector(selector) { return { 'main table': table, '.bit-dialog': dialog }[selector]; },
  };
  vm.runInNewContext(script, { document });

  function clickHeader(index) {
    listeners['table:click']({
      target: { closest(selector) { return selector === 'thead .bit-head' ? headers[index] : null; } },
    });
  }
  function visibleWord() { return word.textContent; }
  return { listeners, word, binary, dialog, buttons, clickHeader, visibleWord };
}

test('a header value opens the dialog with that bit one and the others zero', () => {
  const { word, binary, dialog, buttons, clickHeader } = setup();
  clickHeader(11);
  assert.equal(dialog.open, true);
  assert.equal(buttons[11].dataset.state, '1');
  assert.equal(buttons[11]['aria-label'], 'Bit 1: 1');
  assert.equal(buttons[10].dataset.state, '0');
  assert.equal(buttons[1].dataset.state, '0');
  assert.equal(word.textContent, 'w1');
  assert.equal(binary.children[0].textContent, '000000000001');
});

test('the shown word follows the chosen bits', () => {
  const { buttons, clickHeader, visibleWord } = setup();
  clickHeader(11);
  buttons[10].click();
  assert.equal(buttons[10].dataset.state, '1');
  assert.equal(visibleWord(), 'w3');
});

test('a bit toggles between zero and one, never any', () => {
  const { buttons, clickHeader, visibleWord } = setup();
  clickHeader(11);
  buttons[11].click();
  assert.equal(buttons[11].dataset.state, '0');
  assert.equal(buttons[11]['aria-label'], 'Bit 1: 0');
  assert.equal(visibleWord(), 'w0');
  buttons[11].click();
  assert.equal(buttons[11].dataset.state, '1');
  assert.equal(visibleWord(), 'w1');
});

test('opening from another header replaces the previous choices', () => {
  const { buttons, clickHeader, visibleWord } = setup();
  clickHeader(10);
  assert.equal(buttons[10].dataset.state, '1');
  assert.equal(visibleWord(), 'w2');
  clickHeader(11);
  assert.equal(buttons[10].dataset.state, '0');
  assert.equal(buttons[11].dataset.state, '1');
  assert.equal(visibleWord(), 'w1');
});

test('columns that never change cannot be chosen', () => {
  const { dialog, buttons, clickHeader } = setup();
  clickHeader(0);
  assert.equal(dialog.open, false);
  assert.equal(buttons[0].click, undefined);
});

test('closing the dialog hides it', () => {
  const { listeners, dialog, clickHeader } = setup();
  clickHeader(11);
  listeners['close:click']();
  assert.equal(dialog.open, false);
  clickHeader(11);
  listeners['dialog:click']({ target: dialog });
  assert.equal(dialog.open, false);
});

test('clicking inside the dialog does not close it', () => {
  const { listeners, dialog, clickHeader } = setup();
  clickHeader(11);
  listeners['dialog:click']({ target: {} });
  assert.equal(dialog.open, true);
});

test('clicking elsewhere in the table does not open the dialog', () => {
  const { listeners, dialog } = setup();
  listeners['table:click']({ target: { closest() { return null; } } });
  assert.equal(dialog.open, false);
});
