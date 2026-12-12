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
    controlLabel,
    clearErrors,
    markError,
    control,
    safeReceiptUrl,
    clearPlaceParams,
    summaryCard
  } = window.Wizard.ui;

  const STEP_LABELS = ['Belegter Platz', 'Bestand prüfen', 'Mitarbeiter/Bestätigung', 'Zusammenfassung'];

  function freshState() {
    return {
      place: null,
      employee_id: '',
      notes: '',
      confirmed: false,
      verification: 'idle',
      verificationMessage: '',
      verificationError: false
    };
  }

  let state = freshState();
  let employees = [];
  let employeesLoading = false;
  let employeesError = '';
  let employeesPromise = null;
  let saving = false;
  let verifyGeneration = 0;

  const pickerContainer = el('div', { class: 'wizard-place-picker-host' });
  const picker = window.PlacePicker.create(pickerContainer, {
    kinds: ['occupied'],
    label: 'Belegte Lagerplätze',
    emptyMessage: 'Keine belegten Lagerplätze verfügbar.',
    onSelect: entry => {
      state.place = entry || null;
      state.verification = 'idle';
      state.verificationMessage = '';
      state.verificationError = false;
      state.confirmed = false;
      verifyGeneration++;
      if (wizard && wizard.step === 0 && entry) {
        wizard.setStep(1);
        verifyStock(wizard);
      }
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
    finalLabel: 'Auslagerung bestätigen',
    busyLabel: 'Wird gespeichert …',
    renderStep,
    validateStep,
    onEnterStep: (index, api) => {
      if (index === 1 && state.place) verifyStock(api);
    },
    onFinish: save,
    onReset: resetFlow
  });

  function stepTitle(text) {
    return el('h2', { id: 'release-step-title', class: 'wizard-step-title', tabindex: '-1', text });
  }
  function stepLead(text) {
    return el('p', { class: 'wizard-step-lead', text });
  }

  function employeeName() {
    const found = employees.find(item => String(item.id) === String(state.employee_id));
    return found?.name || '';
  }

  function placeText() {
    return state.place?.place || '';
  }

  function vehicleText() {
    return [state.place?.plate, state.place?.car].filter(Boolean).join(' · ');
  }

  function renderStep0(section) {
    section.append(stepTitle('Belegten Lagerplatz wählen'));
    section.append(stepLead('Wählen Sie den belegten Lagerplatz, dessen Radsatz ausgelagert werden soll.'));
    section.append(pickerContainer);
  }

  function verificationNote() {
    if (!state.verificationMessage) return null;
    const note = el('p', {
      class: 'wizard-note' + (state.verificationError ? ' is-error' : state.verification === 'fallback' ? ' is-warning' : ''),
      role: 'status'
    });
    note.textContent = state.verificationMessage;
    return note;
  }

  function renderStep1(section) {
    section.append(stepTitle('Bestand prüfen'));
    section.append(stepLead('Bitte den angezeigten Radsatz prüfen. Kunde, Kennzeichen und Fahrzeug müssen zur Auslagerung passen.'));
    if (!state.place) {
      section.append(el('p', { class: 'wizard-note is-error', text: 'Bitte zuerst einen belegten Lagerplatz auswählen.' }));
      return;
    }
    const card = el('article', { class: 'wizard-card wizard-stock-card' });
    const head = el('div', { class: 'wizard-card-head' });
    head.append(el('span', { class: 'place-badge', text: placeText() }));
    const identity = el('div', { class: 'wizard-card-identity' });
    identity.append(el('strong', { text: textOr(state.place.name, 'Ohne Kundenzuordnung') }));
    identity.append(el('small', { text: vehicleText() || 'Keine Fahrzeugangaben erfasst' }));
    head.append(identity);
    card.append(head);

    const data = el('dl', { class: 'wizard-summary-dl' });
    data.append(window.Wizard.ui.dataRow('Kunde', state.place.name));
    data.append(window.Wizard.ui.dataRow('Kennzeichen', state.place.plate));
    data.append(window.Wizard.ui.dataRow('Fahrzeug', state.place.car, true));
    data.append(window.Wizard.ui.dataRow('Reifenart', state.place.tire_type));
    data.append(window.Wizard.ui.dataRow('Belegungsnummer', state.place.claim_id ? String(state.place.claim_id) : ''));
    card.append(data);
    section.append(card);

    const note = verificationNote();
    if (note) section.append(note);
    const actions = el('div', { class: 'wizard-inline-actions' });
    const check = el('button', {
      type: 'button',
      class: 'wizard-button wizard-secondary',
      text: state.verification === 'loading' ? 'Bestand wird geprüft …' : 'Bestand erneut prüfen',
      'data-action': 'verify-stock'
    });
    check.disabled = state.verification === 'loading';
    actions.append(check);
    section.append(actions);
  }

  function renderStep2(section) {
    section.append(stepTitle('Mitarbeiter und Bestätigung'));
    section.append(stepLead('Bitte den Mitarbeiter wählen und die Auslagerung ausdrücklich bestätigen.'));
    const card = el('div', { class: 'wizard-card' });
    if (employeesLoading && !employees.length) {
      card.append(el('p', { class: 'wizard-note', text: 'Mitarbeiterliste wird geladen …' }));
    } else if (employeesError && !employees.length) {
      const box = el('div', { class: 'wizard-note is-error' });
      box.append(el('p', { text: employeesError }));
      box.append(el('button', {
        type: 'button',
        class: 'wizard-button wizard-secondary',
        text: 'Mitarbeiterliste erneut laden',
        'data-action': 'retry-employees'
      }));
      card.append(box);
    } else {
      const employeeSelect = el('select', { name: 'employee_id', 'data-state': 'employee_id' });
      if (window.workshopEmployees?.fill) window.workshopEmployees.fill(employeeSelect, employees);
      else {
        employeeSelect.append(new Option('Bitte wählen', ''));
        for (const employee of employees) employeeSelect.add(new Option(employee.name, String(employee.id)));
      }
      if (state.employee_id) employeeSelect.value = String(state.employee_id);
      employeeSelect.disabled = !employees.length;
      card.append(controlLabel('Mitarbeiter *', employeeSelect, employees.length ? null : 'Noch kein aktiver Mitarbeiter angelegt.'));
    }
    const notes = el('textarea', {
      name: 'notes',
      'data-state': 'notes',
      maxlength: '2000',
      rows: '2'
    });
    notes.value = state.notes;
    card.append(controlLabel('Hinweise (optional)', notes));
    const confirmLabel = el('label', { class: 'wizard-confirm' });
    const checkbox = el('input', { type: 'checkbox', name: 'confirmed' });
    checkbox.checked = state.confirmed === true;
    confirmLabel.append(checkbox);
    confirmLabel.append(el('span', {
      text: 'Ich bestätige die Auslagerung des angezeigten Radsatzes ' + textOr(placeText(), '') + '.'
    }));
    card.append(confirmLabel);
    section.append(card);
    if (!employees.length && !employeesLoading) {
      section.append(el('p', {
        class: 'wizard-note is-error',
        text: 'Noch kein aktiver Mitarbeiter angelegt. Bitte im Adminbereich unter Mitarbeiter einen Mitarbeiter anlegen.'
      }));
    }
  }

  function renderStep3(section) {
    section.append(stepTitle('Prüfen und speichern'));
    section.append(stepLead('Bitte die Auslagerung prüfen. Mit „Auslagerung bestätigen“ wird der Lagerplatz freigegeben.'));
    const summary = el('div', { class: 'wizard-summary' });
    summary.append(summaryCard('Lagerplatz und Bestand', 0, [
      ['Lagerplatz', el('span', { class: 'place-badge', text: textOr(placeText(), 'Nicht gewählt') })],
      ['Kunde', state.place?.name],
      ['Kennzeichen', state.place?.plate],
      ['Fahrzeug', state.place?.car, true],
      ['Reifenart', state.place?.tire_type]
    ]));
    summary.append(summaryCard('Mitarbeiter und Bestätigung', 2, [
      ['Mitarbeiter', employeeName() || 'Nicht gewählt'],
      ['Hinweise', state.notes || 'Keine', true],
      ['Bestätigung', state.confirmed ? 'Auslagerung bestätigt' : 'Nicht bestätigt']
    ]));
    section.append(summary);
  }

  function renderStep(index) {
    const section = el('section', { class: 'wizard-step', 'aria-labelledby': 'release-step-title' });
    if (index === 0) renderStep0(section);
    else if (index === 1) renderStep1(section);
    else if (index === 2) renderStep2(section);
    else renderStep3(section);
    return section;
  }

  function stepIssues(index) {
    const issues = [];
    if (index === 0) {
      if (!state.place || state.place.status !== 'occupied' || !state.place.claim_id) {
        issues.push({ name: '', message: 'Bitte zuerst einen belegten Lagerplatz auswählen.' });
      }
      return issues;
    }
    if (index === 1) {
      if (state.verification === 'error') issues.push({ name: '', message: state.verificationMessage || 'Der Bestand konnte nicht bestätigt werden.' });
      else if (!state.place?.claim_id) issues.push({ name: '', message: 'Die Belegung konnte nicht eindeutig geladen werden. Bitte Bestand erneut prüfen.' });
      return issues;
    }
    if (index === 2) {
      if (blank(state.employee_id)) issues.push({ name: 'employee_id', message: 'Bitte Mitarbeiter wählen.' });
      if (state.confirmed !== true) issues.push({ name: 'confirmed', message: 'Bitte die Auslagerung ausdrücklich bestätigen.' });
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

  async function validateStep(index) {
    clearErrors(body);
    if (index === 1 && state.verification === 'loading' && state.verifyPromise) {
      try {
        await state.verifyPromise;
      } catch {
        // verifyStock stores its own error state.
      }
    }
    const issues = stepIssues(index);
    if (!issues.length) return true;
    applyIssues(issues);
    return false;
  }

  function firstInvalidStep() {
    const verificationIssues = stepIssues(1);
    if (verificationIssues.length) return { step: 1, issues: verificationIssues };
    for (let index = 0; index < 3; index++) {
      const issues = stepIssues(index);
      if (issues.length) return { step: index, issues };
    }
    return null;
  }

  function updatePlace(entry) {
    state.place = {
      ...(state.place || {}),
      ...(entry || {}),
      place: entry?.place || state.place?.place || '',
      area: entry?.area || state.place?.area || '',
      number: entry?.number || state.place?.number || 0,
      claim_id: Number(entry?.claim_id) || Number(state.place?.claim_id) || 0,
      status: entry?.status || state.place?.status || 'occupied'
    };
  }

  async function verifyStock(api) {
    if (!state.place) return;
    const current = api || wizard;
    const area = state.place.area;
    const number = Number(state.place.number);
    if (!area || !number) {
      state.verification = 'error';
      state.verificationError = true;
      state.verificationMessage = 'Der Lagerplatz konnte nicht gelesen werden. Bitte erneut auswählen.';
      if (current.step === 1 && !current.saved) current.render();
      return;
    }
    const generation = ++verifyGeneration;
    state.verification = 'loading';
    state.verificationError = false;
    state.verificationMessage = 'Bestand wird geprüft …';
    if (current.step === 1 && !current.saved) current.render();
    state.verifyPromise = (async () => {
      try {
        const response = await fetch('/api/places/context?area=' + encodeURIComponent(area) + '&number=' + encodeURIComponent(number) + (state.place.claim_id ? '&claim_id=' + encodeURIComponent(state.place.claim_id) : ''), {
          cache: 'no-store',
          headers: { Accept: 'application/json' }
        });
        let data = null;
        try {
          data = await response.json();
        } catch {
          data = null;
        }
        if (generation !== verifyGeneration) return;
        if (response.ok && data?.status === 'occupied') {
          updatePlace(data);
          state.verification = 'ok';
          state.verificationError = false;
          state.verificationMessage = 'Bestand geprüft: ' + textOr(data.name, 'Ohne Kundenzuordnung') + (data.plate ? ' · ' + data.plate : '') + '.';
        } else if (response.ok) {
          state.verification = 'error';
          state.verificationError = true;
          state.verificationMessage = data?.status === 'free'
            ? 'Der Lagerplatz ist inzwischen frei. Bitte einen anderen belegten Platz wählen.'
            : data?.status === 'reserved'
              ? 'Der Lagerplatz ist inzwischen reserviert. Bitte einen anderen belegten Platz wählen.'
              : 'Die Belegung ist nicht mehr gültig. Bitte einen anderen Platz wählen.';
        } else if (response.status === 422) {
          state.verification = 'error';
          state.verificationError = true;
          state.verificationMessage = data?.error || 'Der Lagerplatz ist ungültig. Bitte einen anderen Platz wählen.';
        } else {
          state.verification = 'fallback';
          state.verificationError = false;
          state.verificationMessage = 'Bestand konnte nicht aktualisiert werden. Es gelten die Angaben aus der Lagerplatzliste; der Server prüft die Belegung beim Speichern.';
        }
      } catch {
        if (generation !== verifyGeneration) return;
        state.verification = 'fallback';
        state.verificationError = false;
        state.verificationMessage = 'Bestand konnte nicht aktualisiert werden. Es gelten die Angaben aus der Lagerplatzliste; der Server prüft die Belegung beim Speichern.';
      } finally {
        if (generation === verifyGeneration && current.step === 1 && !current.saved) {
          current.render();
          if (state.verificationError) current.setStatus(state.verificationMessage, true);
          else current.setStatus('');
        }
      }
    })();
    return state.verifyPromise;
  }

  function handleControlUpdate(event) {
    const target = event.target;
    if (!(target instanceof HTMLElement)) return;
    if (target.name === 'confirmed') {
      state.confirmed = target.checked;
      if (target.hasAttribute('aria-invalid')) window.Wizard.ui.clearError(target);
      return;
    }
    if (target.dataset.state === 'employee_id') {
      state.employee_id = target.value;
      if (target.hasAttribute('aria-invalid')) window.Wizard.ui.clearError(target);
      return;
    }
    if (target.dataset.state === 'notes') {
      state.notes = target.value;
      if (target.hasAttribute('aria-invalid')) window.Wizard.ui.clearError(target);
    }
  }

  function showSaveError(message) {
    const host = wizard.elements.body;
    host.querySelector('#release-save-error')?.remove();
    const box = el('div', { class: 'wizard-save-error', id: 'release-save-error', role: 'alert' });
    box.append(el('strong', { text: 'Speichern nicht möglich' }));
    box.append(el('p', { text: message }));
    host.prepend(box);
    box.scrollIntoView({ block: 'nearest' });
  }

  function resetFlow() {
    state = freshState();
    saving = false;
    verifyGeneration++;
    picker.clear();
    picker.reload();
  }

  function payload() {
    return {
      area: state.place?.area || '',
      number: Number(state.place?.number) || 0,
      claim_id: Number(state.place?.claim_id) || 0,
      employee_id: Number(state.employee_id),
      notes: state.notes,
      confirmed: true
    };
  }

  async function save() {
    if (saving) return false;
    const invalid = firstInvalidStep();
    if (invalid) {
      wizard.setStep(invalid.step);
      if (invalid.step === 1 && state.place) await verifyStock(wizard);
      clearErrors(body);
      applyIssues(invalid.issues);
      return false;
    }
    saving = true;
    wizard.setStatus('Auslagerung wird gespeichert …');
    try {
      const response = await fetch('/api/releases', {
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
        const message = data?.error || 'Auslagerung fehlgeschlagen. Bitte Belegung erneut prüfen.';
        const fields = data?.fields || {};
        if (Object.keys(fields).length) {
          const targetStep = fields.employee_id ? 2 : 0;
          wizard.setStep(targetStep);
          clearErrors(body);
          for (const [name, detail] of Object.entries(fields)) {
            const target = control(body, name);
            if (!target || !detail) continue;
            markError(target, detail);
            target.focus();
          }
          if (targetStep === 0) {
            state.place = null;
            picker.clear();
            picker.reload();
          }
        } else if (response.status === 409 || response.status === 422) {
          wizard.setStep(0);
          state.place = null;
          state.verification = 'idle';
          picker.clear();
          picker.reload();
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
      wizard.setStatus('Keine Speicherbestätigung erhalten. Bitte den Lagerplatz erneut prüfen.', true);
      showSaveError('Keine Speicherbestätigung erhalten. Bitte den Lagerplatz erneut prüfen.');
      return false;
    } finally {
      saving = false;
    }
  }

  function renderSuccess(data) {
    const section = el('section', { class: 'wizard-success', 'aria-labelledby': 'wizard-success-title' });
    section.append(el('span', { class: 'wizard-success-mark', 'aria-hidden': 'true', text: '✓' }));
    section.append(el('h2', { id: 'wizard-success-title', class: 'wizard-step-title', tabindex: '-1', text: 'Auslagerung gespeichert' }));
    section.append(el('p', { class: 'wizard-success-lead', text: 'Der Radsatz wurde ausgelagert. Der Lagerplatz ist wieder frei.' }));
    const meta = el('dl', { class: 'wizard-success-meta' });
    meta.append(window.Wizard.ui.dataRow('Lagerplatz', el('span', { class: 'place-badge', text: textOr(data.place, placeText()) })));
    meta.append(window.Wizard.ui.dataRow('Kunde', state.place?.name));
    meta.append(window.Wizard.ui.dataRow('Kennzeichen', state.place?.plate));
    meta.append(window.Wizard.ui.dataRow('Fahrzeug', state.place?.car));
    meta.append(window.Wizard.ui.dataRow('Mitarbeiter', employeeName()));
    section.append(meta);

    const pdfUrl = safeReceiptUrl(data.pdf_url);
    section.append(el('p', { class: 'wizard-receipt', text: pdfUrl ? 'Der Vorgangsbeleg wurde erstellt.' : 'Es wurde kein PDF-Beleg zurückgegeben.' }));
    const actions = el('div', { class: 'wizard-success-actions' });
    if (pdfUrl) {
      actions.append(el('a', { class: 'wizard-button wizard-primary', href: pdfUrl, target: '_blank', rel: 'noopener noreferrer', text: 'Beleg als PDF öffnen' }));
    }
    actions.append(el('button', { type: 'button', class: 'wizard-button wizard-secondary', text: 'Neue Auslagerung', onclick: () => wizard.reset() }));
    actions.append(el('a', { class: 'wizard-button wizard-secondary', href: '/', text: 'Zur Startseite' }));
    section.append(actions);
    return section;
  }

  async function loadEmployees() {
    if (employeesLoading) return employeesPromise;
    employeesLoading = true;
    employeesError = '';
    if (wizard && !wizard.saved && wizard.step === 2) wizard.render();
    employeesPromise = (async () => {
      try {
        if (typeof window.workshopEmployees?.load !== 'function') throw new Error('Mitarbeiterliste nicht verfügbar.');
        const list = await window.workshopEmployees.load();
        employees = Array.isArray(list) ? list : [];
        employeesError = employees.length ? '' : 'Noch kein aktiver Mitarbeiter angelegt.';
      } catch {
        employees = [];
        employeesError = 'Mitarbeiterliste konnte nicht geladen werden.';
      } finally {
        employeesLoading = false;
        if (wizard && !wizard.saved && wizard.step === 2) wizard.render();
      }
    })();
    return employeesPromise;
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
    if (action.dataset.action === 'verify-stock') verifyStock(wizard);
    else if (action.dataset.action === 'retry-employees') loadEmployees();
  });

  loadEmployees();
})();
