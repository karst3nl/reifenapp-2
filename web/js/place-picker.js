// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(() => {
  if (window.PlacePicker) return;

  const ALLOWED_KINDS = ['free', 'reserved', 'occupied'];

  function element(tag, attributes, ...children) {
    const node = document.createElement(tag);
    for (const [key, value] of Object.entries(attributes || {})) {
      if (value === undefined || value === null || value === false) continue;
      if (key === 'class') node.className = value;
      else if (key === 'text') node.textContent = value;
      else if (key === 'dataset') {
        for (const [dataKey, dataValue] of Object.entries(value)) node.dataset[dataKey] = dataValue;
      } else if (key.startsWith('on') && typeof value === 'function') {
        node.addEventListener(key.slice(2), value);
      } else {
        node.setAttribute(key, value === true ? '' : String(value));
      }
    }
    for (const child of children) {
      if (child === undefined || child === null || child === false) continue;
      node.append(child instanceof Node ? child : String(child));
    }
    return node;
  }

  function placeNumber(place) {
    const match = /\.(\d+)\s*$/.exec(String(place || ''));
    return match ? Number(match[1]) : null;
  }

  function placeArea(place) {
    const text = String(place || '');
    const index = text.lastIndexOf('.');
    return index > 0 ? text.slice(0, index) : '';
  }

  function finiteNumber(value) {
    if (value === null || value === undefined || value === '') return null;
    const parsed = Number(value);
    return Number.isFinite(parsed) ? parsed : null;
  }

  function compareEntries(a, b) {
    const first = placeNumber(a?.place);
    const second = placeNumber(b?.place);
    if (first !== null && second !== null && first !== second) return first - second;
    return String(a?.place || '').localeCompare(String(b?.place || ''), 'de', { numeric: true });
  }

  function compareGroups(a, b) {
    return String(a?.area || '').localeCompare(String(b?.area || ''), 'de', { numeric: true });
  }

  function formatDate(value) {
    if (!value) return '';
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return String(value);
    return date.toLocaleString('de-DE', { dateStyle: 'medium', timeStyle: 'short' });
  }

  function statusText(entry) {
    if (entry.status === 'reserved') return 'Reserviert';
    if (entry.status === 'occupied') return 'Belegt';
    return 'Frei';
  }

  function entryKey(entry) {
    if (!entry) return '';
    const claim = finiteNumber(entry.claim_id) || 0;
    const place = String(entry.place || '');
    return claim > 0 ? place + '#' + claim : place;
  }

  function normalizeEntry(value, kind) {
    if (typeof value === 'string') return { place: value.trim(), status: kind };
    if (!value || typeof value !== 'object') return null;
    const place = String(value.place || '').trim();
    if (!place) return null;
    return {
      ...value,
      place,
      claim_id: finiteNumber(value.claim_id) || 0,
      name: String(value.name || ''),
      plate: String(value.plate || ''),
      car: String(value.car || ''),
      brand: String(value.brand || ''),
      model: String(value.model || ''),
      tire_type: String(value.tire_type || ''),
      reserved_at: String(value.reserved_at || ''),
      status: kind
    };
  }

  function callbackEntry(entry) {
    if (!entry) return null;
    return {
      place: entry.place,
      area: placeArea(entry.place),
      number: placeNumber(entry.place),
      claim_id: finiteNumber(entry.claim_id) || 0,
      name: String(entry.name || ''),
      plate: String(entry.plate || ''),
      car: String(entry.car || ''),
      brand: String(entry.brand || ''),
      model: String(entry.model || ''),
      tire_type: String(entry.tire_type || ''),
      reserved_at: String(entry.reserved_at || ''),
      status: entry.status
    };
  }

  function searchText(entry) {
    return [entry.place, entry.name, entry.plate, entry.car, entry.tire_type, statusText(entry)].join(' ').toLocaleLowerCase('de');
  }

  function matches(entry, query) {
    if (!query) return true;
    const haystack = searchText(entry);
    return query.split(/\s+/).filter(Boolean).every(token => haystack.includes(token));
  }

  async function loadKind(kind) {
    const response = await fetch('/api/capacity/places?kind=' + encodeURIComponent(kind), {
      cache: 'no-store',
      headers: { Accept: 'application/json' }
    });
    let data = null;
    try {
      data = await response.json();
    } catch {
      data = null;
    }
    if (!response.ok) throw new Error(data?.error || 'Lagerplätze konnten nicht geladen werden (HTTP ' + response.status + ').');
    const groups = Array.isArray(data?.groups)
      ? data.groups
      : Array.isArray(data?.items)
        ? [{ items: data.items }]
        : [];
    return groups.map(group => {
      const source = Array.isArray(group?.places)
        ? group.places
        : Array.isArray(group?.items)
          ? group.items
          : [];
      const entries = source.map(item => normalizeEntry(item, kind)).filter(Boolean);
      const area = String(group?.area || placeArea(entries[0]?.place) || '').trim() || 'Ohne Lagerort';
      return {
        area,
        firstNumber: finiteNumber(group?.first_number),
        lastNumber: finiteNumber(group?.last_number),
        entries
      };
    }).filter(group => group.entries.length);
  }

  function mergeGroups(results) {
    const byArea = new Map();
    const seen = new Set();
    for (const groups of results) {
      for (const group of groups) {
        let target = byArea.get(group.area);
        if (!target) {
          target = { area: group.area, firstNumber: group.firstNumber, lastNumber: group.lastNumber, entries: [] };
          byArea.set(group.area, target);
        }
        if (target.firstNumber === null) target.firstNumber = group.firstNumber;
        if (target.lastNumber === null) target.lastNumber = group.lastNumber;
        for (const entry of group.entries) {
          if (seen.has(entryKey(entry))) continue;
          seen.add(entryKey(entry));
          target.entries.push(entry);
        }
      }
    }
    return [...byArea.values()]
      .map(group => ({ ...group, entries: group.entries.sort(compareEntries) }))
      .filter(group => group.entries.length)
      .sort(compareGroups);
  }

  function create(container, options) {
    if (!container) throw new Error('PlacePicker.create benötigt einen Container.');
    options = options || {};
    const selectedKinds = [...new Set((Array.isArray(options.kinds) ? options.kinds : [options.kinds || 'free'])
      .map(kind => String(kind || '').trim())
      .filter(kind => ALLOWED_KINDS.includes(kind)))];
    if (!selectedKinds.length) throw new Error('PlacePicker benötigt mindestens eine gültige Platzart.');

    const statusId = 'place-picker-status-' + Math.random().toString(36).slice(2, 9);
    const root = element('section', { class: 'place-picker', 'aria-label': options.label || 'Lagerplatz wählen' });
    const searchWrap = element('div', { class: 'place-picker-search' });
    const searchInput = element('input', {
      type: 'search',
      autocomplete: 'off',
      spellcheck: 'false',
      placeholder: options.searchPlaceholder || 'Lagerort, Nummer, Kunde oder Kennzeichen suchen …',
      'aria-label': 'Lagerplätze durchsuchen',
      'aria-describedby': statusId,
      'data-autofocus': true,
      disabled: true
    });
    searchWrap.append(searchInput);
    const status = element('p', { id: statusId, class: 'place-picker-status', role: 'status', 'aria-live': 'polite' });
    const deepLink = element('p', { class: 'place-picker-deeplink', role: 'status', 'aria-live': 'polite', hidden: true });
    const selectedHost = element('div', { class: 'place-picker-selected-host' });
    const groupsHost = element('div', { class: 'place-picker-groups', role: 'region', 'aria-label': 'Lagerplätze nach Lagerort' });
    root.append(searchWrap, status, deepLink, selectedHost, groupsHost);

    const state = {
      groups: [],
      entries: [],
      selected: null,
      query: '',
      loading: true,
      error: '',
      requestGeneration: 0,
      deepLinkDone: false
    };

    function rangeText(group) {
      const first = finiteNumber(group.firstNumber);
      const last = finiteNumber(group.lastNumber);
      if (first !== null && last !== null && last >= first) return group.area + '.' + first + '–' + group.area + '.' + last;
      const numbers = group.entries.map(entry => placeNumber(entry.place)).filter(value => value !== null);
      if (!numbers.length) return '';
      const min = Math.min(...numbers);
      const max = Math.max(...numbers);
      return min === max ? group.area + '.' + min : group.area + '.' + min + '–' + group.area + '.' + max;
    }

    function filteredGroups() {
      const query = state.query.trim().toLocaleLowerCase('de');
      return state.groups.map(group => ({
        ...group,
        entries: group.entries.filter(entry => matches(entry, query)),
        total: group.entries.length
      })).filter(group => group.entries.length);
    }

    function updateStatus() {
      if (state.loading) {
        status.textContent = 'Lagerplätze werden geladen …';
        status.classList.remove('is-error');
        return;
      }
      if (state.error) {
        status.textContent = state.error;
        status.classList.add('is-error');
        return;
      }
      const groups = filteredGroups();
      const shown = groups.reduce((sum, group) => sum + group.entries.length, 0);
      if (state.query.trim()) {
        status.textContent = shown === 1 ? '1 Lagerplatz angezeigt.' : shown + ' Lagerplätze angezeigt.';
      } else {
        const total = state.entries.length;
        status.textContent = total === 1 ? '1 auswählbarer Lagerplatz.' : total + ' auswählbare Lagerplätze.';
      }
      status.classList.remove('is-error');
    }

    function select(entry, notify) {
      state.selected = entry ? callbackEntry(entry) : null;
      if (entry) {
        deepLink.hidden = true;
        deepLink.textContent = '';
      }
      renderSelected();
      renderGroups();
      if (notify !== false && typeof options.onSelect === 'function') options.onSelect(callbackEntry(state.selected));
    }

    function renderSelected() {
      selectedHost.replaceChildren();
      const entry = state.selected;
      if (!entry) return;
      const card = element('div', { class: 'place-picker-selected', tabindex: '-1' });
      card.append(element('span', { class: 'place-badge', text: entry.place }));
      const body = element('div', { class: 'place-picker-selected-body' });
      body.append(element('strong', { text: statusText(entry) }));
      const details = [entry.name, entry.plate, entry.car].filter(Boolean).join(' · ');
      if (details) body.append(element('span', { class: 'place-picker-selected-detail', text: details }));
      if (entry.status === 'reserved' && entry.reserved_at) {
        body.append(element('small', { text: 'Reserviert am ' + formatDate(entry.reserved_at) }));
      }
      card.append(body);
      card.append(element('button', {
        type: 'button',
        class: 'wizard-button wizard-secondary place-picker-clear',
        text: 'Auswahl aufheben',
        onclick: () => {
          select(null);
          searchInput.focus();
        }
      }));
      selectedHost.append(card);
      card.focus({ preventScroll: true });
    }

    function renderGroups() {
      groupsHost.replaceChildren();
      if (state.loading) {
        groupsHost.append(element('p', { class: 'place-picker-empty', text: 'Lagerplätze werden geladen …' }));
        updateStatus();
        return;
      }
      if (state.error) {
        const box = element('div', { class: 'place-picker-empty place-picker-error', role: 'alert' });
        box.append(element('p', { text: state.error }));
        box.append(element('button', {
          type: 'button',
          class: 'wizard-button wizard-secondary',
          text: 'Erneut versuchen',
          onclick: () => load()
        }));
        groupsHost.append(box);
        updateStatus();
        return;
      }
      const groups = filteredGroups();
      if (!groups.length) {
        groupsHost.append(element('p', {
          class: 'place-picker-empty',
          text: state.query.trim() && state.entries.length
            ? 'Kein Lagerplatz passt zur Suche.'
            : (options.emptyMessage || 'Keine auswählbaren Lagerplätze verfügbar.')
        }));
        updateStatus();
        return;
      }
      const openAll = groups.length <= 5 || Boolean(state.query.trim());
      groups.forEach((group, index) => {
        const details = element('details', { class: 'place-picker-group', open: openAll || index === 0 });
        const summary = element('summary', { class: 'place-picker-group-head' });
        const title = element('span', { class: 'place-picker-group-title', text: 'Lagerort ' + group.area });
        const range = rangeText(group);
        const meta = element('span', { class: 'place-picker-group-meta' });
        if (range) meta.append(element('span', { text: range }));
        const count = group.entries.length;
        meta.append(element('span', { class: 'place-picker-count', text: count === 1 ? '1 Platz' : count + ' Plätze' }));
        summary.append(title, meta);
        details.append(summary);

        const grid = element('ul', { class: 'place-picker-grid' });
        for (const entry of group.entries) {
          const item = element('li');
          const selected = entryKey(entry) === entryKey(state.selected);
          const button = element('button', {
            type: 'button',
            class: 'place-picker-place' + (selected ? ' is-selected' : ''),
            'aria-pressed': selected ? 'true' : 'false',
            'aria-label': entry.place + ', ' + statusText(entry) + (entry.name ? ', ' + entry.name : '')
          });
          const head = element('span', { class: 'place-picker-place-head' });
          head.append(element('span', { class: 'place-badge', text: entry.place }));
          head.append(element('span', {
            class: 'place-picker-state is-' + entry.status,
            text: statusText(entry)
          }));
          button.append(head);
          const detailsText = [entry.name, entry.plate].filter(Boolean).join(' · ');
          if (detailsText) button.append(element('span', { class: 'place-picker-place-detail', text: detailsText }));
          if (entry.car) button.append(element('span', { class: 'place-picker-place-sub', text: entry.car }));
          if (entry.tire_type) button.append(element('span', { class: 'place-picker-place-sub', text: entry.tire_type }));
          button.addEventListener('click', () => select(entry));
          item.append(button);
          grid.append(item);
        }
        details.append(grid);
        groupsHost.append(details);
      });
      updateStatus();
    }

    function selectedAllowed(status) {
      return selectedKinds.includes(status);
    }

    function deepLinkMessage(message, error) {
      deepLink.hidden = false;
      deepLink.textContent = message;
      deepLink.classList.toggle('is-error', Boolean(error));
    }

    async function checkDeepLink() {
      const params = new URLSearchParams(location.search);
      const area = String(params.get('area') || '').trim();
      const number = Number(params.get('number'));
      const claimID = Number(params.get('claim_id')) || 0;
      if (!area || !Number.isInteger(number) || number <= 0) return;
      state.deepLinkDone = true;
      deepLinkMessage('Lagerplatz ' + area + '.' + number + ' wird geprüft …');
      try {
        const response = await fetch('/api/places/context?area=' + encodeURIComponent(area) + '&number=' + encodeURIComponent(number) + (claimID > 0 ? '&claim_id=' + encodeURIComponent(claimID) : ''), {
          cache: 'no-store',
          headers: { Accept: 'application/json' }
        });
        let data = null;
        try {
          data = await response.json();
        } catch {
          data = null;
        }
        if (!response.ok) {
          deepLinkMessage(data?.error || 'Der Lagerplatz konnte nicht geprüft werden.', true);
          return;
        }
        const entry = normalizeEntry(data, String(data?.status || ''));
        if (!entry || !entry.status) {
          deepLinkMessage('Der Lagerplatz konnte nicht geprüft werden.', true);
          return;
        }
        if (!selectedAllowed(entry.status)) {
          const message = entry.status === 'free'
            ? 'Dieser Lagerplatz ist frei.'
            : entry.status === 'reserved'
              ? 'Dieser Lagerplatz ist reserviert.'
              : 'Dieser Lagerplatz ist belegt.';
          deepLinkMessage(entry.place + ': ' + message + ' Für diesen Vorgang nicht verfügbar.', true);
          return;
        }
        select(entry);
        deepLinkMessage(entry.place + ' aus dem Link übernommen.');
      } catch {
        deepLinkMessage('Der Lagerplatz aus dem Link konnte nicht geprüft werden. Bitte einen Platz aus der Liste wählen.', true);
      }
    }

    async function load() {
      const generation = ++state.requestGeneration;
      state.loading = true;
      state.error = '';
      searchInput.disabled = true;
      renderGroups();
      try {
        const groups = mergeGroups(await Promise.all(selectedKinds.map(loadKind)));
        if (generation !== state.requestGeneration) return;
        state.groups = groups;
        state.entries = groups.flatMap(group => group.entries).sort(compareEntries);
        state.loading = false;
        state.error = '';
        searchInput.disabled = false;
        renderGroups();
      } catch (error) {
        if (generation !== state.requestGeneration) return;
        state.loading = false;
        state.error = error?.message || 'Lagerplätze konnten nicht geladen werden.';
        searchInput.disabled = true;
        renderGroups();
      }
    }

    searchInput.addEventListener('input', () => {
      state.query = searchInput.value;
      renderGroups();
    });

    container.replaceChildren(root);
    load();
    if (!state.deepLinkDone) checkDeepLink();

    return {
      element: root,
      reload: load,
      clear() {
        select(null);
      },
      select(entry) {
        select(entry);
      }
    };
  }

  window.PlacePicker = { create };
})();
