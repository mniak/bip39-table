// Click a bit value in the header to cycle its filter:
// undefined -> 1 -> 0 -> undefined. A row stays visible only if it matches
// every active filter.
(() => {
  const buttons = Array.from(document.querySelectorAll(".bit-head"));
  const rows = Array.from(document.querySelectorAll("tbody tr"));
  if (buttons.length === 0 || rows.length === 0) return;

  // Bits of each row, in the same order as the header buttons.
  const rowBits = rows.map((row) =>
    Array.from(row.querySelectorAll(".bit"), (bit) => bit.textContent)
  );

  const states = ["undefined", "1", "0"];
  const filters = new Map(); // bit index -> "0" | "1"

  function setLabel(button, state) {
    const value = button.dataset.value;
    button.setAttribute(
      "aria-label",
      "Bit " + value + " filter: " + (state === "undefined" ? "any" : state)
    );
  }

  function applyFilters() {
    for (let i = 0; i < rows.length; i++) {
      let visible = true;
      for (const [index, wanted] of filters) {
        if (rowBits[i][index] !== wanted) {
          visible = false;
          break;
        }
      }
      rows[i].hidden = !visible;
    }
  }

  buttons.forEach((button, index) => {
    // Columns whose digit never changes have no options to filter.
    if (button.disabled) return;

    setLabel(button, "undefined");

    button.addEventListener("click", () => {
      const current = button.dataset.state || "undefined";
      const next = states[(states.indexOf(current) + 1) % states.length];

      button.dataset.state = next;
      setLabel(button, next);

      if (next === "undefined") {
        filters.delete(index);
      } else {
        filters.set(index, next);
      }

      applyFilters();
    });
  });
})();
