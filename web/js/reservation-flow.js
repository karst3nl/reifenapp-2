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
    clearErrors,
    markError,
    control,
    plateValue,
    safeReceiptUrl,
    clearPlaceParams,
    summaryCard
  } = window.Wizard.ui;

  const STEP_LABELS = ['Freier Platz', 'Kunde/Kennzeichen', 'Fahrzeug', 'Mitarbeiter', 'Zusammenfassung'];

  function freshState() {
    return {
      place: null,
      name: '',
      plateDistrict: '',
      plateLetters: '',
      plateNumber: '',
      brand: '',
      model: '',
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
    kinds: ['free'],
    label: 'Freie Lagerplätze',
    emptyMessage: 'Keine freien Lagerplätze verfügbar.',
    onSelect: entry => {
      state.place = entry || null;
      if (wizard && wizard.step === 0 && entry) wizard.setStep(1);
    }
  });

  const wizard = window.Wizard.create({
    steps: STEP_LABELS,
    progress,
    body,
    status,
    back: backButton,
    next: nextButton,
    footer,
    finalLabel: 'Reservierung speichern',
    busyLabel: 'Wird gespeichert …',
    renderStep,
    validateStep,
    onFinish: save,
    onReset: resetFlow
  });

  function stepTitle(text) {
    return el('h2', { id: 'reservation-step-title', class: 'wizard-step-title', tabindex: '-1', text });
  }
  function stepLead(text) {
    return el('p', { class: 'wizard-step-lead', text });
  }

  function formatPlate() {
    if (blank(state.plateDistrict) && blank(state.plateLetters) && blank(state.plateNumber)) return '';
    return plateValue(state.plateDistrict, state.plateLetters, state.plateNumber);
  }

  function employeeName() {
    const found = employees.find(item => String(item.id) === String(state.employee_id));
    return found?.name || '';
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
    section.append(stepTitle('Freien Lagerplatz wählen'));
    section.append(stepLead('Wählen Sie einen freien Lagerplatz. Belegte und reservierte Plätze werden nicht angeboten.'));
    section.append(pickerContainer);
  }

  function renderStep1(section) {
    section.append(stepTitle('Kunde und Kennzeichen'));
    section.append(stepLead('Bitte Kundenname und Kennzeichen erfassen.'));
    if (!optionsReady) {
      renderOptionsState(section);
      return;
    }
    const card = el('div', { class: 'wizard-card' });
    const grid = el('div', { class: 'wizard-grid wizard-grid-2' });
    grid.append(controlLabel('Kundenname *', el('input', {
      name: 'name',
      'data-state': 'name',
      maxlength: '200',
      autocomplete: 'off',
      value: state.name,
      'data-autofocus': true
    })));

    const plateGrid = el('div', { class: 'wizard-plate-grid' });
    const district = makeSelect('plate_district', options.plate_district || [], state.plateDistrict);
    district.dataset.state = 'plateDistrict';
    plateGrid.append(
      controlLabel('Landkreis *', district),
      controlLabel('Buchstaben *', el('input', {
        name: 'plate_letters',
        'data-state': 'plateLetters',
        maxlength: '2',
        placeholder: 'AB',
        autocomplete: 'off',
        autocapitalize: 'characters',
        value: state.plateLetters
      })),
      controlLabel('Nummer *', el('input', {
        name: 'plate_number',
        'data-state': 'plateNumber',
        maxlength: '5',
        placeholder: '123',
        autocomplete: 'off',
        autocapitalize: 'characters',
        value: state.plateNumber
      }))
    );
    const plateField = el('div', { class: 'wizard-field wizard-plate-field' });
    plateField.append(el('span', { class: 'wizard-label', text: 'Kennzeichen *' }));
    plateField.append(plateGrid);
    plateField.append(el('span', { class: 'wizard-hint', text: 'Landkreis wählen, 1–2 Buchstaben und 1–4 Ziffern eingeben (optional E/H).' }));
    grid.append(plateField);
    card.append(grid);
    section.append(card);
  }

  function renderStep2(section) {
    section.append(stepTitle('Fahrzeug'));
    section.append(stepLead('Bitte Marke und Modell des Fahrzeugs erfassen.'));
    if (!optionsReady) {
      renderOptionsState(section);
      return;
    }
    const card = el('div', { class: 'wizard-card' });
    const grid = el('div', { class: 'wizard-grid wizard-grid-2' });
    const brand = makeSelect('brand', options.brand || [], state.brand);
    brand.dataset.autofocus = 'true';
    grid.append(controlLabel('Fahrzeugmarke *', brand));
    grid.append(controlLabel('Modell *', el('input', {
      name: 'model',
      'data-state': 'model',
      maxlength: '100',
      autocomplete: 'off',
      value: state.model
    })));
    card.append(grid);
    section.append(card);
  }

  function renderStep3(section) {
    section.append(stepTitle('Mitarbeiter'));
    section.append(stepLead('Bitte den Mitarbeiter wählen, der die Reservierung erfasst.'));
    const card = el('div', { class: 'wizard-card' });
    const employeeSelect = el('select', { name: 'employee_id', 'data-state': 'employee_id' });
    if (window.workshopEmployees?.fill) window.workshopEmployees.fill(employeeSelect, employees);
    else {
      employeeSelect.append(new Option('Bitte wählen', ''));
      for (const employee of employees) employeeSelect.add(new Option(employee.name, String(employee.id)));
    }
    if (state.employee_id) employeeSelect.value = String(state.employee_id);
    employeeSelect.disabled = !employees.length;
    card.append(controlLabel('Mitarbeiter *', employeeSelect, employees.length ? null : 'Noch kein aktiver Mitarbeiter angelegt.'));
    const notes = el('textarea', {
      name: 'notes',
      'data-state': 'notes',
      maxlength: '2000',
      rows: '2'
    });
    notes.value = state.notes;
    card.append(controlLabel('Hinweise (optional)', notes));
    section.append(card);
    if (!employees.length) {
      section.append(el('p', {
        class: 'wizard-note is-error',
        text: 'Noch kein aktiver Mitarbeiter angelegt. Bitte im Adminbereich unter Mitarbeiter einen Mitarbeiter anlegen.'
      }));
    }
  }

  function renderStep4(section) {
    section.append(stepTitle('Prüfen und speichern'));
    section.append(stepLead('Bitte alle Angaben prüfen. Mit „Reservierung speichern“ wird der Platz reserviert.'));
    const summary = el('div', { class: 'wizard-summary' });
    summary.append(summaryCard('Lagerplatz', 0, [
      ['Lagerplatz', el('span', { class: 'place-badge', text: textOr(state.place?.place, 'Nicht gewählt') })]
    ]));
    summary.append(summaryCard('Kunde und Kennzeichen', 1, [
      ['Kunde', state.name],
      ['Kennzeichen', formatPlate()]
    ]));
    summary.append(summaryCard('Fahrzeug', 2, [
      ['Marke', state.brand],
      ['Modell', state.model]
    ]));
    summary.append(summaryCard('Mitarbeiter', 3, [
      ['Mitarbeiter', employeeName() || 'Nicht gewählt'],
      ['Hinweise', state.notes || 'Keine', true]
    ]));
    section.append(summary);
  }

  function renderStep(index) {
    const section = el('section', { class: 'wizard-step', 'aria-labelledby': 'reservation-step-title' });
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
      if (!state.place || state.place.status !== 'free') issues.push({ name: '', message: 'Bitte zuerst einen freien Lagerplatz auswählen.' });
      return issues;
    }
    if (index === 1) {
      if (!optionsReady) {
        issues.push({ name: '', message: optionsLoading ? 'Auswahllisten werden noch geladen.' : 'Auswahllisten konnten nicht geladen werden. Bitte erneut versuchen.' });
        return issues;
      }
      if (blank(state.name)) issues.push({ name: 'name', message: 'Bitte Kundenname eingeben.' });
      issues.push(...plateIssues());
      return issues;
    }
    if (index === 2) {
      if (!optionsReady) {
        issues.push({ name: '', message: 'Auswahllisten konnten nicht geladen werden.' });
        return issues;
      }
      if (blank(state.brand)) issues.push({ name: 'brand', message: 'Bitte Fahrzeugmarke wählen.' });
      if (blank(state.model)) issues.push({ name: 'model', message: 'Bitte Modell eingeben.' });
      return issues;
    }
    if (index === 3) {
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
    for (let index = 0; index < 4; index++) {
      const issues = stepIssues(index);
      if (issues.length) return { step: index, issues };
    }
    return null;
  }

  function handleControlUpdate(event) {
    const target = event.target;
    if (!(target instanceof HTMLElement) || !target.dataset.state) return;
    setPathValue(target.dataset.state, target.value);
    if (target.hasAttribute('aria-invalid')) window.Wizard.ui.clearError(target);
  }

  function setPathValue(path, value) {
    state[path] = value;
  }

  function stepForField(name) {
    if (name === 'area' || name === 'number') return 0;
    if (name === 'name' || name === 'plate') return 1;
    if (name === 'brand' || name === 'model') return 2;
    return 3;
  }

  function applyServerErrors(fields) {
    let firstStep = null;
    for (const name of Object.keys(fields || {})) {
      if (!fields[name]) continue;
      const targetStep = stepForField(name);
      if (firstStep === null || targetStep < firstStep) firstStep = targetStep;
    }
    if (firstStep !== null) wizard.setStep(firstStep);
    wizard.render();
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
    host.querySelector('#reservation-save-error')?.remove();
    const box = el('div', { class: 'wizard-save-error', id: 'reservation-save-error', role: 'alert' });
    box.append(el('strong', { text: 'Speichern nicht möglich' }));
    box.append(el('p', { text: message }));
    host.prepend(box);
    box.scrollIntoView({ block: 'nearest' });
  }

  function payload() {
    return {
      area: state.place?.area || '',
      number: Number(state.place?.number) || 0,
      name: state.name.trim(),
      plate: formatPlate(),
      brand: state.brand.trim(),
      model: state.model.trim(),
      employee_id: Number(state.employee_id),
      notes: state.notes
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
    wizard.setStatus('Reservierung wird gespeichert …');
    try {
      const response = await fetch('/api/reservations', {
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
        const message = data?.error || 'Reservierung fehlgeschlagen. Bitte Eingaben prüfen.';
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
      wizard.setStatus('Keine Speicherbestätigung erhalten. Bitte zuerst in der Schnellsuche prüfen, ob die Reservierung gespeichert wurde. Ihre Eingaben bleiben erhalten.', true);
      showSaveError('Keine Speicherbestätigung erhalten. Bitte zuerst in der Schnellsuche prüfen, ob die Reservierung gespeichert wurde. Ihre Eingaben bleiben erhalten.');
      return false;
    } finally {
      saving = false;
    }
  }

  function renderSuccess(data) {
    const section = el('section', { class: 'wizard-success', 'aria-labelledby': 'wizard-success-title' });
    section.append(el('span', { class: 'wizard-success-mark', 'aria-hidden': 'true', text: '✓' }));
    section.append(el('h2', { id: 'wizard-success-title', class: 'wizard-step-title', tabindex: '-1', text: 'Reservierung gespeichert' }));
    section.append(el('p', { class: 'wizard-success-lead', text: 'Der Lagerplatz wurde für den Kunden reserviert.' }));
    const meta = el('dl', { class: 'wizard-success-meta' });
    meta.append(window.Wizard.ui.dataRow('Lagerplatz', el('span', { class: 'place-badge', text: textOr(data.place, state.place?.place) })));
    meta.append(window.Wizard.ui.dataRow('Kunde', state.name));
    meta.append(window.Wizard.ui.dataRow('Kennzeichen', formatPlate()));
    meta.append(window.Wizard.ui.dataRow('Fahrzeug', [state.brand, state.model].filter(Boolean).join(' ')));
    meta.append(window.Wizard.ui.dataRow('Mitarbeiter', employeeName()));
    section.append(meta);

    const pdfUrl = safeReceiptUrl(data.pdf_url);
    section.append(el('p', { class: 'wizard-receipt', text: pdfUrl ? 'Der Vorgangsbeleg wurde erstellt.' : 'Es wurde kein PDF-Beleg zurückgegeben.' }));
    const actions = el('div', { class: 'wizard-success-actions' });
    if (pdfUrl) {
      actions.append(el('a', { class: 'wizard-button wizard-primary', href: pdfUrl, target: '_blank', rel: 'noopener noreferrer', text: 'Beleg als PDF öffnen' }));
    }
    actions.append(el('button', { type: 'button', class: 'wizard-button wizard-secondary', text: 'Neue Reservierung', onclick: () => wizard.reset() }));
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
    if (action?.dataset.action === 'retry-options') loadOptions();
  });

  loadOptions();
})();
