(() => {
  const protectedFilter = document.getElementById('hide-protected');
  const applicabilityFilter = document.getElementById('show-not-applicable');
  const filterStatus = document.getElementById('filter-status');
  const applyFilters = () => {
    const hideProtected = protectedFilter.checked;
    const showNotApplicable = applicabilityFilter?.checked ?? false;
    let shown = 0;
    let total = 0;
    for (const entry of document.querySelectorAll('details.entry, details.setting')) {
      for (const item of entry.querySelectorAll('article.finding')) {
        item.hidden = (hideProtected && item.dataset.recordType === 'protection')
          || (!showNotApplicable && item.dataset.recordStatus === 'not_applicable');
        total++;
        if (!item.hidden) shown++;
      }
      for (const label of entry.querySelectorAll('[data-applicability-only]')) {
        label.hidden = !showNotApplicable;
      }
      const { findings, review, protected: protectedCount, notApplicable, gaps, callerLinks } = entry.dataset;
      const hasFilterableResults = Number(protectedCount) > 0 || Number(notApplicable) > 0;
      const showsOptionalResults = (!hideProtected && Number(protectedCount) > 0)
        || (showNotApplicable && Number(notApplicable) > 0);
      entry.hidden = hasFilterableResults && !showsOptionalResults
        && Number(findings) === 0 && Number(review) === 0 && Number(gaps) === 0 && Number(callerLinks) === 0
        && !entry.querySelector('.setting-links');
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
  const revealReviewLink = (id) => {
    if (!id.startsWith('review-')) return;
    const target = document.getElementById(id);
    if (!target) return;
    const item = target.closest('article.finding');
    if (item?.hidden && item.dataset.recordType === 'protection') protectedFilter.checked = false;
    if (item?.hidden && item.dataset.recordStatus === 'not_applicable' && applicabilityFilter) applicabilityFilter.checked = true;
    applyFilters();
    for (let node = target; node; node = node.parentElement) {
      if (node.tagName === 'DETAILS') node.open = true;
    }
    const focus = target.tagName === 'DETAILS' ? target.querySelector('summary') : target;
    focus?.focus({ preventScroll: true });
    target.scrollIntoView({ block: 'nearest' });
  };
  for (const link of document.querySelectorAll('a[data-review-link]')) {
    link.addEventListener('click', () => revealReviewLink(link.hash.slice(1)));
  }
  window.addEventListener('hashchange', () => revealReviewLink(window.location.hash.slice(1)));
  revealReviewLink(window.location.hash.slice(1));
  const container = document.getElementById('source-rows');
  const status = document.getElementById('sort-status');
  const buttons = Array.from(document.querySelectorAll('[data-sort]'));
  if (!container || !status) return;
  const rows = Array.from(container.querySelectorAll(':scope > details.entry')).map((element, index) => {
    const path = document.getElementById(element.dataset.pathRef)?.textContent ?? element.dataset.path;
    return { element, index, path };
  });
  let column = 'findings';
  let direction = 'desc';
  const compare = (a, b) => a < b ? -1 : a > b ? 1 : 0;
  const pathOrder = (a, b, order) => {
    const x = a.element.dataset;
    const y = b.element.dataset;
    if (Boolean(a.path) !== Boolean(b.path)) return a.path ? -1 : 1;
    const path = compare(a.path, b.path);
    return path * order || compare(x.method, y.method) || a.index - b.index;
  };
  for (const button of buttons) {
    button.disabled = false;
    button.addEventListener('click', () => {
      const next = button.dataset.sort;
      direction = next === column ? (direction === 'asc' ? 'desc' : 'asc') : (next === 'findings' ? 'desc' : 'asc');
      column = next;
      const order = direction === 'asc' ? 1 : -1;
      rows.sort((a, b) => column === 'findings'
        ? ['findings', 'review', 'protected'].reduce((result, key) => result || (Number(a.element.dataset[key]) - Number(b.element.dataset[key])) * order, 0) || pathOrder(a, b, 1)
        : pathOrder(a, b, order));
      for (const row of rows) container.appendChild(row.element);
      for (const control of buttons) {
        const active = control.dataset.sort === column;
        control.setAttribute('aria-pressed', String(active));
        control.querySelector('.sort-direction').textContent = active ? (direction === 'asc' ? ' ↑' : ' ↓') : ' ↕';
      }
      status.textContent = column === 'findings'
        ? `Sorted by Findings, then Review, then Protected (${direction === 'desc' ? 'highest' : 'lowest'} first), then entry label A–Z and method.`
        : `Sorted by entry label ${direction === 'asc' ? 'A–Z' : 'Z–A'}, then method; unresolved entries last.`;
    });
  }
})();
