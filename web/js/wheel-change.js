'use strict';
(() => {
  const progress = document.getElementById('wheel-progress');
  const body = document.getElementById('wheel-body');
  const status = document.getElementById('wheel-status');
  const nextButton = document.getElementById('wheel-next');
  const backButton = document.getElementById('wheel-back');
  const footer = document.querySelector('.wheel-footer');
  if (!progress || !body || !status || !nextButton || !backButton || !footer) return;

  const STEP_LABELS = ['Platz suchen', 'Fahrzeug', 'Radsatz', 'Zubehör', 'Prüfen'];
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
  let optionsError = false;
  let loadingOptions = false;
  let saving = false;
  let saved = false;
  let dirty = false;
  let lifecycle = 0;
  let contextAbort = null;
  let contextGeneration = 0;
  let searchAbort = null;
  let searchTimer = null;
  let searchGeneration = 0;
  let searchQuery = '';
  let searchResults = [];
  const initialParams = new URLSearchParams(location.search);
  const deepLinkArea = String(initialParams.get('area') || '').trim();
  const deepLinkNumber = Number(initialParams.get('number'));
  let deepLinkPending = Boolean(deepLinkArea) && Number.isInteger(deepLinkNumber) && deepLinkNumber > 0;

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
      without_rims: false,
      front: freshSize(),
      rear: freshSize(),
      front_depth: '',
      rear_depth: '',
      hubcaps: freshAccessory(),
      bolts: freshAccessory(),
      lock: freshAccessory(),
      employee_id: '',
      notes: '',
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

  function controlLabel(text, control, hint, extraClass) {
    const label = element('label', { class: 'wheel-field' + (extraClass ? ' ' + extraClass : '') });
    label.append(element('span', { class: 'wheel-label', text }));
    label.append(control);
    if (hint) label.append(element('span', { class: 'wheel-hint', text: hint }));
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
    return 'wheel-error-' + (control.name || 'field').replace(/[^A-Za-z0-9_-]+/g, '-');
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
    const hint = document.getElementById('wheel-search-status');
    if (!hint) return;
    hint.textContent = message || '';
    hint.classList.toggle('is-error', Boolean(isError));
  }

  function markDirty() {
    if (saved) return;
    dirty = true;
  }

  function updateFooter() {
    footer.hidden = saved;
    backButton.disabled = saving || saved || step === 1 || !optionsReady;
    nextButton.disabled = saving || saved || !optionsReady;
    nextButton.textContent = saving ? 'Wird gespeichert …' : step === 5 ? 'Radwechsel speichern' : 'Weiter';
  }

  function renderProgress() {
    progress.replaceChildren();
    STEP_LABELS.forEach((label, index) => {
      const number = index + 1;
      const done = saved || number < step;
      const current = !saved && number === step;
      const item = element('li', {
        class: 'wheel-progress-item' + (done ? ' is-done' : '') + (current ? ' is-current' : ''),
        'aria-current': current ? 'step' : null
      });
      item.append(element('span', { class: 'wheel-step-number', 'aria-hidden': 'true', text: done ? '✓' : String(number) }));
      item.append(element('span', { class: 'wheel-step-label', text: label }));
      if (done) item.append(element('span', { class: 'visually-hidden', text: ' (erledigt)' }));
      progress.append(item);
    });
  }

  function render() {
    renderProgress();
    body.replaceChildren();
    let section;
    if (saved) section = renderSuccess();
    else if (step === 1) section = renderStep1();
    else if (step === 2) section = renderStep2();
    else if (step === 3) section = renderStep3();
    else if (step === 4) section = renderStep4();
    else section = renderStep5();
    body.append(section);
    updateFooter();
  }

  function focusStep() {
    if (saved) {
      document.getElementById('wheel-success-title')?.focus();
      return;
    }
    if (step === 1) {
      document.getElementById('wheel-search')?.focus();
      return;
    }
    body.querySelector('.wheel-step-title')?.focus();
  }

  function stepTitle(text, id) {
    return element('h2', {
      id: id || 'wheel-step-title',
      class: 'wheel-step-title',
      tabindex: '-1',
      text
    });
  }

  function stepLead(text) {
    return element('p', { class: 'wheel-step-lead', text });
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

  function accessoryText(accessory) {
    if (!accessory || typeof accessory.present !== 'boolean') return 'Nicht erfasst';
    if (!accessory.present) return 'Nicht vorhanden';
    const location = textOr(accessory.location, '');
    return 'Vorhanden' + (location ? ' · ' + location : '');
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

  function renderOptionsError() {
    const box = element('div', { class: 'wheel-options-error', role: 'alert' });
    box.append(element('p', {
      text: 'Auswahllisten konnten nicht geladen werden. Bitte Verbindung prüfen und erneut versuchen.'
    }));
    box.append(element('button', {
      type: 'button',
      class: 'wheel-button wheel-secondary',
      text: 'Auswahllisten erneut laden',
      onclick: loadOptions
    }));
    return box;
  }

  function renderStep1() {
    const section = element('section', { class: 'wheel-step wheel-step-search', 'aria-labelledby': 'wheel-step-title' });
    section.append(stepTitle('Lagerplatz finden'));
    section.append(stepLead('Suchen Sie nach Kunde, Kennzeichen oder Lagerplatz. Nur aktive Belegungen werden angeboten.'));

    if (optionsError) section.append(renderOptionsError());

    if (state.context) {
      const selected = element('div', { class: 'wheel-selected' });
      selected.append(element('span', { class: 'place-badge', text: textOr(state.context.place, placeText()) }));
      selected.append(element('span', {
        class: 'wheel-selected-text',
        text: [state.name, state.plate, state.car].filter(Boolean).join(' · ') || 'Belegung geladen'
      }));
      section.append(selected);
    }

    const panel = element('div', { class: 'wheel-search-panel' });
    const searchbox = element('div', { class: 'wheel-searchbox' });
    const searchInput = element('input', {
      id: 'wheel-search',
      type: 'search',
      autocomplete: 'off',
      spellcheck: 'false',
      placeholder: 'Kunde, Kennzeichen oder Lagerplatz …',
      'aria-label': 'Kunde, Kennzeichen oder Lagerplatz suchen',
      'aria-describedby': 'wheel-search-status',
      disabled: !optionsReady
    });
    searchInput.value = searchQuery;
    searchbox.append(searchInput);
    panel.append(searchbox);

    const searchHint = element('p', {
      id: 'wheel-search-status',
      class: 'wheel-search-hint',
      role: 'status',
      'aria-live': 'polite',
      text: 'Mindestens zwei Zeichen eingeben.'
    });
    panel.append(searchHint);

    const resultsHost = element('div', {
      id: 'wheel-search-results',
      class: 'wheel-results',
      role: 'group',
      'aria-label': 'Gefundene belegte Lagerplätze'
    });
    panel.append(resultsHost);
    section.append(panel);

    searchInput.addEventListener('input', onSearchInput);
    searchInput.addEventListener('keydown', event => {
      if (event.key !== 'Enter') return;
      event.preventDefault();
      if (searchResults.length) chooseResult(searchResults[0]);
    });

    if (searchResults.length) renderSearchResults(searchResults, resultsHost);
    const query = searchQuery.trim();
    if (query.length >= 2) {
      setSearchHint(searchResults.length
        ? `${searchResults.length} belegte${searchResults.length === 1 ? 'r Platz' : ' Plätze'} gefunden.`
        : 'Keine aktiven Belegungen gefunden.');
    } else if (query.length === 1) {
      setSearchHint('Mindestens zwei Zeichen eingeben.');
    }
    return section;
  }

  function renderStep2() {
    const context = state.context || {};
    const section = element('section', { class: 'wheel-step wheel-step-2', 'aria-labelledby': 'wheel-step-title' });
    section.append(stepTitle('Fahrzeug und Bestand prüfen'));
    section.append(stepLead('Bitte prüfen Sie den eingelagerten Radsatz und ergänzen Sie die Angaben für den neuen Satz.'));

    const split = element('div', { class: 'wheel-split' });

    const currentCard = element('article', { class: 'wheel-card wheel-current' });
    const cardHead = element('div', { class: 'wheel-card-head' });
    cardHead.append(element('span', { class: 'place-badge', text: textOr(context.place, placeText()) }));
    const identity = element('div', { class: 'wheel-identity' });
    identity.append(element('strong', { text: textOr(state.name, 'Ohne Kundenzuordnung') }));
    identity.append(element('small', {
      text: [state.plate, state.car].filter(Boolean).join(' · ') || 'Keine Fahrzeugangaben erfasst'
    }));
    cardHead.append(identity);
    currentCard.append(cardHead);

    const data = element('dl', { class: 'wheel-dl' });
    data.append(dataRow('Kunde', state.name));
    data.append(dataRow('Kennzeichen', state.plate));
    data.append(dataRow('Fahrzeug', state.car));
    data.append(dataRow('Reifenart', context.tire_type));
    data.append(dataRow('Felgenart', context.rim_type));
    data.append(dataRow('Vorderachse', formatSize(context.front)));
    data.append(dataRow('Hinterachse', formatSize(context.rear)));
    data.append(dataRow('Profiltiefe VA', formatDepth(context.front_depth)));
    data.append(dataRow('Profiltiefe HA', formatDepth(context.rear_depth)));
    currentCard.append(data);

    const accessories = element('div', { class: 'wheel-accessories', 'aria-label': 'Eingelagertes Zubehör' });
    for (const [key, label] of ACCESSORIES) {
      accessories.append(element('span', {
        class: 'wheel-accessory-chip',
        text: label + ': ' + accessoryText(context.accessories?.[key])
      }));
    }
    currentCard.append(accessories);
    split.append(currentCard);

    const newCard = element('article', { class: 'wheel-card wheel-new' });
    newCard.append(element('h3', { class: 'wheel-card-title', text: 'Neuer Radsatz' }));

    const recommendation = counterpart(context.tire_type);
    if (!recommendation) {
      const warning = element('p', {
        class: 'wheel-warning',
        text: `Für „${textOr(context.tire_type, 'unbekannt')}“ gibt es kein automatisches Gegenstück. Bitte die Reifenart des neuen Radsatzes auswählen.`
      });
      newCard.append(warning);
    }
    const tireSelect = makeSelect('tire_type', options?.tire_type || ['Sommer', 'Winter', 'Ganzjahr'], state.tire_type);
    newCard.append(controlLabel(
      'Reifenart des neuen Radsatzes *',
      tireSelect,
      recommendation
        ? `Automatisch als Gegenstück gesetzt: ${recommendation}. Bei Bedarf korrigieren.`
        : 'Bitte die Reifenart des neuen Radsatzes auswählen.',
      'wheel-field-tire'
    ));

    newCard.append(element('h3', { class: 'wheel-card-title wheel-vehicle-title', text: 'Fahrzeugangaben für den Beleg' }));
    const vehicle = element('div', { class: 'wheel-field-grid' });
    vehicle.append(controlLabel('Fahrzeugmarke *', makeSelect('brand', options?.brand || [], state.brand)));
    vehicle.append(controlLabel('Modell *', element('input', {
      name: 'model',
      'data-state': 'model',
      maxlength: '100',
      required: true,
      value: state.model
    })));
    newCard.append(vehicle);
    newCard.append(element('p', {
      class: 'wheel-hint',
      text: 'Marke und Modell sind aus dem Bestand übernommen und können hier korrigiert werden.'
    }));
    split.append(newCard);

    section.append(split);
    return section;
  }

  function renderAxle(axle, legend, front) {
    const fieldset = element('fieldset', {
      class: 'wheel-axle' + (front ? ' wheel-axle-front' : ' wheel-axle-rear')
    });
    fieldset.append(element('legend', { text: legend }));
    if (!front) {
      fieldset.append(element('button', {
        type: 'button',
        id: 'wheel-copy-front',
        class: 'wheel-button wheel-secondary wheel-copy',
        text: 'Größen der Vorderachse übernehmen',
        onclick: copySizesFromFront
      }));
    }
    const grid = element('div', { class: 'wheel-size-grid' });
    for (const key of SIZE_KEYS) {
      grid.append(controlLabel(SIZE_LABELS[key] + ' *', makeSelect(`${axle}.${key}`, options?.[key] || [], state[axle][key]), null, 'wheel-size-field'));
    }
    grid.append(controlLabel('Profiltiefe (mm) *', makeSelect(`${axle}_depth`, options?.depth || [], state[axle + '_depth']), null, 'wheel-size-field'));
    fieldset.append(grid);
    return fieldset;
  }

  function renderStep3() {
    const section = element('section', { class: 'wheel-step wheel-step-3', 'aria-labelledby': 'wheel-step-title' });
    section.append(stepTitle('Neuen Radsatz erfassen'));
    section.append(stepLead('Die Größen sind aus dem eingelagerten Satz vorbelegt. Profiltiefen bitte neu messen und eingeben.'));

    const meta = element('div', { class: 'wheel-meta-grid' });
    const storedType = String(state.context?.tire_type || '').trim();
    const tireTypes = (options?.tire_type || ['Sommer', 'Winter', 'Ganzjahr'])
      .filter(value => !storedType || String(value).toLowerCase() !== storedType.toLowerCase());
    meta.append(controlLabel(
      'Reifenart *',
      makeSelect('tire_type', tireTypes, state.tire_type),
      storedType ? `Aktuell eingelagert: ${storedType}. Der neue Satz braucht einen anderen Reifentyp.` : null
    ));
    const rimSelect = makeSelect('rim_type', options?.rim_type || [], state.rim_type);
    rimSelect.disabled = state.without_rims === true;
    meta.append(controlLabel(state.without_rims ? 'Felgenart' : 'Felgenart *', rimSelect, state.without_rims ? 'Ohne Felgen nicht erforderlich.' : null));

    const rimlessField = element('div', { class: 'wheel-field wheel-rimless-field' });
    const rimlessLabel = element('label', { class: 'wheel-check' });
    const rimlessCheckbox = element('input', {
      type: 'checkbox',
      name: 'without_rims',
      'data-state': 'without_rims',
      'aria-describedby': 'wheel-rimless-hint'
    });
    rimlessCheckbox.checked = state.without_rims === true;
    rimlessLabel.append(rimlessCheckbox);
    rimlessLabel.append(element('span', { text: 'Ohne Felgen (nur 4 lose Reifen)' }));
    rimlessField.append(rimlessLabel);
    rimlessField.append(element('p', {
      class: 'wheel-hint',
      id: 'wheel-rimless-hint',
      hidden: !state.without_rims,
      text: 'Nur die vier Reifen werden eingelagert; Zubehör entfällt.'
    }));
    meta.append(rimlessField);
    section.append(meta);

    const axles = element('div', { class: 'wheel-axle-grid' });
    axles.append(renderAxle('front', 'Vorderachse *', true));
    axles.append(renderAxle('rear', 'Hinterachse *', false));
    section.append(axles);

    section.append(element('p', {
      class: 'wheel-hint wheel-depth-hint',
      text: 'Die Profiltiefen werden nicht aus dem Bestand übernommen und sind Pflichtfelder.'
    }));
    return section;
  }

  function renderStep4() {
    const section = element('section', { class: 'wheel-step wheel-step-4', 'aria-labelledby': 'wheel-step-title' });
    const rimless = state.without_rims === true;
    section.append(stepTitle('Zubehör und Mitarbeiter'));
    section.append(stepLead(rimless
      ? 'Es werden nur vier lose Reifen eingelagert. Bitte den Mitarbeiter wählen.'
      : 'Bitte für jeden Punkt ausdrücklich angeben, ob er vorhanden ist. Bei vorhandenem Zubehör ist ein Lagerort Pflicht.'));

    if (rimless) {
      section.append(element('p', {
        class: 'wheel-rimless-note',
        role: 'status',
        text: 'Zubehörfelder sind deaktiviert.'
      }));
    }

    const presence = options?.accessory_presence || ['Vorhanden', 'Nicht vorhanden'];
    const presentLabel = presence.find(value => /^vorhanden$/i.test(String(value).trim())) || presence[0] || 'Vorhanden';
    const absentLabel = presence.find(value => /nicht/i.test(String(value))) || presence[1] || 'Nicht vorhanden';
    const form = element('div', { class: 'wheel-accessory-form' });

    for (const [key, label] of ACCESSORIES) {
      const fieldset = element('fieldset', { class: 'wheel-accessory-field' });
      fieldset.append(element('legend', { text: label + (rimless ? '' : ' *') }));
      const presenceSelect = element('select', {
        name: key + '.present',
        'data-state': key + '.present',
        'data-bool': 'true'
      });
      presenceSelect.append(new Option(rimless ? 'Nicht vorhanden' : 'Bitte wählen', ''));
      presenceSelect.append(new Option(presentLabel, 'true'));
      presenceSelect.append(new Option(absentLabel, 'false'));
      presenceSelect.value = rimless
        ? 'false'
        : state[key].present === true ? 'true' : state[key].present === false ? 'false' : '';
      presenceSelect.disabled = rimless;

      const locations = options?.[key + '.location'] || options?.accessory_locations?.[key] || [];
      const locationSelect = makeSelect(key + '.location', locations, state[key].location);
      locationSelect.disabled = rimless || state[key].present !== true;

      const grid = element('div', { class: 'wheel-accessory-grid' });
      grid.append(controlLabel(rimless ? 'Vorhanden?' : 'Vorhanden? *', presenceSelect));
      grid.append(controlLabel(rimless ? 'Lagerort' : 'Lagerort *', locationSelect));
      fieldset.append(grid);
      form.append(fieldset);
    }
    section.append(form);

    section.append(element('h3', { class: 'wheel-card-title wheel-employee-title', text: 'Mitarbeiter' }));
    if (!employees.length) {
      section.append(element('p', {
        class: 'wheel-warning',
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
    section.append(controlLabel('Mitarbeiter *', employeeSelect, null, 'wheel-employee-field'));

    const notes = element('textarea', {
      name: 'notes',
      'data-state': 'notes',
      maxlength: '2000',
      rows: '2'
    });
    notes.value = state.notes;
    section.append(controlLabel('Hinweise (optional)', notes, null, 'wheel-notes-field'));
    return section;
  }

  function summaryCard(title, gotoStep, rows) {
    const card = element('section', { class: 'wheel-summary-card' });
    const head = element('div', { class: 'wheel-summary-head' });
    head.append(element('h3', { text: title }));
    head.append(element('button', {
      type: 'button',
      class: 'wheel-edit',
      'data-goto': String(gotoStep),
      text: 'Bearbeiten',
      'aria-label': title + ' bearbeiten'
    }));
    card.append(head);
    const data = element('dl', { class: 'wheel-summary-dl' });
    for (const [term, value, wide] of rows) {
      const group = element('div', { class: wide ? 'is-wide' : null });
      group.append(element('dt', { text: term }));
      const definition = element('dd');
      definition.append(value instanceof Node ? value : textOr(value, 'Nicht erfasst'));
      group.append(definition);
      data.append(group);
    }
    card.append(data);
    return card;
  }

  function employeeName() {
    const found = employees.find(employee => String(employee.id) === String(state.employee_id));
    return found?.name || '';
  }

  function renderStep5() {
    const section = element('section', { class: 'wheel-step wheel-step-5', 'aria-labelledby': 'wheel-step-title' });
    section.append(stepTitle('Prüfen und speichern'));
    section.append(stepLead('Bitte alle Angaben prüfen. Mit „Radwechsel speichern“ wird der bisherige Satz auf diesem Lagerplatz ersetzt.'));

    const summary = element('div', { class: 'wheel-summary' });

    const placeRows = [
      ['Lagerplatz', element('span', { class: 'place-badge', text: placeText() })],
      ['Kunde', state.name],
      ['Kennzeichen', state.plate],
      ['Fahrzeug', state.car, true]
    ];
    summary.append(summaryCard('Platz und Fahrzeug', 1, placeRows));

    const wheelRows = [
      ['Reifenart', state.tire_type],
      ['Felgenart', state.without_rims ? 'Ohne Felgen (nur Reifen)' : state.rim_type],
      ['Marke', state.brand],
      ['Modell', state.model],
      ['Vorderachse', formatSize(state.front)],
      ['Profiltiefe VA', formatDepth(state.front_depth)],
      ['Hinterachse', formatSize(state.rear)],
      ['Profiltiefe HA', formatDepth(state.rear_depth)]
    ];
    summary.append(summaryCard('Neuer Radsatz', 3, wheelRows));

    const accessoryRows = ACCESSORIES.map(([key, label]) => [
      label,
      state.without_rims
        ? 'Nicht vorhanden'
        : state[key].present === true
          ? 'Vorhanden' + (state[key].location ? ' · ' + state[key].location : '')
          : state[key].present === false
            ? 'Nicht vorhanden'
            : 'Nicht erfasst'
    ]);
    accessoryRows.push(['Mitarbeiter', employeeName() || 'Nicht gewählt']);
    accessoryRows.push(['Hinweise', state.notes || 'Keine', true]);
    summary.append(summaryCard('Zubehör und Mitarbeiter', 4, accessoryRows));

    section.append(summary);
    return section;
  }

  function safeReceiptUrl(value){
    try{
      const url=new URL(String(value||''),location.origin);
      if(url.origin!==location.origin||!url.pathname.startsWith('/api/receipts/')||!url.pathname.endsWith('.pdf'))return '';
      return url.href;
    }catch{return ''}
  }

  function safeLabelUrl(value){
    try{
      const url=new URL(String(value||''),location.origin);
      if(url.origin!==location.origin||!url.pathname.startsWith('/api/labels/')||!url.pathname.endsWith('.pdf'))return '';
      return url.href;
    }catch{return ''}
  }

  function clearPlaceParams() {
    try {
      const url = new URL(location.href);
      if (!url.searchParams.has('area') && !url.searchParams.has('number')) return;
      url.searchParams.delete('area');
      url.searchParams.delete('number');
      history.replaceState(null, '', url.pathname + (url.search || '') + (url.hash || ''));
    } catch {
      // A stale URL is harmless after a completed wheel change.
    }
  }

  function startDeepLink() {
    if (!deepLinkPending || !optionsReady || saved) return;
    deepLinkPending = false;
    loadContext(deepLinkArea, deepLinkNumber);
  }

  function renderSuccess() {
    const section = element('section', { class: 'wheel-success', 'aria-labelledby': 'wheel-success-title' });
    section.append(element('span', { class: 'wheel-success-mark', 'aria-hidden': 'true', text: '✓' }));
    section.append(element('h2', {
      id: 'wheel-success-title',
      class: 'wheel-step-title',
      tabindex: '-1',
      text: 'Radwechsel gespeichert'
    }));
    section.append(element('p', {
      class: 'wheel-success-lead',
      text: 'Der neue Radsatz ist eingelagert und der Vorgang wurde gespeichert.'
    }));

    const meta = element('dl', { class: 'wheel-success-meta' });
    const placeRow = element('div');
    placeRow.append(element('dt', { text: 'Lagerplatz' }));
    const placeValue = element('dd');
    placeValue.append(element('span', { class: 'place-badge', text: textOr(placeText(), 'Unbekannt') }));
    placeRow.append(placeValue);
    meta.append(placeRow);
    meta.append(dataRow('Mitarbeiter', employeeName()));
    meta.append(dataRow('Reifenart', state.tire_type));
    meta.append(dataRow('Fahrzeug', state.car));
    section.append(meta);

    const receiptNote = element('p', {
      id: 'wheel-success-receipt',
      class: 'wheel-receipt',
      text: 'Der Vorgangsbeleg wurde erstellt.'
    });
    section.append(receiptNote);

    const pdfUrl = safeReceiptUrl(savedPdfUrl);
    const labelUrl = safeLabelUrl(savedLabelUrl);
    const actions = element('div', { class: 'wheel-success-actions' });
    if (pdfUrl) {
      actions.append(element('a', {
        class: 'wheel-button wheel-primary',
        href: pdfUrl,
        target: '_blank',
        rel: 'noopener noreferrer',
        text: 'Beleg als PDF öffnen'
      }));
    }
    if (labelUrl) {
      actions.append(element('a', {
        class: 'wheel-button wheel-secondary',
        href: labelUrl,
        target: '_blank',
        rel: 'noopener noreferrer',
        text: 'Etikett als PDF öffnen'
      }));
    }
    actions.append(element('button', {
      type: 'button',
      class: 'wheel-button wheel-secondary',
      text: 'Neuer Radwechsel',
      onclick: resetForNewWheelChange
    }));
    actions.append(element('a', {
      class: 'wheel-button wheel-secondary',
      href: '/',
      text: 'Zur Startseite'
    }));
    section.append(actions);

    if (pdfUrl && pendingReceipt) {
      try {
        pendingReceipt.complete(pdfUrl, receiptNote);
      } catch {
        // The visible PDF link above remains available.
      }
    } else if (pdfUrl) {
      receiptNote.append(document.createTextNode(' '));
      const link = element('a', {
        href: pdfUrl,
        target: '_blank',
        rel: 'noopener noreferrer',
        text: 'Beleg als PDF öffnen'
      });
      receiptNote.append(link);
    }
    if (!pdfUrl) receiptNote.textContent = 'Es wurde kein PDF-Beleg zurückgegeben.';
    if (savedLabelJob && !labelWatchStarted && window.LabelPrints?.watch) {
      labelWatchStarted = true;
      window.LabelPrints.watch(savedLabelJob, receiptNote);
    }
    return section;
  }

  function renderSearchResults(items, host, showEmpty) {
    host = host || document.getElementById('wheel-search-results');
    if (!host) return;
    host.replaceChildren();
    if (!items.length) {
      if (showEmpty !== false && searchQuery.trim().length >= 2) {
        host.append(element('p', {
          class: 'wheel-empty',
          text: 'Keine aktiven Belegungen gefunden. Bitte Schreibweise prüfen.'
        }));
      }
      return;
    }
    for (const item of items) {
      const button = element('button', { type: 'button', class: 'wheel-result' });
      button.append(element('span', { class: 'place-badge', text: item.place }));
      const main = element('span', { class: 'wheel-result-main' });
      main.append(element('strong', { text: textOr(item.name, 'Ohne Kundenzuordnung') }));
      main.append(element('small', {
        text: [item.plate, item.car].filter(Boolean).join(' · ') || 'Keine Fahrzeugangaben'
      }));
      button.append(main);
      button.addEventListener('click', () => chooseResult(item));
      host.append(button);
    }
  }

  function chooseResult(item) {
    const match = /^(.+)\.(\d+)$/.exec(item.place || '');
    if (!match) {
      setSearchHint('Der Lagerplatz konnte nicht gelesen werden. Bitte einen anderen Treffer wählen.', true);
      return;
    }
    loadContext(match[1], match[2], item);
  }

  function setSearchBusy(busy) {
    const host = document.getElementById('wheel-search-results');
    if (host) host.setAttribute('aria-busy', busy ? 'true' : 'false');
    body.querySelectorAll('.wheel-result').forEach(button => {
      button.disabled = busy;
    });
  }

  function onSearchInput(event) {
    const input = event.target;
    searchQuery = input.value;
    clearTimeout(searchTimer);
    searchAbort?.abort();
    const generation = ++searchGeneration;
    searchResults = [];
    const query = searchQuery.trim();
    if (!query) {
      renderSearchResults([]);
      setSearchHint('Mindestens zwei Zeichen eingeben.');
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
      if (step !== 1 || saved) return;
      searchAbort = new AbortController();
      try {
        const response = await fetch('/api/search?q=' + encodeURIComponent(query), {
          signal: searchAbort.signal,
          cache: 'no-store'
        });
        if (!response.ok) throw new Error('HTTP ' + response.status);
        const page = await response.json();
        if (generation !== searchGeneration || step !== 1 || saved) return;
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
          : 'Keine aktiven Belegungen gefunden. Bitte Schreibweise prüfen.');
      } catch (error) {
        if (error.name === 'AbortError' || generation !== searchGeneration) return;
        setSearchHint('Suche derzeit nicht verfügbar. Bitte Verbindung prüfen und erneut versuchen.', true);
        setStatus('Die Suche ist derzeit nicht erreichbar. Bitte Verbindung prüfen.', true);
      }
    }, 220);
  }

  function showContextError(httpStatus, data) {
    const message = data?.error
      || (!data
        ? 'Lagerplatzprüfung derzeit nicht verfügbar. Bitte Verbindung prüfen und erneut versuchen.'
        : httpStatus === 404
          ? 'Dieser Lagerplatz ist frei. Es ist kein Radsatz eingelagert.'
          : httpStatus === 409
            ? 'Dieser Lagerplatz ist reserviert. Ein Radwechsel ist erst nach einer Einlagerung möglich.'
            : httpStatus === 422
              ? 'Der Lagerplatz ist ungültig. Bitte einen Treffer aus der Suche wählen.'
              : 'Der Lagerplatz konnte nicht geprüft werden.');
    setSearchHint(message, true);
    setStatus(message, true);
    document.getElementById('wheel-search')?.focus();
  }

  async function loadContext(area, number, item) {
    const generation = ++contextGeneration;
    contextAbort?.abort();
    contextAbort = new AbortController();
    clearErrors();
    setStatus('Lagerplatz wird geprüft …');
    setSearchHint('Lagerplatz wird geprüft …');
    setSearchBusy(true);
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
      if (generation !== contextGeneration || saved) return;
      if (!response.ok) {
        showContextError(response.status, data);
        return;
      }
      applyContext(data, area, number, item);
    } catch (error) {
      if (error.name === 'AbortError' || generation !== contextGeneration) return;
      setSearchHint('Lagerplatzprüfung nicht möglich. Bitte Verbindung prüfen und erneut versuchen.', true);
      setStatus('Lagerplatzprüfung nicht möglich. Bitte Verbindung prüfen und erneut versuchen.', true);
    } finally {
      if (generation === contextGeneration) {
        setSearchBusy(false);
        updateFooter();
      }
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
    state.without_rims = data?.without_rims === true;
    state.rim_type = state.without_rims ? '' : resolveOption('rim_type', data?.rim_type);
    state.front = pickSize(data?.front);
    state.rear = pickSize(data?.rear);
    state.front_depth = '';
    state.rear_depth = '';
    state.notes = '';
    for (const [key] of ACCESSORIES) {
      state[key] = state.without_rims ? { present: false, location: '' } : freshAccessory();
    }
    const vehicle = inferVehicle(data, item);
    state.brand = vehicle.brand;
    state.model = vehicle.model;
    searchQuery = '';
    searchResults = [];
    markDirty();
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
    markDirty();
    setStatus('Größen der Vorderachse übernommen. Profiltiefe der Hinterachse bitte separat eingeben.');
  }

  function handleControlUpdate(event) {
    const target = event.target;
    if (!(target instanceof HTMLElement) || !target.dataset.state) return;
    markDirty();
    let value;
    if (target.type === 'checkbox') {
      value = target.checked;
    } else if (target.dataset.bool === 'true') {
      value = target.value === '' ? null : target.value === 'true';
    } else {
      value = target.value;
    }
    setPath(state, target.dataset.state, value);
    if (target.hasAttribute('aria-invalid')) clearError(target);
    if (status.classList.contains('is-error')) setStatus('');
    if (target.dataset.state === 'without_rims') {
      applyRimlessToggle();
      return;
    }
    const accessory = /^(hubcaps|bolts|lock)\.present$/.exec(target.dataset.state);
    if (accessory) syncAccessoryField(accessory[1]);
  }

  function applyRimlessToggle() {
    if (state.without_rims) {
      state.rim_type = '';
      for (const [key] of ACCESSORIES) state[key] = { present: false, location: '' };
    } else {
      for (const [key] of ACCESSORIES) state[key] = freshAccessory();
    }
    const rimControl = control('rim_type');
    if (rimControl) {
      rimControl.disabled = state.without_rims;
      if (state.without_rims) {
        rimControl.value = '';
        clearError(rimControl);
      }
      const rimLabel = rimControl.closest('.wheel-field')?.querySelector('.wheel-label');
      if (rimLabel) rimLabel.textContent = state.without_rims ? 'Felgenart' : 'Felgenart *';
    }
    const hint = document.getElementById('wheel-rimless-hint');
    if (hint) hint.hidden = !state.without_rims;
    setStatus(state.without_rims ? 'Ohne Felgen (nur 4 lose Reifen).' : '');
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
    else {
      const currentType = String(state.context?.tire_type || '').trim().toLowerCase();
      if (currentType && String(state.tire_type).trim().toLowerCase() === currentType) {
        issues.push([control('tire_type'), 'Der neue Radsatz muss sich vom eingelagerten Reifentyp unterscheiden.']);
      }
    }
    if (!state.without_rims && blank(state.rim_type)) issues.push([control('rim_type'), 'Bitte Felgenart wählen.']);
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
    if (!state.without_rims) {
      for (const [key, label] of ACCESSORIES) {
        if (state[key].present === null) {
          issues.push([control(key + '.present'), `Bitte für ${label} ausdrücklich „Vorhanden“ oder „Nicht vorhanden“ wählen.`]);
        } else if (state[key].present === true && blank(state[key].location)) {
          issues.push([control(key + '.location'), `Bitte Lagerort für ${label} wählen.`]);
        }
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
    if (saving || saved) return;
    if (!optionsReady) {
      setStatus('Auswahllisten werden noch geladen.', true);
      return;
    }
    setStatus('');
    if (step === 1) {
      if (validateStep1()) {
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
    if (saving || saved) return;
    setStatus('');
    if (step > 1) {
      step--;
      render();
      focusStep();
    }
  }

  function validateStep1() {
    if (state.context) return true;
    const hint = 'Bitte zuerst einen Lagerplatz über die Suche wählen.';
    setSearchHint(hint, true);
    setStatus(hint, true);
    document.getElementById('wheel-search')?.focus();
    return false;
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
    const rimless = state.without_rims === true;
    const accessory = key => rimless
      ? { present: false, location: '' }
      : {
          present: state[key].present === true,
          location: state[key].present === true ? state[key].location : ''
        };
    return {
      area: state.area,
      number: Number(state.number),
      name: state.name.trim(),
      plate: state.plate.trim().toUpperCase(),
      brand: state.brand.trim(),
      model: state.model.trim(),
      tire_type: state.tire_type,
      rim_type: rimless ? '' : state.rim_type,
      without_rims: rimless,
      front: { ...state.front },
      rear: { ...state.rear },
      front_depth: state.front_depth,
      rear_depth: state.rear_depth,
      hubcaps: accessory('hubcaps'),
      bolts: accessory('bolts'),
      lock: accessory('lock'),
      notes: state.notes,
      employee_id: Number(state.employee_id)
    };
  }

  function stepForField(name) {
    if (name === 'area' || name === 'number') return 1;
    if (name === 'name' || name === 'plate' || name === 'brand' || name === 'model' || name === 'tire_type') return 2;
    if (name === 'rim_type' || name === 'without_rims' || name === 'front_depth' || name === 'rear_depth') return 3;
    if (name.startsWith('front.') || name.startsWith('rear.')) return 3;
    if (name === 'employee_id' || name === 'notes' || /^(hubcaps|bolts|lock)\./.test(name)) return 4;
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

  let pendingReceipt = null;
  let savedPdfUrl = '';
  let savedLabelUrl = '';
  let savedLabelJob = null;
  let labelWatchStarted = false;

  function showSaveError(message) {
    const box = element('div', { class: 'wheel-save-error', role: 'alert' });
    box.append(element('strong', { text: 'Speichern nicht möglich' }));
    box.append(element('p', { text: message }));
    body.prepend(box);
    box.scrollIntoView({ block: 'nearest' });
  }

  function handleSaveError(httpStatus, data) {
    const message = data?.error || 'Speichern fehlgeschlagen. Bitte Eingaben prüfen.';
    mergeAccessoryOptions(data?.accessory_options);
    const fields = data?.fields || {};
    const names = Object.keys(fields).filter(name => Boolean(fields[name]));
    const detailMessages = [...new Set(Object.values(fields).filter(Boolean))];
    const fullMessage = detailMessages.length ? message + ' ' + detailMessages.join(' ') : message;
    if (!names.length && httpStatus === 409) {
      state.context = null;
      step = 1;
      render();
      setStatus(message + ' Bitte den Lagerplatz neu suchen.', true);
      setSearchHint(message, true);
      showSaveError(message + ' Bitte den Lagerplatz neu suchen.');
      focusStep();
      return;
    }
    if (names.length) {
      const targetStep = Math.min(...names.map(stepForField));
      const hiddenMessages = [...new Set(names
        .filter(name => stepForField(name) !== targetStep)
        .map(name => fields[name])
        .filter(Boolean))];
      step = targetStep;
      render();
      applyServerErrors(fields);
      setStatus(hiddenMessages.length ? fullMessage + ' ' + hiddenMessages.join(' ') : fullMessage, true);
      showSaveError(hiddenMessages.length ? fullMessage + ' ' + hiddenMessages.join(' ') : fullMessage);
      return;
    }
    setStatus(message, true);
    showSaveError(message);
  }

  async function save() {
    if (saving || saved || !optionsReady) return;
    if (!validateBeforeSave()) return;
    saving = true;
    setStatus('Radwechsel wird gespeichert …');
    updateFooter();
    const receipt = window.ReceiptTabs ? window.ReceiptTabs.prepare() : null;
    pendingReceipt = receipt;
    const frozen = [...body.querySelectorAll('input,select,textarea,button')].map(item => [item, item.disabled]);
    for (const [item] of frozen) item.disabled = true;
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
      if (currentLifecycle !== lifecycle || saved) {
        receipt?.cancel();
        return;
      }
      if (!response.ok) {
        receipt?.cancel();
        handleSaveError(response.status, data);
        return;
      }
      savedPdfUrl = typeof data?.pdf_url === 'string' ? data.pdf_url : '';
      savedLabelUrl = typeof data?.label_url === 'string' ? data.label_url : '';
      savedLabelJob = data?.label_job || null;
      labelWatchStarted = false;
      saved = true;
      dirty = false;
      window.dispatchEvent(new Event('workshop-data-changed'));
      clearPlaceParams();
      render();
      setStatus('');
      focusStep();
    } catch {
      receipt?.cancel();
      if (currentLifecycle !== lifecycle) return;
      setStatus('Keine Speicherbestätigung erhalten. Bitte zuerst in der Schnellsuche prüfen, ob der Radwechsel gespeichert wurde. Ihre Eingaben bleiben erhalten.', true);
      showSaveError('Keine Speicherbestätigung erhalten. Bitte zuerst in der Schnellsuche prüfen, ob der Radwechsel gespeichert wurde. Ihre Eingaben bleiben erhalten.');
    } finally {
      if (currentLifecycle !== lifecycle) return;
      saving = false;
      for (const [item, wasDisabled] of frozen) {
        if (item.isConnected) item.disabled = wasDisabled;
      }
      updateFooter();
      pendingReceipt = null;
    }
  }

  function resetForNewWheelChange() {
    lifecycle++;
    contextGeneration++;
    searchGeneration++;
    clearTimeout(searchTimer);
    contextAbort?.abort();
    searchAbort?.abort();
    state = freshState();
    step = 1;
    saving = false;
    saved = false;
    dirty = false;
    savedPdfUrl = '';
    savedLabelUrl = '';
    savedLabelJob = null;
    labelWatchStarted = false;
    pendingReceipt = null;
    searchQuery = '';
    searchResults = [];
    clearErrors();
    setStatus('');
    footer.hidden = false;
    render();
    focusStep();
  }

  async function loadOptions() {
    if (loadingOptions) return;
    loadingOptions = true;
    optionsError = false;
    render();
    setStatus('Auswahllisten werden geladen …');
    try {
      const [response, list] = await Promise.all([
        fetch('/api/storage/options', { cache: 'no-store' }),
        window.workshopEmployees?.load?.() || Promise.resolve([])
      ]);
      if (!response.ok) throw new Error('HTTP ' + response.status);
      options = await response.json();
      employees = Array.isArray(list) ? list : [];
      optionsReady = true;
      optionsError = false;
      setStatus('');
      if (step === 1 && !saved) {
        render();
        focusStep();
        startDeepLink();
        return;
      }
      updateFooter();
      startDeepLink();
    } catch {
      optionsReady = false;
      optionsError = true;
      setStatus('Auswahllisten konnten nicht geladen werden. Bitte erneut versuchen.', true);
      if (step === 1 && !saved) {
        render();
        focusStep();
        return;
      }
      updateFooter();
    } finally {
      loadingOptions = false;
    }
  }

  backButton.addEventListener('click', handleBack);
  nextButton.addEventListener('click', handleNext);
  body.addEventListener('input', handleControlUpdate);
  body.addEventListener('change', handleControlUpdate);
  body.addEventListener('click', event => {
    const edit = event.target.closest('.wheel-edit');
    if (!edit) return;
    const target = Number(edit.dataset.goto);
    if (target >= 1 && target <= 5) {
      step = target;
      render();
      focusStep();
    }
  });
  window.addEventListener('beforeunload', event => {
    if (!dirty || saved) return;
    event.preventDefault();
    event.returnValue = '';
  });

  render();
  updateFooter();
  loadOptions();
})();
