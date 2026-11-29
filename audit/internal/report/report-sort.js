// Stable in-place sorting and accessible sort state adapted from scan/internal/report/report-sort.js.
(() => {
  for (const table of document.querySelectorAll('[data-sortable]')) {
    const body = table.tBodies[0];
    const rows = Array.from(body.rows).map((element, index) => ({element, index}));
    const buttons = Array.from(table.querySelectorAll('[data-sort]'));
    let column = '';
    let descending = false;
    for (const button of buttons) {
      button.disabled = false;
      button.addEventListener('click', () => {
        const next = button.dataset.sort;
        descending = next === column ? !descending : next === 'severity';
        column = next;
        rows.sort((a, b) => {
          const x = a.element.dataset[column];
          const y = b.element.dataset[column];
          const diff = column === 'severity' ? Number(x) - Number(y) : (x < y ? -1 : x > y ? 1 : 0);
          return diff * (descending ? -1 : 1) || a.index - b.index;
        });
        for (const row of rows) body.append(row.element);
        for (const control of buttons) {
          const active = control === button;
          control.closest('th').setAttribute('aria-sort', active ? (descending ? 'descending' : 'ascending') : 'none');
          control.querySelector('span').textContent = active ? (descending ? ' ↓' : ' ↑') : ' ↕';
        }
      });
    }
  }
})();
