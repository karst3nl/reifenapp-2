'use strict';
(() => {
  const dialog = document.getElementById('wheel-wizard-dialog');
  const progress = document.getElementById('wheel-wizard-progress');
  const body = document.getElementById('wheel-wizard-body');
  const status = document.getElementById('wheel-wizard-status');
  const nextButton = document.getElementById('wheel-wizard-next');
  const backButton = document.getElementById('wheel-wizard-back');
  const closeButton = document.getElementById('wheel-wizard-close');
  if (!dialog || !progress || !body || !status || !nextButton || !backButton || !closeButton) return;

  const STEP_LABELS = ['Platz', 'Fahrzeug', 'Radsatz', 'Zubehör', 'Prüfen'];
  const SIZE_KEYS = ['width', 'ratio', 'inches', 'load', 'speed'];
  const SIZE_LABELS = {
    width: 'Breite (mm)',
    ratio: 'Querschnitt (%)',
    inches: 'Zoll',
    load: 'Traglastindex',
    speed: 'Geschwindigkeitsindex'
  };
  const ACCESSORIES = [
    ['hubcaps', 'Radkappen'],
    ['bolts', 'Radschrauben / Muttern'],
    ['lock', 'Felgenschloss']
  ];

  let step = 1;
  let state = freshState();
  let options = null;
  let employees = [];
  let optionsReady = false;
  let saving = false;
  let dirty = false;
  let lifecycle = 0;
  let contextAbort = null;
  let contextGeneration = 0;
  let searchAbort = null;
  let searchTimer = null;
  let searchGeneration = 0;
  let searchQuery = '';
  let searchResults = [];

  function freshState() {
    return {
      area: '',
      number: '',
      name: '',
      plate: '',
      car: '',
      brand: '',
      model: '',
      tire_type: '',
      rim_type: '',
      front: freshSize(),
      rear: freshSize(),
      front_depth: '',
      rear_depth: '',
      hubcaps: freshAccessory(),
      bolts: freshAccessory(),
      lock: freshAccessory(),
      employee_id: '',
      context: null
    };
  }
  function freshSize() {
    return { width: '', ratio: '', inches: '', load: '', speed: '' };
  }
  function freshAccessory() {
    return { present: null, location: '' };
  }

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

  function controlLabel(text, control, hint) {
    const label = element('label');
    label.append(element('span', { class: 'wizard-label-text', text }));
    label.append(control);
    if (hint) label.append(element('span', { class: 'wizard-hint', text: hint }));
    return label;
  }

  function fillSelect(select, values, current, placeholder) {
    select.replaceChildren();
    if (placeholder) select.add(new Option(placeholder, ''));
    const list = (values || []).map(String);
    const chosen = current === undefined || current === null ? '' : String(current);
    if (chosen && !list.includes(chosen)) list.unshift(chosen);
    for (const value of list) select.add(new Option(value, value));
    select.value = chosen;
  }

  function makeSelect(name, values, current, placeholder) {
    const select = element('select', { name, 'data-state': name });
    fillSelect(select, values, current, placeholder || 'Bitte wählen');
    return select;
  }

  function setPath(target, path, value) {
    const parts = path.split('.');
    let cursor = target;
    for (let index = 0; index < parts.length - 1; index++) {
      const key = parts[index];
      if (typeof cursor[key] !== 'object' || cursor[key] === null) cursor[key] = {};
      cursor = cursor[key];
    }
    cursor[parts[parts.length - 1]] = value;
  }

  function blank(value) {
    return String(value === undefined || value === null ? '' : value).trim() === '';
  }

  function textOr(value, fallback) {
    const text = String(value === undefined || value === null ? '' : value).trim();
    return text || fallback;
  }

  function errorId(control) {
    return 'wizard-error-' + (control.name || 'field').replace(/[^A-Za-z0-9_-]+/g, '-');
  }

  function clearError(control) {
    if (!control) return;
    const id = errorId(control);
    document.getElementById(id)?.remove();
    control.removeAttribute('aria-invalid');
    const described = (control.getAttribute('aria-describedby') || '')
      .split(/\s+/)
      .filter(token => token && token !== id);
    if (described.length) control.setAttribute('aria-describedby', described.join(' '));
    else control.removeAttribute('aria-describedby');
  }

  function markError(control, message) {
    if (!control) return;
    clearError(control);
    const id = errorId(control);
    const error = element('span', { class: 'field-error', id, text: message });
    const host = control.closest('label') || control.parentElement;
    if (!host) return;
    host.append(error);
    control.setAttribute('aria-invalid', 'true');
    const described = (control.getAttribute('aria-describedby') || '').split(/\s+/).filter(Boolean);
    if (!described.includes(id)) described.push(id);
    control.setAttribute('aria-describedby', described.join(' '));
  }

  function clearErrors() {
    body.querySelectorAll('[aria-invalid="true"]').forEach(control => clearError(control));
    body.querySelectorAll('.field-error').forEach(error => error.remove());
  }

  function control(name) {
    return body.querySelector('[name="' + name + '"]');
  }

  function setStatus(message, isError) {
    status.textContent = message || '';
    status.classList.toggle('is-error', Boolean(isError));
  }

  function setSearchHint(message, isError) {
    const hint = document.getElementById('wizard-search-status');
    if (!hint) return;
    hint.textContent = message || '';
    hint.classList.toggle('is-error', Boolean(isError));
  }

  function updateFooter() {
    backButton.disabled = saving || step === 1;
    nextButton.disabled = saving || !optionsReady;
    nextButton.textContent = saving ? 'Wird gespeichert …' : step === 5 ? 'Radwechsel speichern' : 'Weiter';
  }

  function renderProgress() {
    progress.replaceChildren();
    STEP_LABELS.forEach((label, index) => {
      const number = index + 1;
      const done = number < step;
      const current = number === step;
      const item = element('li', {
        class: 'wizard-step-item' + (done ? ' is-done' : '') + (current ? ' is-current' : ''),
        'aria-current': current ? 'step' : null
      });
      item.append(element('span', { class: 'step-number', 'aria-hidden': 'true', text: done ? '✓' : String(number) }));
      item.append(element('span', { class: 'step-label', text: label }));
      if (done) item.append(element('span', { class: 'visually-hidden', text: ' (erledigt)' }));
      progress.append(item);
    });
  }

  function render() {
    renderProgress();
    body.replaceChildren();
    let section;
    if (step === 1) section = renderStep1();
    else if (step === 2) section = renderStep2();
    else if (step === 3) section = renderStep3();
    else if (step === 4) section = renderStep4();
    else section = renderStep5();
    body.append(section);
    body.scrollTop = 0;
    updateFooter();
  }

  function focusStep() {
    if (step === 1) {
      document.getElementById('wizard-search')?.focus();
      return;
    }
    body.querySelector('.wizard-step-title')?.focus();
  }

  function stepTitle(text) {
    return element('h4', { id: 'wizard-step-title', class: 'wizard-step-title', tabindex: '-1', text });
  }

  function placeText() {
    if (state.area && state.number) return state.area + '.' + state.number;
    return state.context?.place || '';
  }

  function formatSize(size) {
    const value = size || {};
    if (!SIZE_KEYS.some(key => !blank(value[key]))) return 'Nicht erfasst';
    const parts = SIZE_KEYS.map(key => textOr(value[key], '?'));
    const complete = SIZE_KEYS.every(key => !blank(value[key]));
    return `${parts[0]}/${parts[1]} R${parts[2]} ${parts[3]}${parts[4]}${complete ? '' : ' (unvollständig)'}`;
  }

  function formatDepth(value) {
    const text = String(value === undefined || value === null ? '' : value).trim();
    return text ? text.replace('.', ',') + ' mm' : 'Nicht erfasst';
  }

  function accessoryText(accessory, label) {
    if (!accessory || typeof accessory.present !== 'boolean') return label + ': Nicht erfasst';
    if (!accessory.present) return label + ': Nicht vorhanden';
    const location = textOr(accessory.location, '');
    return label + ': Vorhanden' + (location ? ' · ' + location : '');
  }

  function dataRow(term, value) {
    const group = element('div');
    group.append(element('dt', { text: term }));
    group.append(element('dd', { text: textOr(value, 'Nicht erfasst') }));
    return group;
  }

  function counterpart(value) {
    const stored = String(value || '').trim().toLowerCase();
    return { sommer: 'Winter', winter: 'Sommer' }[stored] || '';
  }

  function resolveOption(key, value) {
    const wanted = String(value || '').trim().toLowerCase();
    if (!wanted) return '';
    return (options?.[key] || []).find(option => String(option).toLowerCase() === wanted) || '';
  }

  function inferVehicle(data, item) {
    const brands = options?.brand || [];
    const hintBrand = String(data?.brand || item?.details?.brand || '').trim();
    const hintModel = String(data?.model || item?.details?.model || '').trim();
    const car = String(data?.car || '').trim();
    let brand = brands.find(value => value.toLowerCase() === hintBrand.toLowerCase()) || '';
    if (!brand && car) {
      brand = brands
        .filter(value => car.toLowerCase().startsWith(value.toLowerCase() + ' '))
        .sort((a, b) => b.length - a.length)[0] || '';
    }
    let model = hintModel;
    if (!model && car) {
      model = brand && car.toLowerCase().startsWith(brand.toLowerCase() + ' ')
        ? car.slice(brand.length).trim()
        : car;
    }
    return { brand, model };
  }

  function pickSize(size) {
    const value = size || {};
    const result = freshSize();
    for (const key of SIZE_KEYS) {
      const raw = String(value[key] === undefined || value[key] === null ? '' : value[key]).trim();
      const list = options?.[key] || [];
      if (!raw) result[key] = '';
      else if (!list.length) result[key] = raw;
      else result[key] = list.find(option => String(option).toLowerCase() === raw.toLowerCase()) || '';
    }
    return result;
  }

  function areaInfo(code) {
    return (options?.storage_areas || []).find(area => area.code === code) || null;
  }

  function renderStep1() {
    const section = element('section', { class: 'wizard-step', 'aria-labelledby': 'wizard-step-title' });
    section.append(stepTitle('Lagerplatz und Fahrzeug finden'));
    section.append(element('p', {
      class: 'wizard-lead',
      text: 'Suchen Sie den Kunden oder geben Sie den belegten Lagerplatz direkt ein. Es werden nur aktive Belegungen übernommen.'
    }));

    if (state.context) {
      const selected = element('div', { class: 'wizard-selected' });
      selected.append(element('span', { class: 'wizard-place-badge', text: textOr(state.context.place, placeText()) }));
      selected.append(element('span', {
        text: [state.context.name, state.context.plate, state.context.car].filter(Boolean).join(' · ') || 'Belegung geladen'
      }));
      section.append(selected);
    }

    const searchField = element('div', { class: 'wizard-field wizard-search-field' });
    const searchInput = element('input', {
      id: 'wizard-search',
      type: 'search',
      autocomplete: 'off',
      spellcheck: 'false',
      placeholder: 'Kunde, Kennzeichen oder Lagerplatz …',
      'aria-describedby': 'wizard-search-status',
      disabled: !optionsReady
    });
    searchField.append(controlLabel('Schnellsuche', searchInput, 'Mindestens zwei Zeichen eingeben. Treffer werden nach kurzer Pause geladen.'));
    searchInput.value = searchQuery;
    const searchHint = element('p', { id: 'wizard-search-status', class: 'wizard-hint', role: 'status', 'aria-live': 'polite' });
    searchField.append(searchHint);
    section.append(searchField);

    const resultsHost = element('div', {
      id: 'wizard-search-results',
      class: 'wizard-results',
      role: 'group',
      'aria-label': 'Gefundene belegte Lagerplätze'
    });
    section.append(resultsHost);

    section.append(element('div', { class: 'wizard-divider' }, element('span', { text: 'oder Lagerplatz direkt prüfen' })));

    const areaSelect = makeSelect('area', options?.area || (options?.storage_areas || []).map(area => area.code), state.area);
    areaSelect.id = 'wizard-area';
    areaSelect.disabled = !optionsReady;
    const numberInput = element('input', {
      id: 'wizard-number',
      name: 'number',
      'data-state': 'number',
      type: 'number',
      inputmode: 'numeric',
      min: '1',
      step: '1',
      required: true,
      value: state.number,
      disabled: !optionsReady
    });
    const numberLabel = controlLabel('Lagerplatznummer *', numberInput);
    const rangeHint = element('span', { id: 'wizard-place-range', class: 'wizard-hint' });
    numberLabel.append(rangeHint);

    const grid = element('div', { class: 'wizard-grid wizard-grid-place' });
    grid.append(controlLabel('Lagerbereich *', areaSelect), numberLabel);
    section.append(grid);

    const checkButton = element('button', {
      type: 'button',
      id: 'wizard-check-place',
      class: 'secondary',
      text: 'Lagerplatz prüfen',
      disabled: !optionsReady
    });
    section.append(checkButton);
    section.append(element('p', {
      class: 'wizard-hint',
      text: 'Die Prüfung lädt den aktuell eingelagerten Radsatz und zeigt den Bestand in Schritt 2.'
    }));

    const updateRange = () => {
      const info = areaInfo(areaSelect.value);
      numberInput.min = info ? String(info.first_number) : '1';
      numberInput.max = info ? String(info.last_number) : '100000';
      rangeHint.textContent = info ? `Bereich ${info.first_number}–${info.last_number}` : '';
    };
    updateRange();
    areaSelect.addEventListener('change', updateRange);
    numberInput.addEventListener('keydown', event => {
      if (event.key === 'Enter') {
        event.preventDefault();
        checkPlaceFromInputs();
      }
    });
    checkButton.addEventListener('click', checkPlaceFromInputs);
    searchInput.addEventListener('input', onSearchInput);

    if (searchResults.length) renderSearchResults(searchResults, resultsHost);
    const query = searchQuery.trim();
    if (query.length >= 2) {
      searchHint.textContent = searchResults.length
        ? `${searchResults.length} belegte${searchResults.length === 1 ? 'r Platz' : ' Plätze'} gefunden.`
        : 'Keine aktiven Belegungen gefunden.';
    } else if (query) {
      searchHint.textContent = 'Mindestens zwei Zeichen eingeben.';
    }
    return section;
  }

  function renderStep2() {
    const context = state.context || {};
    const section = element('section', { class: 'wizard-step', 'aria-labelledby': 'wizard-step-title' });
    section.append(stepTitle('Bestand prüfen'));
    section.append(element('p', {
      class: 'wizard-lead',
      text: 'Bitte prüfen Sie, ob Kunde, Fahrzeug und eingelagerter Radsatz zu den Angaben am Fahrzeug passen.'
    }));

    const card = element('div', { class: 'wizard-card' });
    const head = element('div', { class: 'wizard-card-head' });
    head.append(element('span', { class: 'wizard-place-badge', text: textOr(context.place, placeText()) }));
    const identity = element('span', { class: 'wizard-identity' });
    identity.append(element('strong', { text: textOr(state.name, 'Ohne Kundenzuordnung') }));
    identity.append(element('small', {
      text: [state.plate, state.car].filter(Boolean).join(' · ') || 'Keine Fahrzeugangaben erfasst'
    }));
    head.append(identity);
    card.append(head);

    const data = element('dl', { class: 'wizard-data' });
    data.append(dataRow('Kunde', state.name));
    data.append(dataRow('Kennzeichen', state.plate));
    data.append(dataRow('Fahrzeug', state.car));
    data.append(dataRow('Eingelagerte Reifenart', context.tire_type));
    data.append(dataRow('Felgenart', context.rim_type));
    data.append(dataRow('Vorderachse', formatSize(context.front)));
    data.append(dataRow('Hinterachse', formatSize(context.rear)));
    data.append(dataRow('Profiltiefe VA', formatDepth(context.front_depth)));
    data.append(dataRow('Profiltiefe HA', formatDepth(context.rear_depth)));
    card.append(data);

    const accessories = element('div', { class: 'wizard-chip-row' });
    for (const [key, label] of ACCESSORIES) {
      accessories.append(element('span', { class: 'wizard-chip', text: accessoryText(context.accessories?.[key], label) }));
    }
    card.append(accessories);
    section.append(card);

    const recommendation = counterpart(context.tire_type);
    if (!recommendation) {
      section.append(element('p', {
        class: 'wizard-warning',
        text: `Für „${textOr(context.tire_type, 'unbekannt')}“ gibt es kein automatisches Gegenstück. Bitte die Reifenart des neuen Radsatzes auswählen.`
      }));
    }

    const tireSelect = makeSelect('tire_type', options?.tire_type || ['Sommer', 'Winter', 'Ganzjahr'], state.tire_type);
    const tireHint = recommendation
      ? `Automatisch als Gegenstück gesetzt: ${recommendation}. Bei Bedarf korrigieren.`
      : 'Bitte die Reifenart des neuen Radsatzes auswählen.';
    section.append(controlLabel('Reifenart des neuen Radsatzes *', tireSelect, tireHint));

    section.append(element('h5', { class: 'wizard-subtitle', text: 'Fahrzeugangaben für den Beleg' }));
    const vehicleGrid = element('div', { class: 'wizard-grid' });
    vehicleGrid.append(controlLabel('Fahrzeugmarke *', makeSelect('brand', options?.brand || [], state.brand)));
    vehicleGrid.append(controlLabel('Modell *', element('input', {
      name: 'model',
      'data-state': 'model',
      maxlength: '100',
      required: true,
      value: state.model
    })));
    section.append(vehicleGrid);
    section.append(element('p', {
      class: 'wizard-hint',
      text: 'Marke und Modell werden aus dem Bestand übernommen und können hier korrigiert werden.'
    }));
    return section;
  }

  function renderAxle(axle, legend) {
    const fieldset = element('fieldset', { class: 'wizard-axle' });
    fieldset.append(element('legend', { text: legend }));
    if (axle === 'rear') {
      fieldset.append(element('button', {
        type: 'button',
        id: 'wizard-copy-front',
        class: 'secondary',
        text: 'Größen der Vorderachse übernehmen'
      }));
    }
    const grid = element('div', { class: 'wizard-grid wizard-grid-tire' });
    for (const key of SIZE_KEYS) {
      grid.append(controlLabel(SIZE_LABELS[key] + ' *', makeSelect(`${axle}.${key}`, options?.[key] || [], state[axle][key])));
    }
    grid.append(controlLabel('Profiltiefe (mm) *', makeSelect(`${axle}_depth`, options?.depth || [], state[axle + '_depth'])));
    fieldset.append(grid);
    return fieldset;
  }

  function renderStep3() {
    const section = element('section', { class: 'wizard-step', 'aria-labelledby': 'wizard-step-title' });
    section.append(stepTitle('Neuer Radsatz'));
    section.append(element('p', {
      class: 'wizard-lead',
      text: 'Die Größen sind aus dem eingelagerten Satz vorbelegt. Profiltiefen bitte neu messen und eingeben.'
    }));

    const topGrid = element('div', { class: 'wizard-grid' });
    topGrid.append(controlLabel('Reifenart *', makeSelect('tire_type', options?.tire_type || ['Sommer', 'Winter', 'Ganzjahr'], state.tire_type)));
    topGrid.append(controlLabel('Felgenart *', makeSelect('rim_type', options?.rim_type || [], state.rim_type)));
    section.append(topGrid);

    section.append(renderAxle('front', 'Vorderachse *'));
    section.append(renderAxle('rear', 'Hinterachse *'));

    section.append(element('p', {
      class: 'wizard-hint',
      text: 'Die Profiltiefen werden nicht aus dem Bestand übernommen und sind Pflichtfelder.'
    }));

    section.querySelector('#wizard-copy-front')?.addEventListener('click', copySizesFromFront);
    return section;
  }

  function renderStep4() {
    const section = element('section', { class: 'wizard-step', 'aria-labelledby': 'wizard-step-title' });
    section.append(stepTitle('Zubehör und Mitarbeiter'));
    section.append(element('p', {
      class: 'wizard-lead',
      text: 'Bitte für jeden Punkt ausdrücklich angeben, ob er vorhanden ist. Bei vorhandenem Zubehör ist ein Lagerort Pflicht.'
    }));

    const presence = options?.accessory_presence || ['Vorhanden', 'Nicht vorhanden'];
    const presentLabel = presence.find(value => /^vorhanden$/i.test(String(value).trim())) || presence[0] || 'Vorhanden';
    const absentLabel = presence.find(value => /nicht/i.test(String(value))) || presence[1] || 'Nicht vorhanden';

    for (const [key, label] of ACCESSORIES) {
      const fieldset = element('fieldset', { class: 'wizard-accessory' });
      fieldset.append(element('legend', { text: label + ' *' }));
      const presenceSelect = element('select', {
        name: key + '.present',
        'data-state': key + '.present',
        'data-bool': 'true'
      });
      presenceSelect.append(new Option('Bitte wählen', ''));
      presenceSelect.append(new Option(presentLabel, 'true'));
      presenceSelect.append(new Option(absentLabel, 'false'));
      presenceSelect.value = state[key].present === true ? 'true' : state[key].present === false ? 'false' : '';

      const locations = options?.[key + '.location'] || options?.accessory_locations?.[key] || [];
      const locationSelect = makeSelect(key + '.location', locations, state[key].location);
      locationSelect.disabled = state[key].present !== true;

      const grid = element('div', { class: 'wizard-grid wizard-grid-accessory' });
      grid.append(controlLabel('Vorhanden? *', presenceSelect));
      grid.append(controlLabel('Lagerort *', locationSelect));
      fieldset.append(grid);
      section.append(fieldset);
    }

    section.append(element('h5', { class: 'wizard-subtitle', text: 'Mitarbeiter' }));
    if (!employees.length) {
      section.append(element('p', {
        class: 'wizard-warning',
        text: 'Noch kein aktiver Mitarbeiter angelegt. Bitte im Adminbereich unter Mitarbeiter einen Mitarbeiter anlegen.'
      }));
    }
    const employeeSelect = element('select', { name: 'employee_id', 'data-state': 'employee_id', required: true });
    if (window.workshopEmployees?.fill) window.workshopEmployees.fill(employeeSelect, employees);
    else {
      employeeSelect.append(new Option('Bitte wählen', ''));
      for (const employee of employees) employeeSelect.add(new Option(employee.name, String(employee.id)));
    }
    if (state.employee_id) employeeSelect.value = String(state.employee_id);
    employeeSelect.disabled = !employees.length;
    section.append(controlLabel('Mitarbeiter *', employeeSelect));
    return section;
  }

  function reviewSection(title, gotoStep, rows) {
    const section = element('section', { class: 'wizard-review' });
    const head = element('div', { class: 'wizard-review-head' });
    head.append(element('h5', { text: title }));
    head.append(element('button', {
      type: 'button',
      class: 'wizard-edit',
      'data-goto': String(gotoStep),
      text: 'Bearbeiten'
    }));
    section.append(head);
    const data = element('dl', { class: 'wizard-data' });
    for (const [term, value] of rows) data.append(dataRow(term, value));
    section.append(data);
    return section;
  }

  function employeeName() {
    const found = employees.find(employee => String(employee.id) === String(state.employee_id));
    return found?.name || '';
  }

  function renderStep5() {
    const section = element('section', { class: 'wizard-step', 'aria-labelledby': 'wizard-step-title' });
    section.append(stepTitle('Prüfen und speichern'));
    section.append(element('p', {
      class: 'wizard-lead',
      text: 'Bitte alle Angaben prüfen. Mit „Radwechsel speichern“ wird der bisherige Satz auf diesem Lagerplatz durch den neuen ersetzt.'
    }));

    section.append(reviewSection('Platz und Kunde', 1, [
      ['Lagerplatz', placeText()],
      ['Kunde', state.name],
      ['Kennzeichen', state.plate],
      ['Fahrzeug', state.car]
    ]));

    section.append(reviewSection('Neuer Radsatz', 3, [
      ['Reifenart', state.tire_type],
      ['Felgenart', state.rim_type],
      ['Vorderachse', formatSize(state.front)],
      ['Profiltiefe VA', formatDepth(state.front_depth)],
      ['Hinterachse', formatSize(state.rear)],
      ['Profiltiefe HA', formatDepth(state.rear_depth)]
    ]));

    section.append(reviewSection('Fahrzeugangaben', 2, [
      ['Marke', state.brand],
      ['Modell', state.model]
    ]));

    const accessoryRows = ACCESSORIES.map(([key, label]) => [
      label,
      state[key].present === true
        ? 'Vorhanden' + (state[key].location ? ' · ' + state[key].location : '')
        : state[key].present === false
          ? 'Nicht vorhanden'
          : 'Nicht erfasst'
    ]);
    accessoryRows.push(['Mitarbeiter', employeeName()]);
    section.append(reviewSection('Zubehör und Mitarbeiter', 4, accessoryRows));

    section.append(element('div', {
      class: 'wizard-notice',
      text: 'Testversion: Der geführte Radwechsel nutzt denselben Speichervorgang wie das klassische Formular. Der klassische Radwechsel bleibt unverändert verfügbar.'
    }));
    return section;
  }

  function renderSearchResults(items, host, showEmpty) {
    host = host || document.getElementById('wizard-search-results');
    if (!host) return;
    host.replaceChildren();
    if (!items.length) {
      if (showEmpty !== false && searchQuery.trim()) {
        host.append(element('p', { class: 'wizard-empty', text: 'Keine aktiven Belegungen gefunden.' }));
      }
      return;
    }
    for (const item of items) {
      const button = element('button', { type: 'button', class: 'wizard-result' });
      button.append(element('span', { class: 'wizard-result-place', text: item.place }));
      const main = element('span', { class: 'wizard-result-main' });
      main.append(element('strong', { text: textOr(item.name, 'Ohne Kundenzuordnung') }));
      main.append(element('small', {
        text: [item.plate, item.car].filter(Boolean).join(' · ') || 'Keine Fahrzeugangaben'
      }));
      button.append(main);
      button.addEventListener('click', () => {
        const match = /^(.+)\.(\d+)$/.exec(item.place || '');
        if (!match) {
          setStatus('Der Lagerplatz konnte nicht gelesen werden.', true);
          return;
        }
        state.area = match[1];
        state.number = match[2];
        const areaControl = control('area');
        const numberControl = control('number');
        if (areaControl) {
          areaControl.value = match[1];
          areaControl.dispatchEvent(new Event('change'));
        }
        if (numberControl) numberControl.value = match[2];
        loadContext(match[1], match[2], item);
      });
      host.append(button);
    }
  }

  function onSearchInput(event) {
    const input = event.target;
    searchQuery = input.value;
    dirty = true;
    clearTimeout(searchTimer);
    searchAbort?.abort();
    const generation = ++searchGeneration;
    searchResults = [];
    const query = searchQuery.trim();
    if (!query) {
      renderSearchResults([]);
      setSearchHint('');
      return;
    }
    if (query.length < 2) {
      renderSearchResults([], null, false);
      setSearchHint('Mindestens zwei Zeichen eingeben.');
      return;
    }
    setSearchHint('Suche läuft …');
    renderSearchResults([], null, false);
    searchTimer = setTimeout(async () => {
      if (!dialog.open || step !== 1) return;
      searchAbort = new AbortController();
      try {
        const response = await fetch('/api/search?q=' + encodeURIComponent(query), {
          signal: searchAbort.signal,
          cache: 'no-store'
        });
        if (!response.ok) throw new Error('HTTP ' + response.status);
        const page = await response.json();
        if (generation !== searchGeneration || !dialog.open || step !== 1) return;
        const seen = new Set();
        const items = [];
        for (const item of page.items || []) {
          if (!item.active || item.kind !== 'occupancy' || !item.place || seen.has(item.place)) continue;
          seen.add(item.place);
          items.push(item);
        }
        searchResults = items;
        renderSearchResults(items);
        setSearchHint(items.length
          ? `${items.length} belegte${items.length === 1 ? 'r Platz' : ' Plätze'} gefunden.`
          : 'Keine aktiven Belegungen gefunden.');
      } catch (error) {
        if (error.name === 'AbortError' || generation !== searchGeneration) return;
        setSearchHint('Suche derzeit nicht verfügbar. Bitte Lagerplatz direkt eingeben.', true);
      }
    }, 220);
  }

  function checkPlaceFromInputs() {
    const areaControl = control('area');
    const numberControl = control('number');
    if (areaControl) state.area = areaControl.value;
    if (numberControl) state.number = numberControl.value;
    clearError(areaControl);
    clearError(numberControl);
    const info = areaInfo(state.area);
    if (!state.area) {
      markError(areaControl, 'Bitte Lagerbereich wählen.');
      setStatus('Bitte Lagerbereich wählen.', true);
      areaControl?.focus();
      return;
    }
    if (blank(state.number)) {
      markError(numberControl, 'Bitte Lagerplatznummer eingeben.');
      setStatus('Bitte Lagerplatznummer eingeben.', true);
      numberControl?.focus();
      return;
    }
    const number = Number(state.number);
    if (!Number.isInteger(number) || number < 1 || (info && (number < info.first_number || number > info.last_number))) {
      const range = info ? ` (${info.first_number}–${info.last_number})` : '';
      markError(numberControl, 'Bitte eine Nummer innerhalb des Lagerbereichs eingeben' + range + '.');
      setStatus('Die Lagerplatznummer liegt außerhalb des Bereichs.', true);
      numberControl?.focus();
      return;
    }
    loadContext(state.area, number, null);
  }

  function showContextError(responseStatus, data) {
    const message = data?.error
      || (responseStatus === 404
        ? 'Auf diesem Lagerplatz ist kein Radsatz eingelagert. Bitte Platz oder Kunde prüfen.'
        : responseStatus === 409
          ? 'Dieser Lagerplatz ist reserviert und kann nicht für einen Radwechsel genutzt werden.'
          : 'Der Lagerplatz konnte nicht geprüft werden.');
    setStatus(message, true);
    const numberControl = control('number');
    if (numberControl) {
      markError(numberControl, message);
      numberControl.focus();
    }
  }

  async function loadContext(area, number, item) {
    const generation = ++contextGeneration;
    contextAbort?.abort();
    contextAbort = new AbortController();
    clearErrors();
    setStatus('Lagerplatz wird geprüft …');
    nextButton.disabled = true;
    try {
      const params = new URLSearchParams({ area, number: String(number) });
      const response = await fetch('/api/wheel-changes/context?' + params, {
        signal: contextAbort.signal,
        cache: 'no-store'
      });
      let data = null;
      try {
        data = await response.json();
      } catch {
        data = null;
      }
      if (generation !== contextGeneration || !dialog.open) return;
      if (!response.ok) {
        showContextError(response.status, data);
        return;
      }
      applyContext(data, area, number, item);
    } catch (error) {
      if (error.name === 'AbortError' || generation !== contextGeneration) return;
      setStatus('Lagerplatzprüfung nicht möglich. Bitte Verbindung prüfen und erneut versuchen.', true);
      const numberControl = control('number');
      if (numberControl) {
        markError(numberControl, 'Prüfung nicht möglich.');
        numberControl.focus();
      }
    } finally {
      if (generation === contextGeneration && dialog.open) updateFooter();
    }
  }

  function applyContext(data, area, number, item) {
    const storedTire = String(data?.tire_type || '');
    const recommended = counterpart(storedTire);
    state.context = data || {};
    state.area = area;
    state.number = String(number);
    state.name = String(data?.name || '');
    state.plate = String(data?.plate || '');
    state.car = String(data?.car || '');
    state.tire_type = resolveOption('tire_type', recommended) || recommended;
    state.rim_type = resolveOption('rim_type', data?.rim_type);
    state.front = pickSize(data?.front);
    state.rear = pickSize(data?.rear);
    state.front_depth = '';
    state.rear_depth = '';
    for (const [key] of ACCESSORIES) state[key] = freshAccessory();
    const vehicle = inferVehicle(data, item);
    state.brand = vehicle.brand;
    state.model = vehicle.model;
    searchQuery = '';
    searchResults = [];
    dirty = true;
    step = 2;
    render();
    setStatus('');
    focusStep();
  }

  function copySizesFromFront() {
    for (const key of SIZE_KEYS) {
      state.rear[key] = state.front[key];
      const rearControl = control('rear.' + key);
      if (rearControl) {
        rearControl.value = state.front[key];
        clearError(rearControl);
      }
    }
    dirty = true;
    setStatus('Größen der Vorderachse übernommen. Profiltiefe der Hinterachse bitte separat eingeben.');
  }

  function handleControlUpdate(event) {
    const target = event.target;
    if (!(target instanceof HTMLElement) || !target.dataset.state) return;
    dirty = true;
    let value;
    if (target.dataset.bool === 'true') {
      value = target.value === '' ? null : target.value === 'true';
    } else {
      value = target.value;
    }
    setPath(state, target.dataset.state, value);
    if (target.dataset.state === 'area' || target.dataset.state === 'number') state.context = null;
    if (target.hasAttribute('aria-invalid')) clearError(target);
    if (status.classList.contains('is-error')) setStatus('');
    const accessory = /^(hubcaps|bolts|lock)\.present$/.exec(target.dataset.state);
    if (accessory) syncAccessoryField(accessory[1]);
  }

  function syncAccessoryField(key) {
    const locationControl = control(key + '.location');
    if (!locationControl) return;
    if (state[key].present === true) {
      locationControl.disabled = false;
      locationControl.required = true;
      if (state[key].location) locationControl.value = state[key].location;
    } else {
      locationControl.disabled = true;
      locationControl.required = false;
      locationControl.value = '';
      state[key].location = '';
      clearError(locationControl);
    }
  }

  function validateStep1() {
    if (state.context) return true;
    const areaControl = control('area');
    const numberControl = control('number');
    clearError(areaControl);
    clearError(numberControl);
    if (!state.area) {
      markError(areaControl, 'Bitte Lagerbereich wählen.');
      setStatus('Bitte Lagerbereich wählen.', true);
      areaControl?.focus();
      return false;
    }
    if (blank(state.number)) {
      markError(numberControl, 'Bitte Lagerplatznummer eingeben.');
      setStatus('Bitte Lagerplatznummer eingeben.', true);
      numberControl?.focus();
      return false;
    }
    markError(numberControl, 'Bitte den Lagerplatz mit „Lagerplatz prüfen“ laden.');
    setStatus('Bitte zuerst den Lagerplatz prüfen.', true);
    document.getElementById('wizard-check-place')?.focus();
    return false;
  }

  function validateStep2() {
    clearErrors();
    const issues = [];
    if (blank(state.tire_type)) {
      issues.push([control('tire_type'), 'Bitte Reifenart des neuen Radsatzes wählen.']);
    } else if (state.context && String(state.tire_type).toLowerCase() === String(state.context.tire_type || '').toLowerCase()) {
      issues.push([control('tire_type'), 'Der neue Radsatz muss sich vom eingelagerten Reifentyp unterscheiden.']);
    }
    if (blank(state.brand)) issues.push([control('brand'), 'Bitte Fahrzeugmarke wählen.']);
    if (blank(state.model)) issues.push([control('model'), 'Bitte Modell eingeben.']);
    return reportIssues(issues);
  }

  function validateStep3() {
    clearErrors();
    const issues = [];
    if (blank(state.tire_type)) issues.push([control('tire_type'), 'Bitte Reifenart wählen.']);
    if (blank(state.rim_type)) issues.push([control('rim_type'), 'Bitte Felgenart wählen.']);
    for (const axle of ['front', 'rear']) {
      const axleName = axle === 'front' ? 'Vorderachse' : 'Hinterachse';
      for (const key of SIZE_KEYS) {
        if (blank(state[axle][key])) {
          issues.push([control(axle + '.' + key), `Bitte ${SIZE_LABELS[key]} der ${axleName} wählen.`]);
        }
      }
      if (blank(state[axle + '_depth'])) {
        issues.push([control(axle + '_depth'), `Bitte Profiltiefe der ${axleName} eingeben.`]);
      }
    }
    return reportIssues(issues);
  }

  function validateStep4() {
    clearErrors();
    const issues = [];
    if (!employees.length) {
      setStatus('Noch kein aktiver Mitarbeiter angelegt. Bitte im Adminbereich einen Mitarbeiter anlegen.', true);
      return false;
    }
    for (const [key, label] of ACCESSORIES) {
      if (state[key].present === null) {
        issues.push([control(key + '.present'), `Bitte für ${label} ausdrücklich „Vorhanden“ oder „Nicht vorhanden“ wählen.`]);
      } else if (state[key].present === true && blank(state[key].location)) {
        issues.push([control(key + '.location'), `Bitte Lagerort für ${label} wählen.`]);
      }
    }
    if (blank(state.employee_id) || Number(state.employee_id) < 1) {
      issues.push([control('employee_id'), 'Bitte Mitarbeiter wählen.']);
    }
    return reportIssues(issues);
  }

  function reportIssues(issues) {
    if (!issues.length) return true;
    let first = null;
    for (const [target, message] of issues) {
      if (!target) continue;
      markError(target, message);
      if (!first) first = target;
    }
    setStatus('Bitte die markierten Felder prüfen.', true);
    first?.focus();
    return false;
  }

  function handleNext() {
    if (saving) return;
    if (!optionsReady) {
      setStatus('Auswahllisten werden noch geladen.', true);
      return;
    }
    setStatus('');
    if (step === 1) {
      if (state.context || validateStep1()) {
        step = 2;
        render();
        focusStep();
      }
      return;
    }
    if (step === 2) {
      if (validateStep2()) {
        step = 3;
        render();
        focusStep();
      }
      return;
    }
    if (step === 3) {
      if (validateStep3()) {
        step = 4;
        render();
        focusStep();
      }
      return;
    }
    if (step === 4) {
      if (validateStep4()) {
        step = 5;
        render();
        focusStep();
      }
      return;
    }
    if (step === 5) save();
  }

  function handleBack() {
    if (saving) return;
    setStatus('');
    if (step > 1) {
      step--;
      render();
      focusStep();
    }
  }

  function validateBeforeSave() {
    if (!state.context) {
      step = 1;
      render();
      focusStep();
      validateStep1();
      return false;
    }
    for (const candidate of [2, 3, 4]) {
      step = candidate;
      render();
      if (candidate === 2 && !validateStep2()) return false;
      if (candidate === 3 && !validateStep3()) return false;
      if (candidate === 4 && !validateStep4()) return false;
    }
    step = 5;
    render();
    return true;
  }

  function payload() {
    const accessory = key => ({
      present: state[key].present === true,
      location: state[key].present === true ? state[key].location : ''
    });
    return {
      area: state.area,
      number: Number(state.number),
      name: state.name.trim(),
      plate: state.plate.trim().toUpperCase(),
      brand: state.brand.trim(),
      model: state.model.trim(),
      tire_type: state.tire_type,
      rim_type: state.rim_type,
      front: { ...state.front },
      rear: { ...state.rear },
      front_depth: state.front_depth,
      rear_depth: state.rear_depth,
      hubcaps: accessory('hubcaps'),
      bolts: accessory('bolts'),
      lock: accessory('lock'),
      employee_id: Number(state.employee_id)
    };
  }

  function stepForField(name) {
    if (name === 'area' || name === 'number' || name === 'name' || name === 'plate') return 1;
    if (name === 'brand' || name === 'model' || name === 'tire_type') return 2;
    if (name === 'rim_type' || name === 'front_depth' || name === 'rear_depth') return 3;
    if (name.startsWith('front.') || name.startsWith('rear.')) return 3;
    if (name === 'employee_id' || /^(hubcaps|bolts|lock)\./.test(name)) return 4;
    return 5;
  }

  function applyServerErrors(fields) {
    clearErrors();
    let first = null;
    for (const [name, message] of Object.entries(fields || {})) {
      const target = control(name);
      if (!target) continue;
      markError(target, message);
      if (!first) first = target;
    }
    first?.focus();
  }

  function mergeAccessoryOptions(accessoryOptions) {
    for (const [key, values] of Object.entries(accessoryOptions || {})) {
      if (!options) options = {};
      options[key + '.location'] = Array.isArray(values) ? values : [];
      const target = control(key + '.location');
      if (target) {
        fillSelect(target, values, state[key]?.location || '', 'Bitte wählen');
      }
    }
  }

  async function save() {
    if (saving || !optionsReady) return;
    if (!validateBeforeSave()) return;
    saving = true;
    setStatus('Radwechsel wird gespeichert …');
    updateFooter();
    closeButton.disabled = true;
    const frozen = [...body.querySelectorAll('input,select,textarea,button')].map(control => [control, control.disabled]);
    for (const [control] of frozen) control.disabled = true;
    const currentLifecycle = lifecycle;
    try {
      const response = await fetch('/api/wheel-changes', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload())
      });
      let data = null;
      try {
        data = await response.json();
      } catch {
        data = null;
      }
      if (currentLifecycle !== lifecycle || !dialog.open) return;
      if (!response.ok) {
        const message = data?.error || 'Speichern fehlgeschlagen. Bitte Eingaben prüfen.';
        mergeAccessoryOptions(data?.accessory_options);
        if (response.status === 409) {
          state.context = null;
          step = 1;
          render();
          setStatus(message, true);
          const numberControl = control('number');
          if (numberControl) {
            markError(numberControl, message);
            numberControl.focus();
          }
          return;
        }
        const fields = data?.fields || {};
        const names = Object.keys(fields);
        let hiddenMessages = [];
        if (names.length) {
          const targetStep = Math.min(...names.map(stepForField));
          hiddenMessages = [...new Set(names
            .filter(name => stepForField(name) !== targetStep)
            .map(name => fields[name])
            .filter(Boolean))];
          step = targetStep;
          render();
          applyServerErrors(fields);
        }
        setStatus(hiddenMessages.length ? message + ' ' + hiddenMessages.join(' ') : message, true);
        return;
      }
      const place = textOr(data?.place, placeText());
      const confirmation = document.getElementById('storage-confirmation');
      const message = `Radwechsel auf ${place} gespeichert (Testversion). Über die Schnellsuche auffindbar.`;
      if (confirmation) {
        confirmation.textContent = message;
        confirmation.hidden = false;
      }
      dirty = false;
      window.dispatchEvent(new Event('workshop-data-changed'));
      dialog.close();
      const search = document.getElementById('search');
      if (search && search.value.trim()) search.dispatchEvent(new Event('input'));
    } catch {
      if (currentLifecycle !== lifecycle || !dialog.open) return;
      setStatus('Keine Speicherbestätigung erhalten. Bitte zuerst in der Schnellsuche prüfen, ob der Radwechsel gespeichert wurde. Ihre Eingaben bleiben erhalten.', true);
    } finally {
      if (currentLifecycle !== lifecycle || !dialog.open) return;
      saving = false;
      for (const [control, wasDisabled] of frozen) {
        if (control.isConnected) control.disabled = wasDisabled;
      }
      closeButton.disabled = false;
      updateFooter();
    }
  }

  function requestClose() {
    if (saving) return;
    if (dirty && !window.confirm('Radwechsel abbrechen? Alle Eingaben gehen verloren.')) return;
    dialog.close();
  }

  function resetWizard() {
    lifecycle++;
    contextGeneration++;
    searchGeneration++;
    clearTimeout(searchTimer);
    contextAbort?.abort();
    searchAbort?.abort();
    options = null;
    employees = [];
    optionsReady = false;
    saving = false;
    dirty = false;
    closeButton.disabled = false;
    step = 1;
    state = freshState();
    searchQuery = '';
    searchResults = [];
    progress.replaceChildren();
    body.replaceChildren();
    setStatus('');
    updateFooter();
  }

  backButton.addEventListener('click', handleBack);
  nextButton.addEventListener('click', handleNext);
  closeButton.addEventListener('click', requestClose);
  body.addEventListener('input', handleControlUpdate);
  body.addEventListener('change', handleControlUpdate);
  body.addEventListener('click', event => {
    const edit = event.target.closest('.wizard-edit');
    if (!edit) return;
    const target = Number(edit.dataset.goto);
    if (target >= 1 && target <= 5) {
      step = target;
      render();
      focusStep();
    }
  });
  dialog.addEventListener('cancel', event => {
    if (saving) {
      event.preventDefault();
      return;
    }
    if (dirty && !window.confirm('Radwechsel abbrechen? Alle Eingaben gehen verloren.')) event.preventDefault();
  });
  dialog.addEventListener('click', event => {
    if (event.target === dialog) requestClose();
  });
  dialog.addEventListener('close', resetWizard);

  window.openWheelWizard = async prefill => {
    if (dialog.open) return;
    resetWizard();
    const currentLifecycle = lifecycle;
    dirty = false;
    dialog.showModal();
    render();
    focusStep();
    setStatus('Auswahllisten werden geladen …');
    try {
      const [response, list] = await Promise.all([
        fetch('/api/storage/options', { cache: 'no-store' }),
        window.workshopEmployees?.load?.() || Promise.resolve([])
      ]);
      if (!response.ok) throw new Error('HTTP ' + response.status);
      const loaded = await response.json();
      if (currentLifecycle !== lifecycle || !dialog.open) return;
      options = loaded;
      employees = Array.isArray(list) ? list : [];
      optionsReady = true;
      render();
      setStatus('');
      focusStep();
      const match = /^(.+)\.(\d+)$/.exec(prefill?.place || '');
      if (match) {
        state.area = match[1];
        state.number = match[2];
        loadContext(match[1], match[2], null);
      }
    } catch {
      if (currentLifecycle !== lifecycle || !dialog.open) return;
      optionsReady = false;
      render();
      setStatus('Auswahllisten konnten nicht geladen werden. Bitte schließen und erneut öffnen.', true);
      updateFooter();
    }
  };
})();
