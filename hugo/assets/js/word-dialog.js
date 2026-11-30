// Open the same bit picker from a word or a column heading.
(() => {
  const table = document.querySelector("main table");
  const dialog = document.querySelector(".word-dialog");
  if (!table || !dialog || typeof dialog.showModal !== "function") return;

  const headers = Array.from(table.querySelectorAll("thead .bit-head"));
  const buttons = Array.from(dialog.querySelectorAll(".bit-head"));
  const word = dialog.querySelector("#dialog-word");
  const binary = dialog.querySelector(".dialog-binary");
  const close = dialog.querySelector(".dialog-close");
  const rows = Array.from(table.querySelectorAll("tbody tr"));
  if (headers.length === 0 || rows.length === 0 || headers.length !== buttons.length) return;

  const rowBits = rows.map((row) =>
    Array.from(row.querySelectorAll(".bit"), (bit) => bit.textContent)
  );

  function setState(index, state) {
    const button = buttons[index];
    button.dataset.state = state;
    if (!button.disabled) {
      button.setAttribute("aria-label", "Bit " + button.dataset.value + ": " + state);
      button.setAttribute("aria-pressed", state === "1" ? "true" : "false");
    }
  }

  function showMatch() {
    const index = rowBits.findIndex((bits) =>
      buttons.every((button, i) => bits[i] === button.dataset.state)
    );
    if (index < 0) {
      word.textContent = "No matching word";
      binary.replaceChildren();
      return;
    }
    const row = rows[index];
    word.textContent = row.querySelector(".word-button").textContent;
    binary.replaceChildren(...Array.from(row.querySelector("td.bin").childNodes, (node) => node.cloneNode(true)));
  }

  table.addEventListener("click", (event) => {
    const header = event.target.closest("thead .bit-head");
    const wordButton = event.target.closest(".word-button");
    if (header && table.contains(header) && !header.disabled) {
      const index = headers.indexOf(header);
      if (index < 0) return;
      buttons.forEach((button, i) => {
        setState(i, button.disabled ? rowBits[0][i] : i === index ? "1" : "0");
      });
    } else if (wordButton && table.contains(wordButton)) {
      const index = rows.indexOf(wordButton.closest("tr"));
      if (index < 0) return;
      buttons.forEach((button, i) => setState(i, rowBits[index][i]));
    } else {
      return;
    }
    showMatch();
    dialog.showModal();
  });

  buttons.forEach((button, index) => {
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
