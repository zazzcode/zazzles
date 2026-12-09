// Stable in-place sorting and accessible sort state adapted from scan/internal/report/report-sort.js.
(() => {
  for (const table of document.querySelectorAll('[data-sortable]')) {
    const rows = Array.from(table.tBodies, (group, index) => {
      const row = group.querySelector('.library-row');
      const detail = group.querySelector('.library-details');
      const toggle = row.querySelector('.details-toggle');
      const flip = () => {
        detail.open = !detail.open;
        toggle.setAttribute('aria-expanded', String(detail.open));
      };
      toggle.addEventListener('click', flip);
      toggle.hidden = false;
      row.addEventListener('click', (event) => {
        if (event.defaultPrevented || event.target.closest('a, button, input, select, textarea, label')) return;
        const selection = window.getSelection();
        if (selection && !selection.isCollapsed && selection.getRangeAt(0).intersectsNode(row)) return;
        flip();
      });
      return {group, element: row, index};
    });
    table.classList.add('row-toggle');
    const buttons = Array.from(table.querySelectorAll('[data-sort]'));
    let column = 'severity';
    let descending = true;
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
        for (const row of rows) table.append(row.group);
        // The collapsed remainder stays the rows beyond the cap in the new order.
        const cap = Number(table.dataset.cap || rows.length);
        rows.forEach((row, i) => row.group.classList.toggle('more', i >= cap));
        for (const control of buttons) {
          const active = control === button;
          control.closest('th').setAttribute('aria-sort', active ? (descending ? 'descending' : 'ascending') : 'none');
          control.querySelector('span').textContent = active ? (descending ? ' ↓' : ' ↑') : ' ↕';
        }
      });
    }
  }
  // Filters for the action tables: scope, action class and text, read from the rows' data- attributes.
  const filters = document.querySelector('[data-filters]');
  if (filters) {
    const scope = filters.querySelector('[data-filter="scope"]');
    const action = filters.querySelector('[data-filter="class"]');
    const words = filters.querySelector('[data-filter="text"]');
    const apply = () => {
      const needle = words.value.trim().toLowerCase();
      // A filter shows its matches among the collapsed rows too.
      if (scope.value || action.value || needle) {
        for (const toggle of document.querySelectorAll('[id^="actions-"].more-toggle')) toggle.checked = true;
      }
      for (const row of document.querySelectorAll('[data-actions] tbody[data-id]')) {
        const shown = (!scope.value || row.dataset.scope === scope.value) &&
          (!action.value || row.dataset.class === action.value) &&
          (!needle || (row.dataset.id + ' ' + (row.dataset.flags || '')).toLowerCase().includes(needle));
        row.hidden = !shown;
      }
    };
    for (const control of [scope, action, words]) control.addEventListener('input', apply);
  }
  for (const table of document.querySelectorAll('[data-maintenance]')) {
    const button = table.querySelector('[data-release-age]');
    const body = table.tBodies[0];
    let descending = false;
    button.disabled = false;
    button.addEventListener('click', () => {
      descending = !descending;
      const rows = Array.from(body.rows);
      rows.sort((a, b) => {
        const x = a.dataset.age;
        const y = b.dataset.age;
        if (x === '' || y === '') return Number(x === '') - Number(y === '');
        return (Number(x) - Number(y)) * (descending ? -1 : 1);
      });
      body.append(...rows);
      button.closest('th').setAttribute('aria-sort', descending ? 'descending' : 'ascending');
      button.querySelector('span').textContent = descending ? '↓' : '↑';
    });
  }
})();
