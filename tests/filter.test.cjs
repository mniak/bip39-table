const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const script = fs.readFileSync(path.join(__dirname, '../hugo/assets/js/filter.js'), 'utf8');

function setup() {
  const rows = [0, 1, 2, 2047].map((number) => ({
    hidden: false,
    querySelectorAll() {
      return Array.from(number.toString(2).padStart(12, '0'), (textContent) => ({ textContent }));
    },
  }));
  const buttons = Array.from({ length: 12 }, (_, index) => ({
    disabled: index === 0,
    dataset: { state: 'undefined', value: String(2 ** (11 - index)) },
    setAttribute(name, value) { this[name] = value; },
    addEventListener(type, handler) { if (type === 'click') this.click = handler; },
  }));
  const document = {
    querySelectorAll(selector) { return selector === '.bit-head' ? buttons : rows; },
  };
  vm.runInNewContext(script, { document });
  return { rows, buttons, visible: () => rows.map((row) => !row.hidden) };
}

test('filters cycle through one, zero and any', () => {
  const { buttons, visible } = setup();
  assert.equal(buttons[0].click, undefined);
  buttons[11].click();
  assert.equal(buttons[11]['aria-label'], 'Bit 1 filter: 1');
  assert.deepEqual(visible(), [false, true, false, true]);
  buttons[11].click();
  assert.deepEqual(visible(), [true, false, true, false]);
  buttons[11].click();
  assert.deepEqual(visible(), [true, true, true, true]);
});

test('multiple filters combine', () => {
  const { buttons, visible } = setup();
  buttons[10].click();
  buttons[11].click();
  assert.deepEqual(visible(), [false, false, false, true]);
});
