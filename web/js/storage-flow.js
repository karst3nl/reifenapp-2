// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(() => {
  const progress = document.getElementById('wizard-progress');
  const body = document.getElementById('wizard-body');
  const status = document.getElementById('wizard-status');
  const nextButton = document.getElementById('wizard-next');
  const backButton = document.getElementById('wizard-back');
  const footer = document.querySelector('.wizard-footer');
  if (!progress || !body || !status || !nextButton || !backButton || !footer) return;
  if (!window.Wizard || !window.PlacePicker) return;

  const {
    element: el,
    blank,
    textOr,
    makeSelect,
    controlLabel,
    setPath,
    clearErrors,
    markError,
    control,
    parsePlate,
    plateValue,
    safeReceiptUrl,
    clearPlaceParams,
    summaryCard,
    SIZE_KEYS
  } = window.Wizard.ui;

  const STEP_LABELS = ['Platz', 'Kunde/Fahrzeug', 'Reifengrößen', 'Zubehör/Mitarbeiter', 'Zusammenfassung'];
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

  function freshSize() {
    return { width: '', ratio: '', inches: '', load: '', speed: '' };
  }
  function freshAccessory() {
    return { present: null, location: '' };
  }
  function freshState() {
    return {
      place: null,
      name: '',
      plateDistrict: '',
      plateLetters: '',
      plateNumber: '',
      brand: '',
      model: '',
      tireType: '',
      rimType: '',
      withoutRims: false,
      front: freshSize(),
      rear: freshSize(),
      front_depth: '',
      rear_depth: '',
      hubcaps: freshAccessory(),
      bolts: freshAccessory(),
      lock: freshAccessory(),
      employee_id: '',
      notes: ''
    };
  }

  let state = freshState();
  let options = null;
  let employees = [];
  let optionsReady = false;
  let optionsLoading = false;
  let optionsError = '';
  let optionsPromise = null;
  let saving = false;

  const pickerContainer = el('div', { class: 'wizard-place-picker-host' });
  const picker = window.PlacePicker.create(pickerContainer, {
    kinds: ['free', 'reserved'],
    label: 'Freie oder reservierte Lagerplätze',
    emptyMessage: 'Keine freien oder reservierten Lagerplätze verfügbar.',
    onSelect: onPlaceSelected
  });

  const wizard = window.Wizard.create({
    steps: STEP_LABELS,
    progress,
    body,
    status,
    back: backButton,
    next: nextButton,
    footer,
    finalLabel: 'Einlagerung speichern',
    busyLabel: 'Wird gespeichert …',
    renderStep,
    validateStep,
    onFinish: save,
    onReset: resetFlow
  });

  function stepTitle(text) {
    return el('h2', { id: 'storage-step-title', class: 'wizard-step-title', tabindex: '-1', text });
  }
  function stepLead(text) {
    return el('p', { class: 'wizard-step-lead', text });
  }

  function placeText() {
    return state.place?.place || '';
  }

  function formatPlate() {
    if (blank(state.plateDistrict) && blank(state.plateLetters) && blank(state.plateNumber)) return '';
    return plateValue(state.plateDistrict, state.plateLetters, state.plateNumber);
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
    return 'Vorhanden' + (accessory.location ? ' · ' + accessory.location : '');
  }

  function employeeName() {
    const found = employees.find(item => String(item.id) === String(state.employee_id));
    return found?.name || '';
  }

  function inferVehicle(entry) {
    const brands = options?.brand || [];
    const car = String(entry?.car || '').trim();
    let brand = String(entry?.brand || '').trim();
    if (!brand && car) {
      brand = brands
        .filter(value => car.toLowerCase().startsWith(String(value).toLowerCase() + ' '))
        .sort((a, b) => b.length - a.length)[0] || '';
    }
    let model = String(entry?.model || '').trim();
    if (!model && car) {
      model = brand && car.toLowerCase().startsWith(brand.toLowerCase() + ' ')
        ? car.slice(brand.length).trim()
        : car;
    }
    return { brand, model };
  }

  function setPlateFromText(raw) {
    const parsed = parsePlate(raw, options?.plate_district || []);
    if (!parsed) {
      state.plateDistrict = '';
      state.plateLetters = '';
      state.plateNumber = '';
      return;
    }
    state.plateDistrict = parsed.district;
    state.plateLetters = parsed.letters;
    state.plateNumber = parsed.number;
  }

  function clearReservationFields() {
    state.name = '';
    state.plateDistrict = '';
    state.plateLetters = '';
    state.plateNumber = '';
    state.brand = '';
    state.model = '';
  }

  function onPlaceSelected(entry) {
    const previous = state.place;
    state.place = entry || null;
    if (!entry) {
      if (previous?.status === 'reserved') clearReservationFields();
      return;
    }
    if (entry.status === 'reserved') {
      state.name = String(entry.name || '');
      setPlateFromText(entry.plate || '');
      const vehicle = inferVehicle(entry);
      state.brand = vehicle.brand;
      state.model = vehicle.model;
    } else {
      if (previous?.status === 'reserved') clearReservationFields();
    }
    if (wizard && wizard.step === 0) wizard.setStep(1);
  }

  function renderOptionsState(section) {
    const box = el('div', { class: 'wizard-note' + (optionsError ? ' is-error' : '') });
    if (optionsLoading && !optionsReady) {
      box.append(el('p', { text: 'Auswahllisten werden geladen …' }));
      section.append(box);
      return;
    }
    box.append(el('p', { text: optionsError || 'Auswahllisten sind noch nicht geladen.' }));
    box.append(el('button', {
      type: 'button',
      class: 'wizard-button wizard-secondary',
      text: 'Auswahllisten erneut laden',
      'data-action': 'retry-options'
    }));
    section.append(box);
  }

  function renderStep0(section) {
    section.append(stepTitle('Lagerplatz wählen'));
    section.append(stepLead('Wählen Sie einen freien oder reservierten Lagerplatz. Belegte Plätze werden nicht angeboten.'));
    section.append(pickerContainer);
  }

  function renderStep1(section) {
    section.append(stepTitle('Kunde und Fahrzeug'));
    section.append(stepLead('Bitte Kunde, Kennzeichen und Fahrzeugdaten prüfen und ergänzen.'));
    if (!optionsReady) {
      renderOptionsState(section);
      return;
    }
    const reserved = state.place?.status === 'reserved';
    if (reserved) {
      const vehicle = inferVehicle(state.place);
      if (vehicle.brand && !state.brand) state.brand = vehicle.brand;
      if (vehicle.model && !state.model) state.model = vehicle.model;
      const note = el('div', { class: 'wizard-note is-reservation', role: 'status' });
      note.append(el('strong', { text: 'Reservierung wird in Einlagerung umgewandelt.' }));
      note.append(el('p', { text: 'Kunde und Kennzeichen sind an die bestehende Reservierung gebunden und gesperrt.' }));
      section.append(note);
    }

    const card = el('div', { class: 'wizard-card' });
    const customer = el('div', { class: 'wizard-grid wizard-grid-2' });

    const nameInput = el('input', {
      name: 'name',
      'data-state': 'name',
      maxlength: '200',
      autocomplete: 'off',
      value: state.name,
      readonly: reserved,
      'data-autofocus': !reserved
    });
    customer.append(controlLabel('Kundenname *', nameInput, reserved ? 'Aus Reservierung übernommen.' : null));

    const plateGrid = el('div', { class: 'wizard-plate-grid' });
    const districtSelect = makeSelect('plate_district', options.plate_district || [], state.plateDistrict);
    districtSelect.dataset.state = 'plateDistrict';
    districtSelect.disabled = reserved;
    const lettersInput = el('input', {
      name: 'plate_letters',
      'data-state': 'plateLetters',
      maxlength: '2',
      placeholder: 'AB',
      autocomplete: 'off',
      autocapitalize: 'characters',
      value: state.plateLetters,
      readonly: reserved
    });
    const numberInput = el('input', {
      name: 'plate_number',
      'data-state': 'plateNumber',
      maxlength: '5',
      placeholder: '123',
      autocomplete: 'off',
      autocapitalize: 'characters',
      value: state.plateNumber,
      readonly: reserved
    });
    plateGrid.append(
      controlLabel('Landkreis *', districtSelect),
      controlLabel('Buchstaben *', lettersInput),
      controlLabel('Nummer *', numberInput)
    );
    const plateField = el('div', { class: 'wizard-field wizard-plate-field' });
    plateField.append(el('span', { class: 'wizard-label', text: 'Kennzeichen *' }));
    plateField.append(plateGrid);
    plateField.append(el('span', {
      class: 'wizard-hint',
      text: reserved ? 'Aus Reservierung übernommen und gesperrt.' : 'Landkreis wählen, 1–2 Buchstaben und 1–4 Ziffern eingeben (optional E/H).'
    }));
    customer.append(plateField);
    card.append(customer);

    const vehicle = el('div', { class: 'wizard-grid wizard-grid-2' });
    vehicle.append(controlLabel('Fahrzeugmarke *', makeSelect('brand', options.brand || [], state.brand)));
    vehicle.append(controlLabel('Modell *', el('input', {
      name: 'model',
      'data-state': 'model',
      maxlength: '100',
      autocomplete: 'off',
      value: state.model,
      'data-autofocus': reserved
    })));
    const tireSelect = makeSelect('tire_type', options.tire_type || [], state.tireType);
    tireSelect.dataset.state = 'tireType';
    const rimSelect = makeSelect('rim_type', options.rim_type || [], state.rimType);
    rimSelect.dataset.state = 'rimType';
    rimSelect.disabled = state.withoutRims;
    vehicle.append(controlLabel('Reifenart *', tireSelect));
    vehicle.append(controlLabel(state.withoutRims ? 'Felgenart' : 'Felgenart *', rimSelect, state.withoutRims ? 'Ohne Felgen nicht erforderlich.' : null));
    card.append(vehicle);

    const rimless = el('div', { class: 'wizard-rimless' });
    const rimlessLabel = el('label', { class: 'wizard-confirm wizard-rimless-toggle' });
    const rimlessCheckbox = el('input', {
      type: 'checkbox',
      name: 'withoutRims',
      'data-state': 'withoutRims'
    });
    rimlessCheckbox.checked = state.withoutRims === true;
    rimlessLabel.append(rimlessCheckbox);
    rimlessLabel.append(el('span', { text: 'Ohne Felgen (nur 4 lose Reifen)' }));
    rimless.append(rimlessLabel);
    rimless.append(el('p', {
      class: 'wizard-hint',
      id: 'storage-rimless-hint',
      hidden: !state.withoutRims,
      text: 'Ohne Felgen: Es werden nur die vier losen Reifen eingelagert. Zubehör wie Radkappen, Radschrauben oder Felgenschloss ist dann nicht möglich.'
    }));
    card.append(rimless);
    section.append(card);
  }

  function renderAxle(axle, legend, copyButton) {
    const fieldset = el('fieldset', { class: 'wizard-axle' });
    fieldset.append(el('legend', { text: legend }));
    if (copyButton) {
      fieldset.append(el('button', {
        type: 'button',
        class: 'wizard-button wizard-secondary wizard-copy',
        text: 'Größen der Vorderachse übernehmen',
        'data-action': 'copy-front'
      }));
    }
    const grid = el('div', { class: 'wizard-size-grid' });
    for (const key of SIZE_KEYS) {
      const select = makeSelect(axle + '.' + key, options?.[key] || [], state[axle][key]);
      if (key === SIZE_KEYS[0]) select.dataset.autofocus = 'true';
      grid.append(controlLabel(SIZE_LABELS[key] + ' *', select, null, 'wizard-size-field'));
    }
    const depth = makeSelect(axle + '_depth', options?.depth || [], state[axle + '_depth']);
    grid.append(controlLabel('Profiltiefe (mm) *', depth, null, 'wizard-size-field'));
    fieldset.append(grid);
    return fieldset;
  }

  function renderStep2(section) {
    section.append(stepTitle('Reifengrößen erfassen'));
    section.append(stepLead('Bitte Reifengröße und Profiltiefe beider Achsen vollständig erfassen.'));
    if (!optionsReady) {
      renderOptionsState(section);
      return;
    }
    section.append(renderAxle('front', 'Vorderachse *', false));
    section.append(renderAxle('rear', 'Hinterachse *', true));
    section.append(el('p', {
      class: 'wizard-hint',
      text: 'Die Profiltiefe der Hinterachse wird nicht automatisch übernommen und muss separat gemessen werden.'
    }));
  }

  function renderStep3(section) {
    section.append(stepTitle('Zubehör und Mitarbeiter'));
    section.append(stepLead('Bitte für jeden Punkt angeben, ob er vorhanden ist. Bei vorhandenem Zubehör ist ein Lagerort Pflicht.'));
    if (!optionsReady) {
      renderOptionsState(section);
      return;
    }
    const rimless = state.withoutRims === true;
    if (rimless) {
      const note = el('div', { class: 'wizard-note is-warning', role: 'status' });
      note.append(el('strong', { text: 'Ohne Felgen' }));
      note.append(el('p', { text: 'Es werden nur die vier losen Reifen eingelagert. Radkappen, Radschrauben/Muttern und Felgenschloss sind nicht möglich.' }));
      section.append(note);
    }
    const presence = options.accessory_presence || ['Vorhanden', 'Nicht vorhanden'];
    const presentLabel = presence.find(value => /^vorhanden$/i.test(String(value).trim())) || presence[0] || 'Vorhanden';
    const absentLabel = presence.find(value => /nicht/i.test(String(value))) || presence[1] || 'Nicht vorhanden';

    const form = el('div', { class: 'wizard-accessory-grid' });
    for (const [key, label] of ACCESSORIES) {
      const card = el('fieldset', { class: 'wizard-accessory-card' });
      card.append(el('legend', { text: label + (rimless ? '' : ' *') }));
      const presenceSelect = el('select', { name: key + '.present', 'data-state': key + '.present', 'data-bool': 'true' });
      presenceSelect.append(new Option(rimless ? 'Nicht vorhanden' : 'Bitte wählen', ''));
      presenceSelect.append(new Option(presentLabel, 'true'));
      presenceSelect.append(new Option(absentLabel, 'false'));
      presenceSelect.value = rimless ? 'false' : state[key].present === true ? 'true' : state[key].present === false ? 'false' : '';
      presenceSelect.disabled = rimless;
      const locationSelect = makeSelect(key + '.location', options[key + '.location'] || [], state[key].location);
      locationSelect.disabled = rimless || state[key].present !== true;
      card.append(controlLabel(rimless ? 'Vorhanden?' : 'Vorhanden? *', presenceSelect));
      card.append(controlLabel(rimless ? 'Lagerort' : 'Lagerort *', locationSelect));
      form.append(card);
    }
    section.append(form);

    const bottom = el('div', { class: 'wizard-grid wizard-grid-2' });
    const employeeSelect = el('select', { name: 'employee_id', 'data-state': 'employee_id' });
    if (window.workshopEmployees?.fill) window.workshopEmployees.fill(employeeSelect, employees);
    else {
      employeeSelect.append(new Option('Bitte wählen', ''));
      for (const employee of employees) employeeSelect.add(new Option(employee.name, String(employee.id)));
    }
    if (state.employee_id) employeeSelect.value = String(state.employee_id);
    employeeSelect.disabled = !employees.length;
    bottom.append(controlLabel('Mitarbeiter *', employeeSelect, employees.length ? null : 'Noch kein aktiver Mitarbeiter angelegt.'));
    const notes = el('textarea', {
      name: 'notes',
      'data-state': 'notes',
      maxlength: '2000',
      rows: '2'
    });
    notes.value = state.notes;
    bottom.append(controlLabel('Hinweise (optional)', notes));
    section.append(bottom);
    if (!employees.length) {
      section.append(el('p', {
        class: 'wizard-note is-error',
        text: 'Noch kein aktiver Mitarbeiter angelegt. Bitte im Adminbereich unter Mitarbeiter einen Mitarbeiter anlegen.'
      }));
    }
  }

  function renderStep4(section) {
    section.append(stepTitle('Prüfen und speichern'));
    section.append(stepLead('Bitte alle Angaben prüfen. Mit „Einlagerung speichern“ wird der Vorgang abgeschlossen.'));
    if (!optionsReady) {
      renderOptionsState(section);
      return;
    }
    if (state.place?.status === 'reserved') {
      const note = el('div', { class: 'wizard-note is-reservation', role: 'status' });
      note.append(el('strong', { text: 'Reservierung wird in Einlagerung umgewandelt.' }));
      note.append(el('p', { text: 'Kunde und Kennzeichen bleiben an die Reservierung gebunden.' }));
      section.append(note);
    }
    const summary = el('div', { class: 'wizard-summary' });

    summary.append(summaryCard('Platz und Kunde', 0, [
      ['Lagerplatz', el('span', { class: 'place-badge', text: textOr(placeText(), 'Nicht gewählt') })],
      ['Kunde', state.name],
      ['Kennzeichen', formatPlate()],
      ['Fahrzeug', [state.brand, state.model].filter(Boolean).join(' '), true]
    ]));
    summary.append(summaryCard('Reifen und Felgen', 1, [
      ['Marke', state.brand],
      ['Modell', state.model],
      ['Reifenart', state.tireType],
      ['Felgenart', state.withoutRims ? 'Ohne Felgen (nur Reifen)' : state.rimType]
    ]));
    summary.append(summaryCard('Vorderachse', 2, [
      ['Größe', formatSize(state.front)],
      ['Profiltiefe', formatDepth(state.front_depth)]
    ]));
    summary.append(summaryCard('Hinterachse', 2, [
      ['Größe', formatSize(state.rear)],
      ['Profiltiefe', formatDepth(state.rear_depth)]
    ]));
    summary.append(summaryCard('Zubehör und Mitarbeiter', 3, [
      ...ACCESSORIES.map(([key, label]) => [label, state.withoutRims ? 'Nicht vorhanden' : accessoryText(state[key])]),
      ['Mitarbeiter', employeeName() || 'Nicht gewählt'],
      ['Hinweise', state.notes || 'Keine', true]
    ]));
    section.append(summary);
  }

  function renderStep(index) {
    const section = el('section', { class: 'wizard-step', 'aria-labelledby': 'storage-step-title' });
    if (index === 0) renderStep0(section);
    else if (index === 1) renderStep1(section);
    else if (index === 2) renderStep2(section);
    else if (index === 3) renderStep3(section);
    else renderStep4(section);
    return section;
  }

  function plateIssues() {
    const issues = [];
    const districts = options?.plate_district || [];
    if (blank(state.plateDistrict) || (districts.length && !districts.includes(state.plateDistrict))) {
      issues.push({ name: 'plate_district', message: 'Bitte Landkreis wählen.' });
    }
    if (!/^[A-Za-zÄÖÜäöü]{1,2}$/.test(String(state.plateLetters || '').trim())) {
      issues.push({ name: 'plate_letters', message: 'Bitte 1–2 Kennzeichen-Buchstaben eingeben.' });
    }
    if (!/^[1-9][0-9]{0,3}[EeHh]?$/.test(String(state.plateNumber || '').trim())) {
      issues.push({ name: 'plate_number', message: 'Bitte 1–4 Ziffern eingeben (optional E/H).' });
    }
    return issues;
  }

  function stepIssues(index) {
    const issues = [];
    if (index === 0) {
      if (!state.place) issues.push({ name: '', message: 'Bitte zuerst einen Lagerplatz auswählen.' });
      else if (!['free', 'reserved'].includes(state.place.status)) {
        issues.push({ name: '', message: 'Dieser Lagerplatz ist für eine Einlagerung nicht verfügbar.' });
      }
      return issues;
    }
    if (index === 1) {
      if (!optionsReady) {
        issues.push({ name: '', message: optionsLoading ? 'Auswahllisten werden noch geladen.' : 'Auswahllisten konnten nicht geladen werden. Bitte erneut versuchen.' });
        return issues;
      }
      if (blank(state.name)) issues.push({ name: 'name', message: 'Bitte Kundenname eingeben.' });
      issues.push(...plateIssues());
      if (blank(state.brand)) issues.push({ name: 'brand', message: 'Bitte Fahrzeugmarke wählen.' });
      if (blank(state.model)) issues.push({ name: 'model', message: 'Bitte Modell eingeben.' });
      if (blank(state.tireType)) issues.push({ name: 'tire_type', message: 'Bitte Reifenart wählen.' });
      if (!state.withoutRims && blank(state.rimType)) issues.push({ name: 'rim_type', message: 'Bitte Felgenart wählen.' });
      return issues;
    }
    if (index === 2) {
      if (!optionsReady) {
        issues.push({ name: '', message: 'Auswahllisten konnten nicht geladen werden.' });
        return issues;
      }
      for (const axle of ['front', 'rear']) {
        const axleName = axle === 'front' ? 'Vorderachse' : 'Hinterachse';
        for (const key of SIZE_KEYS) {
          if (blank(state[axle][key])) issues.push({ name: axle + '.' + key, message: 'Bitte ' + SIZE_LABELS[key] + ' der ' + axleName + ' wählen.' });
        }
        if (blank(state[axle + '_depth'])) issues.push({ name: axle + '_depth', message: 'Bitte Profiltiefe der ' + axleName + ' wählen.' });
      }
      return issues;
    }
    if (index === 3) {
      if (!state.withoutRims) {
        for (const [key, label] of ACCESSORIES) {
          if (state[key].present === null) {
            issues.push({ name: key + '.present', message: 'Bitte für ' + label + ' „Vorhanden“ oder „Nicht vorhanden“ wählen.' });
          } else if (state[key].present === true && blank(state[key].location)) {
            issues.push({ name: key + '.location', message: 'Bitte Lagerort für ' + label + ' wählen.' });
          }
        }
      }
      if (blank(state.employee_id)) issues.push({ name: 'employee_id', message: 'Bitte Mitarbeiter wählen.' });
      return issues;
    }
    return issues;
  }

  function applyIssues(issues) {
    let first = null;
    for (const issue of issues) {
      const target = issue.name ? control(body, issue.name) : null;
      if (target) {
        markError(target, issue.message);
        if (!first) first = target;
      }
    }
    wizard.setStatus(first ? 'Bitte die markierten Felder prüfen.' : (issues[0]?.message || 'Bitte Angaben prüfen.'), true);
    first?.focus();
  }

  function validateStep(index) {
    clearErrors(body);
    const issues = stepIssues(index);
    if (!issues.length) return true;
    applyIssues(issues);
    return false;
  }

  function firstInvalidStep() {
    for (let index = 0; index < 5; index++) {
      const issues = stepIssues(index);
      if (issues.length) return { step: index, issues };
    }
    return null;
  }

  function handleControlUpdate(event) {
    const target = event.target;
    if (!(target instanceof HTMLElement) || !target.dataset.state) return;
    let value;
    if (target.type === 'checkbox') value = target.checked;
    else if (target.dataset.bool === 'true') value = target.value === '' ? null : target.value === 'true';
    else value = target.value;
    setPath(state, target.dataset.state, value);
    if (target.hasAttribute('aria-invalid')) window.Wizard.ui.clearError(target);
    if (target.dataset.state === 'withoutRims') applyRimlessToggle();
    const accessory = /^(hubcaps|bolts|lock)\.present$/.exec(target.dataset.state);
    if (accessory) syncAccessoryField(accessory[1]);
  }

  function applyRimlessToggle() {
    if (state.withoutRims) {
      state.rimType = '';
      for (const [key] of ACCESSORIES) state[key] = { present: false, location: '' };
    } else {
      for (const [key] of ACCESSORIES) state[key] = freshAccessory();
    }
    const rimControl = control(body, 'rim_type');
    if (rimControl) {
      rimControl.disabled = state.withoutRims;
      if (state.withoutRims) {
        rimControl.value = '';
        window.Wizard.ui.clearError(rimControl);
      }
      const rimLabel = rimControl.closest('.wizard-field')?.querySelector('.wizard-label');
      if (rimLabel) rimLabel.textContent = state.withoutRims ? 'Felgenart' : 'Felgenart *';
    }
    const hint = document.getElementById('storage-rimless-hint');
    if (hint) hint.hidden = !state.withoutRims;
    wizard.setStatus(state.withoutRims ? 'Ohne Felgen: Es werden nur die vier losen Reifen eingelagert.' : '');
  }

  function syncAccessoryField(key) {
    const locationControl = control(body, key + '.location');
    if (!locationControl) return;
    if (state[key].present === true) {
      locationControl.disabled = false;
      if (state[key].location) locationControl.value = state[key].location;
    } else {
      locationControl.disabled = true;
      locationControl.value = '';
      state[key].location = '';
      window.Wizard.ui.clearError(locationControl);
    }
  }

  function copyFrontSizes() {
    for (const key of SIZE_KEYS) {
      state.rear[key] = state.front[key];
      const target = control(body, 'rear.' + key);
      if (target) {
        target.value = state.front[key];
        window.Wizard.ui.clearError(target);
      }
    }
    wizard.setStatus('Größen der Vorderachse übernommen. Profiltiefe der Hinterachse bitte separat eingeben.');
  }

  function stepForField(name) {
    if (name === 'area' || name === 'number') return 0;
    if (['name', 'plate', 'brand', 'model', 'tire_type', 'rim_type', 'without_rims'].includes(name)) return 1;
    if (name === 'front_depth' || name.startsWith('front.')) return 2;
    if (name === 'rear_depth' || name.startsWith('rear.')) return 2;
    return 3;
  }

  function mergeAccessoryOptions(accessoryOptions) {
    if (!accessoryOptions) return;
    if (!options) options = {};
    for (const [key, values] of Object.entries(accessoryOptions)) {
      options[key + '.location'] = Array.isArray(values) ? values : [];
    }
  }

  function applyServerErrors(fields) {
    let firstStep = null;
    for (const name of Object.keys(fields || {})) {
      if (!fields[name]) continue;
      const targetStep = stepForField(name);
      if (firstStep === null || targetStep < firstStep) firstStep = targetStep;
    }
    if (firstStep !== null) wizard.setStep(firstStep);
    let first = null;
    for (const [name, message] of Object.entries(fields || {})) {
      if (!message) continue;
      if (name === 'plate') {
        for (const fieldName of ['plate_district', 'plate_letters', 'plate_number']) {
          const target = control(body, fieldName);
          if (target) {
            markError(target, message);
            if (!first) first = target;
          }
        }
        continue;
      }
      const target = control(body, name);
      if (!target) continue;
      markError(target, message);
      if (!first) first = target;
    }
    first?.focus();
    const details = [...new Set(Object.values(fields || {}).filter(Boolean))].join(' ');
    wizard.setStatus('Bitte die markierten Felder prüfen.' + (details ? ' ' + details : ''), true);
  }

  function showSaveError(message) {
    const host = wizard.elements.body;
    host.querySelector('#storage-save-error')?.remove();
    const box = el('div', { class: 'wizard-save-error', id: 'storage-save-error', role: 'alert' });
    box.append(el('strong', { text: 'Speichern nicht möglich' }));
    box.append(el('p', { text: message }));
    host.prepend(box);
    box.scrollIntoView({ block: 'nearest' });
  }

  function payload() {
    const rimless = state.withoutRims === true;
    const accessory = key => rimless
      ? { present: false, location: '' }
      : {
          present: state[key].present === true,
          location: state[key].present === true ? state[key].location : ''
        };
    return {
      area: state.place?.area || '',
      number: Number(state.place?.number) || 0,
      name: state.name.trim(),
      plate: plateValue(state.plateDistrict, state.plateLetters, state.plateNumber),
      brand: state.brand.trim(),
      model: state.model.trim(),
      tire_type: state.tireType,
      rim_type: rimless ? '' : state.rimType,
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

  function resetFlow() {
    state = freshState();
    saving = false;
    picker.clear();
    picker.reload();
  }

  async function save() {
    if (saving) return false;
    const invalid = firstInvalidStep();
    if (invalid) {
      wizard.setStep(invalid.step);
      clearErrors(body);
      applyIssues(invalid.issues);
      return false;
    }
    saving = true;
    wizard.setStatus('Einlagerung wird gespeichert …');
    try {
      const response = await fetch('/api/storage', {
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
      if (!response.ok) {
        mergeAccessoryOptions(data?.accessory_options);
        const message = data?.error || 'Speichern fehlgeschlagen. Bitte Eingaben prüfen.';
        if (response.status === 409 && !data?.fields) {
          wizard.setStep(0);
          state.place = null;
          picker.clear();
          picker.reload();
          wizard.setStatus(message, true);
          showSaveError(message + ' Bitte einen anderen Lagerplatz wählen.');
          return false;
        }
        if (data?.fields && Object.keys(data.fields).length) {
          applyServerErrors(data.fields);
          showSaveError(message);
          return false;
        }
        wizard.setStatus(message, true);
        showSaveError(message);
        return false;
      }
      window.dispatchEvent(new Event('workshop-data-changed'));
      clearPlaceParams();
      const node = renderSuccess(data || {});
      saving = false;
      return { node };
    } catch {
      wizard.setStatus('Keine Speicherbestätigung erhalten. Bitte zuerst in der Schnellsuche prüfen, ob die Einlagerung gespeichert wurde. Ihre Eingaben bleiben erhalten.', true);
      showSaveError('Keine Speicherbestätigung erhalten. Bitte zuerst in der Schnellsuche prüfen, ob die Einlagerung gespeichert wurde. Ihre Eingaben bleiben erhalten.');
      return false;
    } finally {
      saving = false;
    }
  }

  function safeLabelUrl(value) {
    try {
      const url = new URL(String(value || ''), location.origin);
      if (url.origin !== location.origin || !url.pathname.startsWith('/api/labels/') || !url.pathname.endsWith('.pdf')) return '';
      return url.href;
    } catch {
      return '';
    }
  }

  function renderSuccess(data) {
    const section = el('section', { class: 'wizard-success', 'aria-labelledby': 'wizard-success-title' });
    section.append(el('span', { class: 'wizard-success-mark', 'aria-hidden': 'true', text: '✓' }));
    section.append(el('h2', { id: 'wizard-success-title', class: 'wizard-step-title', tabindex: '-1', text: 'Einlagerung gespeichert' }));
    section.append(el('p', { class: 'wizard-success-lead', text: 'Der Radsatz wurde eingelagert und der Vorgang gespeichert.' }));
    const meta = el('dl', { class: 'wizard-success-meta' });
    meta.append(window.Wizard.ui.dataRow('Lagerplatz', el('span', { class: 'place-badge', text: textOr(data.place, placeText()) })));
    meta.append(window.Wizard.ui.dataRow('Kunde', state.name));
    meta.append(window.Wizard.ui.dataRow('Kennzeichen', formatPlate()));
    meta.append(window.Wizard.ui.dataRow('Fahrzeug', [state.brand, state.model].filter(Boolean).join(' ')));
    meta.append(window.Wizard.ui.dataRow('Mitarbeiter', employeeName()));
    if (state.place?.status === 'reserved') meta.append(window.Wizard.ui.dataRow('Hinweis', 'Reservierung in Einlagerung umgewandelt'));
    section.append(meta);

    const pdfUrl = safeReceiptUrl(data.pdf_url);
    const labelUrl = safeLabelUrl(data.label_url);
    const note = el('p', { class: 'wizard-receipt', text: pdfUrl ? 'Der Vorgangsbeleg wurde erstellt.' : 'Es wurde kein PDF-Beleg zurückgegeben.' });
    section.append(note);
    if (data.label_job && window.LabelPrints?.watch) window.LabelPrints.watch(data.label_job, note);
    const actions = el('div', { class: 'wizard-success-actions' });
    if (pdfUrl) {
      actions.append(el('a', { class: 'wizard-button wizard-primary', href: pdfUrl, target: '_blank', rel: 'noopener noreferrer', text: 'Beleg als PDF öffnen' }));
    }
    if (labelUrl) {
      actions.append(el('a', { class: 'wizard-button wizard-secondary', href: labelUrl, target: '_blank', rel: 'noopener noreferrer', text: 'Etikett als PDF öffnen' }));
    }
    actions.append(el('button', { type: 'button', class: 'wizard-button wizard-secondary', text: 'Neuer Vorgang', onclick: () => wizard.reset() }));
    actions.append(el('a', { class: 'wizard-button wizard-secondary', href: '/', text: 'Zur Startseite' }));
    section.append(actions);
    return section;
  }

  async function loadOptions() {
    if (optionsLoading) return optionsPromise;
    optionsLoading = true;
    optionsError = '';
    if (wizard && !wizard.saved && wizard.step > 0) {
      wizard.render();
      wizard.setStatus('Auswahllisten werden geladen …');
    }
    optionsPromise = (async () => {
      try {
        const [response, list] = await Promise.all([
          fetch('/api/storage/options', { cache: 'no-store' }),
          window.workshopEmployees?.load?.() || Promise.resolve([])
        ]);
        if (!response.ok) throw new Error('Auswahllisten konnten nicht geladen werden.');
        options = await response.json();
        employees = Array.isArray(list) ? list : [];
        optionsReady = true;
        optionsError = '';
      } catch {
        optionsReady = false;
        optionsError = 'Auswahllisten konnten nicht geladen werden. Bitte Verbindung prüfen und erneut versuchen.';
      } finally {
        optionsLoading = false;
        if (wizard && !wizard.saved) {
          wizard.render();
          wizard.setStatus(optionsError, Boolean(optionsError));
        }
      }
    })();
    return optionsPromise;
  }

  body.addEventListener('input', handleControlUpdate);
  body.addEventListener('change', handleControlUpdate);
  body.addEventListener('click', event => {
    const edit = event.target.closest('.wizard-edit[data-goto]');
    if (edit) {
      wizard.setStep(Number(edit.dataset.goto));
      return;
    }
    const action = event.target.closest('[data-action]');
    if (!action) return;
    if (action.dataset.action === 'copy-front') copyFrontSizes();
    else if (action.dataset.action === 'retry-options') loadOptions();
  });

  loadOptions();
})();
