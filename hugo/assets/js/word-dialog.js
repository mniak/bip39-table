// Show an enlarged copy of a word and its binary digits.
(() => {
  const table = document.querySelector("main table");
  const dialog = document.querySelector(".word-dialog");
  if (!table || !dialog || typeof dialog.showModal !== "function") return;

  const word = dialog.querySelector("#dialog-word");
  const binary = dialog.querySelector(".dialog-binary");
  const close = dialog.querySelector(".dialog-close");

  table.addEventListener("click", (event) => {
    const button = event.target.closest(".word-button");
    if (!button || !table.contains(button)) return;

    const row = button.closest("tr");
    const bits = row.querySelector("td.bin");
    word.textContent = button.textContent;
    binary.replaceChildren(...Array.from(bits.childNodes, (node) => node.cloneNode(true)));
    dialog.showModal();
  });

  close.addEventListener("click", () => dialog.close());
  dialog.addEventListener("click", (event) => {
    if (event.target === dialog) dialog.close();
  });
})();
