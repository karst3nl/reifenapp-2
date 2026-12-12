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
    clearPlaceParams,
    summaryCard
  } = window.Wizard.ui;

  const STEP_LABELS = ['Radsatz', 'Ziellagerplatz', 'Mitarbeiter/Bestätigung', 'Zusammenfassung'];

  function freshState() {
    return {
      source: null,
      toArea: '',
      toNumber: '',
      target: null,
      targetState: 'idle',
      targetMessage: '',
      employee_id: '',
      confirmed: false
    };
  }

  let state = freshState();
  let areas = [];
  let areasLoading = true;
  let areasError = '';
  let employees = [];
  let employeesLoading = false;
  let employeesError = '';
  let employeesPromise = null;
  let targetHost = null;
  let targetTimer = 0;
  let targetGeneration = 0;
  let saving = false;

  const pickerContainer = el('div', { class: 'wizard-place-picker-host' });
  const picker = window.PlacePicker.create(pickerContainer, {
    kinds: ['occupied'],
    label: 'Belegte Lagerplätze',
    emptyMessage: 'Keine belegten Lagerplätze verfügbar.',
    onSelect: entry => {
      state.source = entry || null;
      state.confirmed = false;
      if (wizard && wizard.step === 0 && entry) {
        wizard.setStep(1);
        scheduleTargetCheck(wizard);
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
    finalLabel: 'Umlagerung bestätigen',
    busyLabel: 'Wird gespeichert …',
    renderStep,
    validateStep,
    onEnterStep: (index, api) => {
      if (index === 1) scheduleTargetCheck(api);
    },
    onFinish: save,
    onReset: resetFlow
  });

  function stepTitle(text) {
    return el('h2', { id: 'relocation-step-title', class: 'wizard-step-title', tabindex: '-1', text });
  }
  function stepLead(text) {
    return el('p', { class: 'wizard-step-lead', text });
  }

  function sourcePlace() {
    return state.source?.place || '';
  }
  function targetPlace() {
    const number = Number(state.toNumber);
    return state.toArea && Number.isInteger(number) && number > 0 ? state.toArea + '.' + number : '';
  }
  function employeeName() {
    const found = employees.find(item => String(item.id) === String(state.employee_id));
    return found?.name || '';
  }
  function isDoubleBooking(target) {
    return Boolean(target && target.status !== 'free');
  }

  function renderStep0(section) {
    section.append(stepTitle('Belegten Radsatz wählen'));
    section.append(stepLead('Wählen Sie den Radsatz, der an einen anderen Lagerplatz umgetragen werden soll.'));
    section.append(pickerContainer);
  }

  function selectedArea() {
    return areas.find(item => String(item.code) === String(state.toArea)) || null;
  }

  function targetStatusLabel(target) {
    if (!target) return '';
    if (target.status === 'free') return 'Frei';
    if (target.status === 'reserved') return 'Reserviert';
    const count = Array.isArray(target.claims) ? target.claims.length : 0;
    return count > 1 ? 'Belegt · ' + count + ' Einträge' : 'Belegt';
  }

  function targetWarning(target) {
    if (!isDoubleBooking(target)) return null;
    const box = el('div', { class: 'wizard-note is-warning' });
    box.append(el('p', {
      text: target.status === 'reserved'
        ? 'Dieser Lagerplatz ist reserviert. Die Umlagerung erzeugt eine Doppelbelegung mit der Reservierung. Ein Admin muss sie später auflösen.'
        : 'Dieser Lagerplatz ist bereits belegt. Die Umlagerung erzeugt eine Doppelbelegung. Ein Admin muss später einen der beiden Bestandseinträge löschen.'
    }));
    return box;
  }

  function renderTargetHost() {
    if (!targetHost) return;
    targetHost.replaceChildren();
    if (!state.toArea || !Number(state.toNumber)) {
      targetHost.append(el('p', {
        class: 'wizard-note',
        text: 'Bitte Lagerort und Platznummer eingeben. Der Zielplatz wird beim Speichern erneut geprüft.'
      }));
      return;
    }
    if (state.targetState === 'loading') {
      targetHost.append(el('p', { class: 'wizard-note', text: 'Ziellagerplatz wird geprüft …' }));
      return;
    }
    if (state.targetState === 'error') {
      targetHost.append(el('p', { class: 'wizard-note is-error', text: state.targetMessage || 'Ziellagerplatz konnte nicht geprüft werden.' }));
      return;
    }
    const target = state.target;
    if (!target) return;
    const card = el('article', { class: 'wizard-card' });
    const head = el('div', { class: 'wizard-card-head' });
    head.append(el('span', { class: 'place-badge', text: target.place }));
    const identity = el('div', { class: 'wizard-card-identity' });
    identity.append(el('strong', { text: targetStatusLabel(target) }));
    identity.append(el('small', { text: target.message || '' }));
    head.append(identity);
    card.append(head);
    const claims = Array.isArray(target.claims) ? target.claims : [];
    if (claims.length) {
      const data = el('dl', { class: 'wizard-summary-dl' });
      for (const claim of claims) {
        const who = [claim.name, claim.plate].filter(Boolean).join(' · ') || 'Ohne Kundenzuordnung';
        const detail = [claim.car, claim.tire_type].filter(Boolean).join(' · ');
        data.append(window.Wizard.ui.dataRow(claim.kind === 'reservation' ? 'Reservierung' : 'Belegung', detail ? who + ' — ' + detail : who, true));
      }
      card.append(data);
    }
    targetHost.append(card);
    const warning = targetWarning(target);
    if (warning) targetHost.append(warning);
  }

  function renderStep1(section) {
    section.append(stepTitle('Ziellagerplatz wählen'));
    section.append(stepLead('Der neue Lagerplatz wird hart eingetragen. Ist der Zielplatz bereits belegt oder reserviert, bleibt der bestehende Eintrag erhalten und es entsteht eine Doppelbelegung.'));
    if (areasLoading && !areas.length) {
      section.append(el('p', { class: 'wizard-note', text: 'Lagerorte werden geladen …' }));
      return;
    }
    if (areasError && !areas.length) {
      const box = el('div', { class: 'wizard-note is-error' });
      box.append(el('p', { text: areasError }));
      box.append(el('button', {
        type: 'button',
        class: 'wizard-button wizard-secondary',
        text: 'Lagerorte erneut laden',
        'data-action': 'retry-areas'
      }));
      section.append(box);
      return;
    }
    const card = el('div', { class: 'wizard-card' });
    const grid = el('div', { class: 'wizard-grid wizard-grid-2' });
    const areaSelect = el('select', { name: 'to_area', 'data-state': 'toArea', 'data-autofocus': true });
    areaSelect.append(new Option('Bitte wählen', ''));
    for (const area of areas) areaSelect.add(new Option(area.code, String(area.code)));
    areaSelect.value = state.toArea;
    grid.append(controlLabel('Lagerort *', areaSelect));
    const area = selectedArea();
    const numberInput = el('input', {
      name: 'to_number',
      'data-state': 'toNumber',
      type: 'number',
      inputmode: 'numeric',
      min: String(area?.first_number || 1),
      max: String(area?.last_number || 100000),
      step: '1',
      autocomplete: 'off',
      value: state.toNumber
    });
    grid.append(controlLabel('Platznummer *', numberInput, area ? 'Bereich ' + area.code + '.' + area.first_number + '–' + area.code + '.' + area.last_number : null));
    card.append(grid);
    section.append(card);
    targetHost = el('div', { class: 'relocation-target' });
    section.append(targetHost);
    renderTargetHost();
  }

  function renderStep2(section) {
    section.append(stepTitle('Mitarbeiter und Bestätigung'));
    section.append(stepLead('Bitte den Mitarbeiter wählen und die Umlagerung ausdrücklich bestätigen.'));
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
    const confirmLabel = el('label', { class: 'wizard-confirm' });
    const checkbox = el('input', { type: 'checkbox', name: 'confirmed' });
    checkbox.checked = state.confirmed === true;
    confirmLabel.append(checkbox);
    confirmLabel.append(el('span', {
      text: 'Ich bestätige die Umlagerung von ' + textOr(sourcePlace(), '—') + ' nach ' + textOr(targetPlace(), '—') + '.'
        + (isDoubleBooking(state.target) ? ' Mir ist bewusst, dass eine Doppelbelegung entsteht.' : '')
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
    section.append(stepLead('Bitte die Umlagerung prüfen. Der Radsatz wird sofort dem neuen Lagerplatz zugeordnet.'));
    const summary = el('div', { class: 'wizard-summary' });
    summary.append(summaryCard('Radsatz', 0, [
      ['Bisheriger Lagerplatz', el('span', { class: 'place-badge', text: textOr(sourcePlace(), 'Nicht gewählt') })],
      ['Kunde', state.source?.name],
      ['Kennzeichen', state.source?.plate],
      ['Fahrzeug', state.source?.car, true],
      ['Reifenart', state.source?.tire_type]
    ]));
    summary.append(summaryCard('Neuer Lagerplatz', 1, [
      ['Ziel', el('span', { class: 'place-badge', text: textOr(targetPlace(), 'Nicht gewählt') })],
      ['Status', targetStatusLabel(state.target)],
      ['Doppelbelegung', isDoubleBooking(state.target) ? 'Ja — Admin muss sie später auflösen' : 'Nein', true]
    ]));
    summary.append(summaryCard('Mitarbeiter und Bestätigung', 2, [
      ['Mitarbeiter', employeeName() || 'Nicht gewählt'],
      ['Bestätigung', state.confirmed ? 'Umlagerung bestätigt' : 'Nicht bestätigt']
    ]));
    section.append(summary);
  }

  function renderStep(index) {
    const section = el('section', { class: 'wizard-step', 'aria-labelledby': 'relocation-step-title' });
    if (index === 0) renderStep0(section);
    else if (index === 1) renderStep1(section);
    else if (index === 2) renderStep2(section);
    else renderStep3(section);
    return section;
  }

  function stepIssues(index) {
    const issues = [];
    if (index === 0) {
      if (!state.source || state.source.status !== 'occupied' || !state.source.claim_id) {
        issues.push({ name: '', message: 'Bitte zuerst einen belegten Radsatz auswählen.' });
      }
      return issues;
    }
    if (index === 1) {
      if (blank(state.toArea)) issues.push({ name: 'to_area', message: 'Bitte Lagerort wählen.' });
      const number = Number(state.toNumber);
      if (!Number.isInteger(number) || number <= 0) issues.push({ name: 'to_number', message: 'Bitte eine gültige Platznummer eingeben.' });
      if (targetPlace() && targetPlace() === sourcePlace()) issues.push({ name: 'to_number', message: 'Der Zielplatz muss sich vom bisherigen Lagerplatz unterscheiden.' });
      if (state.targetState === 'error') issues.push({ name: 'to_number', message: state.targetMessage || 'Der Ziellagerplatz ist ungültig.' });
      if (state.targetState !== 'ok' && !issues.length) issues.push({ name: '', message: 'Bitte den Ziellagerplatz prüfen lassen.' });
      return issues;
    }
    if (index === 2) {
      if (blank(state.employee_id)) issues.push({ name: 'employee_id', message: 'Bitte Mitarbeiter wählen.' });
      if (state.confirmed !== true) issues.push({ name: 'confirmed', message: 'Bitte die Umlagerung ausdrücklich bestätigen.' });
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
    if (index === 1 && state.targetState === 'loading' && state.targetPromise) {
      try {
        await state.targetPromise;
      } catch {
        // The target check stores its own error state.
      }
    }
    const issues = stepIssues(index);
    if (!issues.length) return true;
    applyIssues(issues);
    return false;
  }

  function firstInvalidStep() {
    for (let index = 0; index < 3; index++) {
      const issues = stepIssues(index);
      if (issues.length) return { step: index, issues };
    }
    return null;
  }

  function scheduleTargetCheck(api) {
    clearTimeout(targetTimer);
    const current = api || wizard;
    const area = state.toArea;
    const number = Number(state.toNumber);
    if (!area || !Number.isInteger(number) || number <= 0) {
      state.target = null;
      state.targetState = 'idle';
      state.targetMessage = '';
      if (current.step === 1 && !current.saved) renderTargetHost();
      return;
    }
    state.target = null;
    state.targetState = 'loading';
    state.targetMessage = '';
    if (current.step === 1 && !current.saved) renderTargetHost();
    targetTimer = window.setTimeout(() => {
      checkTarget(area, number, current);
    }, 300);
  }

  async function checkTarget(area, number, current) {
    const generation = ++targetGeneration;
    state.targetPromise = (async () => {
      try {
        const response = await fetch('/api/relocations/target?area=' + encodeURIComponent(area) + '&number=' + encodeURIComponent(number), {
          cache: 'no-store',
          headers: { Accept: 'application/json' }
        });
        let data = null;
        try {
          data = await response.json();
        } catch {
          data = null;
        }
        if (generation !== targetGeneration) return;
        if (response.ok && data?.place) {
          state.target = data;
          state.targetState = 'ok';
          state.targetMessage = '';
        } else {
          state.target = null;
          state.targetState = 'error';
          state.targetMessage = data?.error || 'Der Ziellagerplatz konnte nicht geprüft werden.';
        }
      } catch {
        if (generation !== targetGeneration) return;
        state.target = null;
        state.targetState = 'error';
        state.targetMessage = 'Der Ziellagerplatz konnte nicht geprüft werden. Bitte Verbindung prüfen.';
      } finally {
        if (generation === targetGeneration && current.step === 1 && !current.saved) {
          renderTargetHost();
          if (state.targetState === 'error') current.setStatus(state.targetMessage, true);
          else current.setStatus('');
        }
      }
    })();
    return state.targetPromise;
  }

  function handleControlUpdate(event) {
    const target = event.target;
    if (!(target instanceof HTMLElement)) return;
    if (target.name === 'confirmed') {
      state.confirmed = target.checked;
      return;
    }
    if (target.dataset.state === 'employee_id') {
      state.employee_id = target.value;
      if (target.hasAttribute('aria-invalid')) window.Wizard.ui.clearError(target);
      return;
    }
    if (target.dataset.state === 'toArea') {
      state.toArea = target.value;
      const area = selectedArea();
      const numberInput = control(body, 'to_number');
      if (numberInput) {
        numberInput.min = String(area?.first_number || 1);
        numberInput.max = String(area?.last_number || 100000);
      }
      if (target.hasAttribute('aria-invalid')) window.Wizard.ui.clearError(target);
      scheduleTargetCheck(wizard);
      return;
    }
    if (target.dataset.state === 'toNumber') {
      state.toNumber = target.value;
      if (target.hasAttribute('aria-invalid')) window.Wizard.ui.clearError(target);
      scheduleTargetCheck(wizard);
    }
  }

  function showSaveError(message) {
    const host = wizard.elements.body;
    host.querySelector('#relocation-save-error')?.remove();
    const box = el('div', { class: 'wizard-save-error', id: 'relocation-save-error', role: 'alert' });
    box.append(el('strong', { text: 'Speichern nicht möglich' }));
    box.append(el('p', { text: message }));
    host.prepend(box);
    box.scrollIntoView({ block: 'nearest' });
  }

  function resetFlow() {
    state = freshState();
    saving = false;
    targetGeneration++;
    clearTimeout(targetTimer);
    targetHost = null;
    picker.clear();
    picker.reload();
  }

  function payload() {
    const number = Number(state.toNumber);
    return {
      claim_id: Number(state.source?.claim_id) || 0,
      from_area: state.source?.area || '',
      from_number: Number(state.source?.number) || 0,
      to_area: state.toArea,
      to_number: Number.isInteger(number) ? number : 0,
      employee_id: Number(state.employee_id),
      confirmed: true
    };
  }

  async function save() {
    if (saving) return false;
    const invalid = firstInvalidStep();
    if (invalid) {
      wizard.setStep(invalid.step);
      if (invalid.step === 1) {
        scheduleTargetCheck(wizard);
        if (state.targetState === 'loading' && state.targetPromise) {
          try { await state.targetPromise; } catch {}
        }
      }
      clearErrors(body);
      applyIssues(invalid.issues);
      return false;
    }
    saving = true;
    wizard.setStatus('Umlagerung wird gespeichert …');
    try {
      const response = await fetch('/api/relocations', {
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
        const message = data?.error || 'Umlagerung fehlgeschlagen. Bitte den Radsatz erneut prüfen.';
        const fields = data?.fields || {};
        if (Object.keys(fields).length) {
          wizard.setStep(1);
          clearErrors(body);
          for (const [name, detail] of Object.entries(fields)) {
            const target = control(body, name);
            if (!target || !detail) continue;
            markError(target, detail);
            target.focus();
          }
        } else if (response.status === 409) {
          wizard.setStep(0);
          state.source = null;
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
      wizard.setStatus('Keine Speicherbestätigung erhalten. Bitte den Radsatz erneut prüfen.', true);
      showSaveError('Keine Speicherbestätigung erhalten. Bitte den Radsatz erneut prüfen.');
      return false;
    } finally {
      saving = false;
    }
  }

  function renderSuccess(data) {
    const section = el('section', { class: 'wizard-success', 'aria-labelledby': 'wizard-success-title' });
    section.append(el('span', { class: 'wizard-success-mark', 'aria-hidden': 'true', text: '✓' }));
    section.append(el('h2', { id: 'wizard-success-title', class: 'wizard-step-title', tabindex: '-1', text: 'Umlagerung gespeichert' }));
    section.append(el('p', { class: 'wizard-success-lead', text: 'Der Radsatz wurde dem neuen Lagerplatz zugeordnet.' }));
    if (data.double_booked) {
      section.append(el('div', { class: 'wizard-note is-warning' }));
      section.lastChild.append(el('p', { text: 'Der Ziellagerplatz war bereits ' + (data.target_status === 'reserved' ? 'reserviert' : 'belegt') + '. Es besteht jetzt eine Doppelbelegung, die ein Admin im Bestand auflösen muss.' }));
    }
    const meta = el('dl', { class: 'wizard-success-meta' });
    meta.append(window.Wizard.ui.dataRow('Bisheriger Lagerplatz', el('span', { class: 'place-badge', text: textOr(data.from_place, sourcePlace()) })));
    meta.append(window.Wizard.ui.dataRow('Neuer Lagerplatz', el('span', { class: 'place-badge', text: textOr(data.to_place, targetPlace()) })));
    meta.append(window.Wizard.ui.dataRow('Kunde', state.source?.name));
    meta.append(window.Wizard.ui.dataRow('Kennzeichen', state.source?.plate));
    meta.append(window.Wizard.ui.dataRow('Fahrzeug', state.source?.car));
    meta.append(window.Wizard.ui.dataRow('Mitarbeiter', employeeName()));
    section.append(meta);

    const actions = el('div', { class: 'wizard-success-actions' });
    actions.append(el('button', { type: 'button', class: 'wizard-button wizard-secondary', text: 'Neue Umlagerung', onclick: () => wizard.reset() }));
    actions.append(el('a', { class: 'wizard-button wizard-secondary', href: '/', text: 'Zur Startseite' }));
    section.append(actions);
    return section;
  }

  async function loadAreas() {
    areasLoading = true;
    areasError = '';
    if (wizard && !wizard.saved && wizard.step === 1) wizard.render();
    try {
      const response = await fetch('/api/storage/options', { cache: 'no-store', headers: { Accept: 'application/json' } });
      const data = await response.json();
      if (!response.ok) throw new Error(data?.error || 'Lagerorte konnten nicht geladen werden.');
      areas = Array.isArray(data?.storage_areas) ? data.storage_areas : [];
      areasError = areas.length ? '' : 'Keine Lagerorte vorhanden. Bitte im Adminbereich Lagerplätze einrichten.';
    } catch {
      areas = [];
      areasError = 'Lagerorte konnten nicht geladen werden.';
    } finally {
      areasLoading = false;
      if (wizard && !wizard.saved && wizard.step === 1) wizard.render();
    }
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
    if (action.dataset.action === 'retry-areas') loadAreas();
    else if (action.dataset.action === 'retry-employees') loadEmployees();
  });

  loadAreas();
  loadEmployees();
})();
