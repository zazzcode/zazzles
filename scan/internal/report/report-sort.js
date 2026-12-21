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
  // The route filter: "View N routes" on a card limits one entry table to
  // the entries whose affected-by list holds the card's rank. It is one more
  // condition of the same pass, so the two filters never undo each other.
  let route = null;
  const routeHides = (row) => route !== null && row.parentElement?.id === route.table
    && !(row.dataset.affectedBy ?? '').split(' ').includes(route.rank);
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
      const { vulnerable, exposed, poorPractice, review, protected: protectedCount, notApplicable, gaps, elsewhere } = row.dataset;
      const hasFilterableResults = Number(protectedCount) > 0 || Number(notApplicable) > 0;
      const showsOptionalResults = (!hideProtected && Number(protectedCount) > 0)
        || (showNotApplicable && Number(notApplicable) > 0);
      row.hidden = routeHides(row) || (hasFilterableResults && !showsOptionalResults
        && [vulnerable, exposed, poorPractice, review, gaps, elsewhere].every((count) => Number(count) === 0)
        && !row.querySelector('.setting-links, .page-note'));
    }
    if (route) showRoute();
    const hidden = [];
    if (hideProtected) hidden.push('Protected');
    if (applicabilityFilter && !showNotApplicable) hidden.push('Not applicable');
    const focusNote = hideProtected && !showNotApplicable ? 'Showing open Vulnerable, Exposed, Poor practice and Review items. ' : '';
    filterStatus.textContent = `Showing ${shown} of ${total} displayed groups.`
      + (hidden.length ? ` ${focusNote}${hidden.join(' and ')} results are hidden. Whole-report totals include hidden results.` : '');
  };
  // The bar above the filtered table names the card, its problems, how many
  // of the table's rows show and how many the card affects.
  const showRoute = () => {
    const rows = document.getElementById(route.table)?.querySelectorAll(':scope > [data-filter-row]') ?? [];
    const linked = Array.from(rows).filter((row) => !routeHides(row));
    const shown = linked.filter((row) => !row.hidden).length;
    const unit = route.bar.dataset.filterUnit;
    route.bar.querySelector('.route-filter-place').textContent = route.place;
    route.bar.querySelector('.route-filter-detail').textContent = route.detail;
    route.bar.querySelector('.route-filter-count').textContent = `${shown} of ${rows.length} ${unit}` + (shown === linked.length ? '' : ` · ${linked.length} linked`);
    route.bar.querySelector('.route-filter-return').href = `#${route.back}`;
    route.bar.querySelector('.route-filter-empty').hidden = shown > 0;
    clearBar();
  };
  // The bar stays in view above its table while the page scrolls, alone or
  // with the table head. The page keeps that height clear, so a row that
  // takes focus or is scrolled to does not end under it.
  const clearBar = () => {
    const height = route ? route.bar.closest('.table-top')?.offsetHeight || route.bar.offsetHeight : 0;
    document.documentElement.style.scrollPaddingTop = height ? `${height + 8}px` : '';
  };
  window.addEventListener('resize', clearBar);
  const setRoute = (next) => {
    if (route) route.bar.hidden = true;
    route = next;
    if (route) route.bar.hidden = false;
    applyFilters();
    clearBar();
  };
  for (const bar of document.querySelectorAll('.route-filter')) {
    bar.querySelector('.route-filter-clear')?.addEventListener('click', () => {
      const heading = route && document.getElementById(route.bar.dataset.filterHeading);
      setRoute(null);
      if (heading) {
        heading.tabIndex = -1;
        heading.focus({ preventScroll: true });
      }
    });
  }
  document.addEventListener('click', (event) => {
    const view = event.target.closest?.('a[data-route-filter]');
    if (!view) return;
    const bar = document.getElementById(`route-filter-${view.dataset.filterTable}`);
    if (!bar) return;
    event.preventDefault();
    const { routeFilter: rank, filterTable: table, filterPlace: place, filterDetail: detail, filterReturn: back } = view.dataset;
    setRoute({ rank, table, place, detail, back, bar });
    bar.focus({ preventScroll: true });
    // The bar itself goes to the top, not below the room kept for it.
    document.documentElement.style.scrollPaddingTop = '';
    bar.scrollIntoView({ block: 'start' });
    clearBar();
  });
  for (const filter of [protectedFilter, applicabilityFilter]) {
    if (!filter) continue;
    filter.disabled = false;
    filter.addEventListener('change', applyFilters);
  }
  applyFilters();
  // Navigation: a link click and the hash change it causes reveal the target
  // once. The target's own ancestors open, and the rows it holds itself: a
  // card's anchor is on the element around its row, and a settings group
  // holds a row for each setting. Focus goes to the summary of the row, or
  // of the first row shown. An old anchor before an item leads to that item;
  // a caller line shows through CSS (:has(:target)).
  const reveal = (id) => {
    if (!id.startsWith('review-') && id !== 'coverage' && id !== 'run-settings') return;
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
    if (row && routeHides(row)) setRoute(null);
    if (item?.hidden || holder) applyFilters();
    for (let node = target; node; node = node.parentElement) {
      if (node.hidden) node.hidden = false;
    }
    for (let node = target; node; node = node.parentElement) {
      if (node.tagName === 'DETAILS') node.open = true;
    }
    const held = target.tagName === 'DETAILS' ? [target] : Array.from(target.querySelectorAll(':scope > details.entry')).filter((held) => !held.hidden);
    for (const row of held) row.open = true;
    (held[0]?.querySelector('summary') ?? target).focus({ preventScroll: true });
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
  // The sentences about sorting are true only with this script.
  const sortHelp = document.getElementById('sort-help');
  if (sortHelp) sortHelp.hidden = false;
  // Sorting: each table header sorts its own rows. A table starts in the
  // order of the report. A column sorts by its own value alone, and equal rows
  // keep the order of the report, but for the rows marked "also" (below),
  // which the live text then names. The Report order button beside the live
  // text, shown only with this script, brings that order back.
  const compare = (a, b) => a < b ? -1 : a > b ? 1 : 0;
  const number = (row, key) => Number(row.element.dataset[key] ?? 0);
  // A mixed problem counts once, by its worst; a row whose problem also
  // shows Exposed comes before the other rows of the same count when
  // sorting by Exposed (data-also), and adds no number.
  const also = (row, key) => ((row.element.dataset.also ?? '').split(' ').includes(key) ? 1 : 0);
  for (const header of document.querySelectorAll('[data-sort-for]')) {
    const container = document.getElementById(header.dataset.sortFor);
    const status = document.getElementById(header.dataset.sortStatus);
    const buttons = Array.from(header.querySelectorAll('[data-sort]'));
    const reportOrder = document.getElementById(header.dataset.sortReset);
    if (!container || !status) continue;
    const first = status.textContent;
    const rows = Array.from(container.querySelectorAll(':scope > [data-filter-row]')).map((element, index) => {
      const path = document.getElementById(element.dataset.pathRef)?.textContent ?? element.dataset.path ?? element.dataset.label ?? '';
      return { element, index, path };
    });
    let column = '';
    let direction = 'desc';
    const pathOrder = (a, b, order) => {
      if (Boolean(a.path) !== Boolean(b.path)) return a.path ? -1 : 1;
      return compare(a.path, b.path) * order || compare(a.element.dataset.method ?? '', b.element.dataset.method ?? '') || a.index - b.index;
    };
    const texts = {
      path: () => `Sorted by entry label ${direction === 'asc' ? 'A–Z' : 'Z–A'}, then method; unresolved entries last.`,
      label: () => `Sorted by place ${direction === 'asc' ? 'A–Z' : 'Z–A'}.`,
    };
    const names = { vulnerable: 'Vulnerable', exposed: 'Exposed', poorPractice: 'Poor practice', review: 'Review', protected: 'Protected',
      notApplicable: 'Not applicable', shared: 'Shared findings', behind: 'Entries behind it' };
    // place puts the sorted rows in the table and marks the pressed control.
    const place = (text) => {
      for (const row of rows) container.appendChild(row.element);
      for (const control of buttons) {
        const active = control.dataset.sort === column;
        control.setAttribute('aria-pressed', String(active));
        control.querySelector('.sort-direction').textContent = active ? (direction === 'asc' ? ' ↑' : ' ↓') : ' ↕';
      }
      reportOrder?.setAttribute('aria-pressed', String(column === ''));
      status.textContent = text;
    };
    for (const button of buttons) {
      button.disabled = false;
      button.addEventListener('click', () => {
        const next = button.dataset.sort;
        direction = next === column ? (direction === 'asc' ? 'desc' : 'asc') : (next in names ? 'desc' : 'asc');
        column = next;
        const order = direction === 'asc' ? 1 : -1;
        rows.sort((a, b) => (column in names ? (number(a, column) - number(b, column)) * order || (also(a, column) - also(b, column)) * order || a.index - b.index : pathOrder(a, b, order)));
        const marked = rows.some((row) => also(row, column))
          ? `Among equal rows, a row marked also ${names[column]} comes ${direction === 'desc' ? 'first' : 'last'}; the others keep the order of the report.`
          : 'Equal rows keep the order of the report.';
        place(column in names ? `Sorted by ${names[column]} (${direction === 'desc' ? 'highest' : 'lowest'} first). ${marked}` : texts[column]());
      });
    }
    if (reportOrder) {
      reportOrder.hidden = false;
      reportOrder.addEventListener('click', () => {
        column = '';
        rows.sort((a, b) => a.index - b.index);
        place(`Report order. ${first}`);
      });
    }
  }
})();
