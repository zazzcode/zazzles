(() => {
  const protectedFilter = document.getElementById('hide-protected');
  const applicabilityFilter = document.getElementById('show-not-applicable');
  const filterStatus = document.getElementById('filter-status');
  // One filter pass over every record, then over what holds records: an
  // origin group line on a card or settings row, a reason and repair, and a
  // problem block, each hidden when the filters hide all its records, then
  // every row of the three parts. A row stays when it has an open result, a
  // gap, a problem shown elsewhere, a link to settings, or a result the
  // filters show.
  const recordWords = (n) => (n === 1 ? '1 record' : `${n} records`);
  const applyFilters = () => {
    const hideProtected = protectedFilter.checked;
    const showNotApplicable = applicabilityFilter?.checked ?? false;
    for (const item of document.querySelectorAll('article.finding')) {
      item.hidden = (hideProtected && item.dataset.recordType === 'protection')
        || (!showNotApplicable && item.dataset.recordStatus === 'not_applicable');
    }
    for (const group of document.querySelectorAll('.evgroup')) {
      const records = group.querySelectorAll('article.finding');
      const shown = Array.from(records).filter((record) => !record.hidden).length;
      group.hidden = shown === 0;
      const count = group.querySelector('[data-group-count]');
      if (count) count.textContent = shown === records.length ? recordWords(records.length) : `${shown} of ${recordWords(records.length)} shown`;
    }
    for (const block of document.querySelectorAll('.reason, section.problem')) {
      block.hidden = !Array.from(block.querySelectorAll('article.finding')).some((record) => !record.hidden);
    }
    // A group is counted once: the lines of one origin group under two
    // reasons share their data-group-unit value, and a group stays shown
    // while one of its lines is.
    const units = new Set();
    const shownUnits = new Set();
    for (const unit of document.querySelectorAll('[data-group-unit]')) {
      const key = unit.dataset.groupUnit || unit;
      units.add(key);
      if (!unit.hidden) shownUnits.add(key);
    }
    const shown = shownUnits.size;
    const total = units.size;
    for (const label of document.querySelectorAll('[data-applicability-only]')) {
      label.hidden = !showNotApplicable;
    }
    for (const row of document.querySelectorAll('[data-filter-row]')) {
      const { findings, review, protected: protectedCount, notApplicable, gaps, elsewhere } = row.dataset;
      const hasFilterableResults = Number(protectedCount) > 0 || Number(notApplicable) > 0;
      const showsOptionalResults = (!hideProtected && Number(protectedCount) > 0)
        || (showNotApplicable && Number(notApplicable) > 0);
      row.hidden = hasFilterableResults && !showsOptionalResults
        && Number(findings) === 0 && Number(review) === 0 && Number(gaps) === 0 && Number(elsewhere) === 0
        && !row.querySelector('.setting-links, .page-note');
    }
    const hidden = [];
    if (hideProtected) hidden.push('Protected');
    if (applicabilityFilter && !showNotApplicable) hidden.push('Not Applicable');
    const focusNote = hideProtected && !showNotApplicable ? 'Showing open Findings and Review items. ' : '';
    filterStatus.textContent = `Showing ${shown} of ${total} displayed groups.`
      + (hidden.length ? ` ${focusNote}${hidden.join(' and ')} results are hidden. Whole-report totals include hidden results.` : '');
  };
  for (const filter of [protectedFilter, applicabilityFilter]) {
    if (!filter) continue;
    filter.disabled = false;
    filter.addEventListener('change', applyFilters);
  }
  applyFilters();
  // Navigation: a link click and the hash change it causes reveal the target
  // once. Only the target's own ancestors open; an old anchor before an item
  // leads to that item; a caller line shows through CSS (:has(:target)).
  const reveal = (id) => {
    if (!id.startsWith('review-')) return;
    let target = document.getElementById(id);
    if (!target) return;
    if (target.classList.contains('alias')) {
      let next = target.nextElementSibling;
      while (next?.classList.contains('alias')) next = next.nextElementSibling;
      if (next) target = next;
    }
    // A target inside a hidden group, reason or problem leads to its first
    // record: the filter that hides that record is turned off.
    const holder = target.closest('[hidden]');
    const item = target.closest('article.finding') ?? (holder ? target.querySelector('article.finding') ?? holder.querySelector('article.finding') : null);
    if (item?.hidden && item.dataset.recordType === 'protection') protectedFilter.checked = false;
    if (item?.hidden && item.dataset.recordStatus === 'not_applicable' && applicabilityFilter) applicabilityFilter.checked = true;
    const row = target.closest('[data-filter-row]');
    if (item?.hidden || holder) applyFilters();
    for (let node = target; node; node = node.parentElement) {
      if (node.hidden) node.hidden = false;
    }
    for (let node = target; node; node = node.parentElement) {
      if (node.tagName === 'DETAILS') node.open = true;
    }
    const focus = target.tagName === 'DETAILS' ? target.querySelector('summary') : target;
    focus?.focus({ preventScroll: true });
    target.scrollIntoView({ block: 'nearest' });
  };
  let last = '';
  let lastAt = 0;
  const schedule = (id) => {
    const now = Date.now();
    if (id === last && now - lastAt < 500) return;
    last = id;
    lastAt = now;
    setTimeout(() => reveal(id), 0);
  };
  document.addEventListener('click', (event) => {
    const link = event.target.closest?.('a[data-review-link]');
    if (link) schedule(link.hash.slice(1));
  });
  window.addEventListener('hashchange', () => schedule(window.location.hash.slice(1)));
  reveal(window.location.hash.slice(1));
  // Sorting: each table header sorts its own rows. Entry tables start by
  // Findings, Review, Protected, then Shown elsewhere; the shared code part
  // starts in repair order, and its count button puts the worst first.
  const compare = (a, b) => a < b ? -1 : a > b ? 1 : 0;
  const number = (row, key) => Number(row.element.dataset[key] ?? 0);
  for (const header of document.querySelectorAll('[data-sort-for]')) {
    const container = document.getElementById(header.dataset.sortFor);
    const status = document.getElementById(header.dataset.sortStatus);
    const buttons = Array.from(header.querySelectorAll('[data-sort]'));
    if (!container || !status) continue;
    const shared = container.dataset.sortTable === 'shared';
    const rows = Array.from(container.querySelectorAll(':scope > [data-filter-row]')).map((element, index) => {
      const path = document.getElementById(element.dataset.pathRef)?.textContent ?? element.dataset.path ?? element.dataset.label ?? '';
      return { element, index, path };
    });
    let column = shared ? '' : 'findings';
    let direction = 'desc';
    const pathOrder = (a, b, order) => {
      if (Boolean(a.path) !== Boolean(b.path)) return a.path ? -1 : 1;
      return compare(a.path, b.path) * order || compare(a.element.dataset.method ?? '', b.element.dataset.method ?? '') || a.index - b.index;
    };
    const counts = (a, b, order) => ['findings', 'review', 'protected'].reduce((result, key) => result || (number(a, key) - number(b, key)) * order, 0);
    const orders = {
      findings: (a, b, order) => shared
        ? (number(a, 'worst') - number(b, 'worst')) * -order || counts(a, b, order) || a.index - b.index
        : counts(a, b, order) || number(b, 'elsewhere') - number(a, 'elsewhere') || pathOrder(a, b, 1),
      elsewhere: (a, b, order) => (number(a, 'elsewhere') - number(b, 'elsewhere')) * order || counts(a, b, -1) || pathOrder(a, b, 1),
      behind: (a, b, order) => (number(a, 'behind') - number(b, 'behind')) * order || a.index - b.index,
      path: (a, b, order) => pathOrder(a, b, order),
      label: (a, b, order) => pathOrder(a, b, order),
    };
    const words = {
      findings: () => shared
        ? `Sorted by the worst result ${direction === 'desc' ? 'first' : 'last'}, then Findings, Review and Protected.`
        : `Sorted by Findings, then Review, then Protected (${direction === 'desc' ? 'highest' : 'lowest'} first), then Shown elsewhere, then entry label A–Z and method.`,
      elsewhere: () => `Sorted by Shown elsewhere (${direction === 'desc' ? 'highest' : 'lowest'} first), then Findings, Review and Protected.`,
      behind: () => `Sorted by entries behind it (${direction === 'desc' ? 'most' : 'fewest'} first).`,
      path: () => `Sorted by entry label ${direction === 'asc' ? 'A–Z' : 'Z–A'}, then method; unresolved entries last.`,
      label: () => `Sorted by place ${direction === 'asc' ? 'A–Z' : 'Z–A'}.`,
    };
    for (const button of buttons) {
      button.disabled = false;
      button.addEventListener('click', () => {
        const next = button.dataset.sort;
        const descending = next === 'findings' || next === 'elsewhere' || next === 'behind';
        direction = next === column ? (direction === 'asc' ? 'desc' : 'asc') : (descending ? 'desc' : 'asc');
        column = next;
        const order = direction === 'asc' ? 1 : -1;
        rows.sort((a, b) => orders[column](a, b, order));
        for (const row of rows) container.appendChild(row.element);
        for (const control of buttons) {
          const active = control.dataset.sort === column;
          control.setAttribute('aria-pressed', String(active));
          control.querySelector('.sort-direction').textContent = active ? (direction === 'asc' ? ' ↑' : ' ↓') : ' ↕';
        }
        status.textContent = words[column]();
      });
    }
  }
})();
