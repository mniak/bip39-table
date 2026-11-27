// Click a bit value in the table header to open a dialog with one word. The
// clicked bit becomes 1 and every other bit becomes 0. In the dialog each bit
// toggles between 0 and 1, and the word shown is the first one in the list whose
// bits match all of them.
(() => {
  const table = document.querySelector("main table");
  const dialog = document.querySelector(".bit-dialog");
  if (!table || !dialog || typeof dialog.showModal !== "function") return;

  const headers = Array.from(table.querySelectorAll("thead .bit-head"));
  const buttons = Array.from(dialog.querySelectorAll(".bit-head"));
  const word = dialog.querySelector("#bit-dialog-word");
  const binary = dialog.querySelector(".dialog-binary");
  const close = dialog.querySelector(".dialog-close");
  const rows = Array.from(table.querySelectorAll("tbody tr"));
  if (headers.length === 0 || rows.length === 0) return;

  // Bits and words of each row, in the same order as the picker buttons.
  const rowBits = rows.map((row) =>
    Array.from(row.querySelectorAll(".bit"), (bit) => bit.textContent)
  );
  const words = rows.map((row) => row.querySelector(".word-button").textContent);

  // Sets a column to "0" or "1". Columns that never change are never set.
  function setState(index, state) {
    const button = buttons[index];
    button.dataset.state = state;
    button.setAttribute("aria-label", "Bit " + button.dataset.value + ": " + state);
  }

  // Position of the first row whose bits match every column, or -1.
  function firstMatch() {
    for (let i = 0; i < rows.length; i++) {
      const matches = buttons.every(
        (button, index) => button.disabled || rowBits[i][index] === button.dataset.state
      );
      if (matches) return i;
    }
    return -1;
  }

  function showMatch() {
    const i = firstMatch();
    if (i < 0) {
      word.textContent = "";
      binary.replaceChildren();
      return;
    }
    word.textContent = words[i];
    const bits = rows[i].querySelector("td.bin");
    binary.replaceChildren(...Array.from(bits.childNodes, (node) => node.cloneNode(true)));
  }

  table.addEventListener("click", (event) => {
    const header = event.target.closest("thead .bit-head");
    if (!header || !table.contains(header) || header.disabled) return;

    const index = headers.indexOf(header);
    if (index < 0) return;

    buttons.forEach((button, i) => {
      if (!button.disabled) setState(i, i === index ? "1" : "0");
    });
    showMatch();
    dialog.showModal();
  });

  buttons.forEach((button, index) => {
    // Columns whose digit never changes cannot be toggled.
    if (button.disabled) return;

    button.addEventListener("click", () => {
      setState(index, button.dataset.state === "1" ? "0" : "1");
      showMatch();
    });
  });

  close.addEventListener("click", () => dialog.close());
  dialog.addEventListener("click", (event) => {
    if (event.target === dialog) dialog.close();
  });
})();
