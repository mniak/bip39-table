const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');

const script = fs.readFileSync(path.join(__dirname, '../hugo/assets/js/word-dialog.js'), 'utf8');

function makeBitButton(index) {
  return {
    disabled: index === 0,
    dataset: { value: String(2 ** (11 - index)) },
    setAttribute(name, value) { this[name] = value; },
    addEventListener(type, handler) { if (type === 'click') this.click = handler; },
  };
}

function setup() {
  const listeners = {};
  const headers = Array.from({ length: 12 }, (_, i) => makeBitButton(i));
  const buttons = Array.from({ length: 12 }, (_, i) => makeBitButton(i));
  const words = ['abandon', 'あいこくしん', 'w2', 'w3'];
  const rows = words.map((textContent, number) => {
    const text = number.toString(2).padStart(12, '0');
    const bits = Array.from(text, (digit) => ({ textContent: digit }));
    const wordButton = { textContent };
    const row = {
      querySelectorAll(selector) { return selector === '.bit' ? bits : []; },
      querySelector(selector) {
        if (selector === '.word-button') return wordButton;
        if (selector === 'td.bin') {
          return { childNodes: [{ cloneNode() { return { textContent: text }; } }] };
        }
      },
    };
    wordButton.closest = (selector) => selector === 'tr' ? row : null;
    return row;
  });
  const word = { textContent: '' };
  const binary = { replaceChildren(...children) { this.children = children; } };
  const close = { addEventListener(type, handler) { listeners['close:' + type] = handler; } };
  const dialog = {
    open: false,
    querySelector(selector) {
      return { '#dialog-word': word, '.dialog-binary': binary, '.dialog-close': close }[selector];
    },
    querySelectorAll(selector) { return selector === '.bit-head' ? buttons : []; },
    addEventListener(type, handler) { listeners['dialog:' + type] = handler; },
    showModal() { this.open = true; },
    close() { this.open = false; },
  };
  const table = {
    addEventListener(type, handler) { listeners['table:' + type] = handler; },
    contains(element) {
      return headers.includes(element) || rows.some((row) => row.querySelector('.word-button') === element);
    },
    querySelectorAll(selector) {
      if (selector === 'thead .bit-head') return headers;
      if (selector === 'tbody tr') return rows;
      return [];
    },
  };
  const document = {
    querySelector(selector) { return { 'main table': table, '.word-dialog': dialog }[selector]; },
  };
  vm.runInNewContext(script, { document });

  function clickHeader(index) {
    listeners['table:click']({ target: {
      closest(selector) { return selector === 'thead .bit-head' ? headers[index] : null; },
    } });
  }
  function clickWord(index) {
    listeners['table:click']({ target: {
      closest(selector) { return selector === '.word-button' ? rows[index].querySelector(selector) : null; },
    } });
  }
  return { listeners, word, binary, dialog, buttons, clickHeader, clickWord };
}

test('a word opens the shared dialog with its bits and accessible states', () => {
  const { word, binary, dialog, buttons, clickWord } = setup();
  clickWord(3);
  assert.equal(dialog.open, true);
  assert.equal(word.textContent, 'w3');
  assert.equal(binary.children[0].textContent, '000000000011');
  assert.equal(buttons[10].dataset.state, '1');
  assert.equal(buttons[11].dataset.state, '1');
  assert.equal(buttons[9].dataset.state, '0');
  assert.equal(buttons[11]['aria-pressed'], 'true');
  assert.equal(buttons[9]['aria-pressed'], 'false');
  assert.equal(buttons[0].dataset.state, '0');
});

test('a header opens the same dialog with its bit one and the others zero', () => {
  const { word, binary, dialog, buttons, clickHeader } = setup();
  clickHeader(11);
  assert.equal(dialog.open, true);
  assert.equal(buttons[11].dataset.state, '1');
  assert.equal(buttons[11]['aria-label'], 'Bit 1: 1');
  assert.equal(buttons[10].dataset.state, '0');
  assert.equal(buttons[0].dataset.state, '0');
  assert.equal(word.textContent, 'あいこくしん');
  assert.equal(binary.children[0].textContent, '000000000001');
});

test('bits toggle and update the word after opening from a word', () => {
  const { word, buttons, clickWord } = setup();
  clickWord(3);
  buttons[10].click();
  assert.equal(buttons[10].dataset.state, '0');
  assert.equal(buttons[10]['aria-label'], 'Bit 2: 0');
  assert.equal(word.textContent, 'あいこくしん');
  buttons[10].click();
  assert.equal(buttons[10].dataset.state, '1');
  assert.equal(word.textContent, 'w3');
});

test('bits toggle and update the word after opening from a header', () => {
  const { word, buttons, clickHeader } = setup();
  clickHeader(11);
  buttons[10].click();
  assert.equal(word.textContent, 'w3');
  buttons[11].click();
  assert.equal(word.textContent, 'w2');
});

test('opening via either path replaces the previous selection', () => {
  const { listeners, word, buttons, clickWord, clickHeader } = setup();
  clickWord(3);
  listeners['close:click']();
  clickHeader(10);
  assert.equal(buttons[10].dataset.state, '1');
  assert.equal(buttons[11].dataset.state, '0');
  assert.equal(word.textContent, 'w2');
  listeners['close:click']();
  clickWord(1);
  assert.equal(buttons[10].dataset.state, '0');
  assert.equal(buttons[11].dataset.state, '1');
  assert.equal(word.textContent, 'あいこくしん');
});

test('fixed columns cannot be changed', () => {
  const { dialog, buttons, clickHeader } = setup();
  clickHeader(0);
  assert.equal(dialog.open, false);
  assert.equal(buttons[0].click, undefined);
});

test('reports a combination with no matching word', () => {
  const { word, binary, buttons, clickWord } = setup();
  clickWord(0);
  buttons[1].click();
  assert.equal(word.textContent, 'No matching word');
  assert.equal(binary.children.length, 0);
  buttons[1].click();
  assert.equal(word.textContent, 'abandon');
});

test('closing by button or backdrop works; clicking inside does not close', () => {
  const { listeners, dialog, clickWord, clickHeader } = setup();
  clickWord(0);
  listeners['dialog:click']({ target: {} });
  assert.equal(dialog.open, true);
  listeners['close:click']();
  assert.equal(dialog.open, false);
  clickHeader(11);
  listeners['dialog:click']({ target: dialog });
  assert.equal(dialog.open, false);
});

test('clicking elsewhere in the table does not open the dialog', () => {
  const { listeners, dialog } = setup();
  listeners['table:click']({ target: { closest() { return null; } } });
  assert.equal(dialog.open, false);
});
