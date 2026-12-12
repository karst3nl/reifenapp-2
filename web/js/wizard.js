// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

'use strict';
(() => {
  if (window.Wizard) return;

  const SIZE_KEYS = ['width', 'ratio', 'inches', 'load', 'speed'];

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

  function blank(value) {
    return String(value === undefined || value === null ? '' : value).trim() === '';
  }

  function textOr(value, fallback) {
    const text = String(value === undefined || value === null ? '' : value).trim();
    return text || fallback;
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

  function controlLabel(text, control, hint, extraClass) {
    const label = element('label', { class: 'wizard-field' + (extraClass ? ' ' + extraClass : '') });
    label.append(element('span', { class: 'wizard-label', text }));
    label.append(control);
    if (hint) label.append(element('span', { class: 'wizard-hint', text: hint }));
    return label;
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

  function errorId(name) {
    return 'wizard-error-' + String(name || 'field').replace(/[^A-Za-z0-9_-]+/g, '-');
  }

  function clearError(control) {
    if (!control) return;
    const id = errorId(control.name);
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
    const id = errorId(control.name);
    const error = element('span', { class: 'field-error', id, text: message });
    const host = control.closest('.wizard-field') || control.parentElement;
    if (!host) return;
    host.append(error);
    control.setAttribute('aria-invalid', 'true');
    const described = (control.getAttribute('aria-describedby') || '').split(/\s+/).filter(Boolean);
    if (!described.includes(id)) described.push(id);
    control.setAttribute('aria-describedby', described.join(' '));
  }

  function clearErrors(root) {
    const host = root || document;
    host.querySelectorAll('[aria-invalid="true"]').forEach(control => clearError(control));
    host.querySelectorAll('.field-error').forEach(error => error.remove());
  }

  function control(root, name) {
    if (!root || !name) return null;
    return root.querySelector('[name="' + String(name) + '"]');
  }

  function splitPlate(compact, districtLength) {
    if (districtLength < 1 || districtLength > 3) return null;
    const district = compact.slice(0, districtLength);
    if (!/^[A-ZÄÖÜ]+$/.test(district)) return null;
    const rest = compact.slice(districtLength);
    for (const letterCount of [2, 1]) {
      const letters = rest.slice(0, letterCount);
      const number = rest.slice(letterCount);
      if (/^[A-Z]{1,2}$/.test(letters) && /^[1-9]\d{0,3}[EH]?$/.test(number)) return { district, letters, number };
    }
    return null;
  }

  function parsePlate(raw, districts) {
    const text = String(raw || '').trim().toUpperCase();
    if (text.length < 4) return null;
    const compact = text.replace(/[\s-]+/g, '');
    const known = [...new Set((districts || []).map(value => String(value || '').trim().toUpperCase()).filter(value => /^[A-ZÄÖÜ]{1,3}$/.test(value)))].sort((a, b) => b.length - a.length || a.localeCompare(b, 'de'));
    const separated = /^([A-ZÄÖÜ]{1,3})[-\s]+([A-Z]{1,2})[-\s]*([1-9]\d{0,3}[EH]?)$/.exec(text);
    if (separated) return { district: separated[1], letters: separated[2], number: separated[3], districtKnown: known.includes(separated[1]) };
    for (const district of known) {
      if (!compact.startsWith(district)) continue;
      const parsed = splitPlate(compact, district.length);
      if (parsed) return { ...parsed, districtKnown: true };
    }
    for (const length of [2, 1, 3]) {
      const parsed = splitPlate(compact, length);
      if (parsed) return { ...parsed, districtKnown: known.includes(parsed.district) };
    }
    return null;
  }

  function plateValue(district, letters, number) {
    return String(district || '').trim().toUpperCase() + '-' + String(letters || '').trim().toUpperCase() + ' ' + String(number || '').trim().toUpperCase();
  }

  function safeReceiptUrl(value) {
    try {
      const url = new URL(String(value || ''), location.origin);
      if (url.origin !== location.origin || !url.pathname.startsWith('/api/receipts/') || !url.pathname.endsWith('.pdf')) return '';
      return url.href;
    } catch {
      return '';
    }
  }

  function clearPlaceParams() {
    try {
      const url = new URL(location.href);
      if (!url.searchParams.has('area') && !url.searchParams.has('number') && !url.searchParams.has('claim_id')) return;
      url.searchParams.delete('area');
      url.searchParams.delete('number');
      url.searchParams.delete('claim_id');
      history.replaceState(null, '', url.pathname + (url.search || '') + (url.hash || ''));
    } catch {
      // A stale URL is harmless; the form still works.
    }
  }

  function formatDateTime(value) {
    if (!value) return '';
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return String(value);
    return date.toLocaleString('de-DE', { dateStyle: 'medium', timeStyle: 'short' });
  }

  function dataRow(term, value, wide) {
    const group = element('div', { class: wide ? 'is-wide' : null });
    group.append(element('dt', { text: term }));
    const definition = element('dd');
    if (value instanceof Node) definition.append(value);
    else definition.textContent = textOr(value, 'Nicht erfasst');
    group.append(definition);
    return group;
  }

  function summaryCard(title, gotoStep, rows) {
    const card = element('section', { class: 'wizard-summary-card' });
    const head = element('div', { class: 'wizard-summary-head' });
    head.append(element('h3', { text: title }));
    head.append(element('button', {
      type: 'button',
      class: 'wizard-edit',
      'data-goto': String(gotoStep),
      text: 'Bearbeiten',
      'aria-label': title + ' bearbeiten'
    }));
    card.append(head);
    const data = element('dl', { class: 'wizard-summary-dl' });
    for (const [term, value, wide] of rows) data.append(dataRow(term, value, wide));
    card.append(data);
    return card;
  }

  function create(options) {
    options = options || {};
    const steps = (options.steps || []).map(step => typeof step === 'string' ? { label: step } : step);
    const progress = options.progress;
    const body = options.body;
    const status = options.status;
    const backButton = options.back;
    const nextButton = options.next;
    const footer = options.footer;
    if (!progress || !body || !status || !backButton || !nextButton || !steps.length) {
      throw new Error('Wizard.create benötigt Fortschritt, Inhalt, Status und Navigation.');
    }

    let step = Math.max(0, Math.min(steps.length - 1, Number(options.startStep) || 0));
    let busy = false;
    let saved = false;
    let successNode = null;
    let frozen = [];

    const api = {};

    function renderProgress() {
      progress.replaceChildren();
      steps.forEach((item, index) => {
        const done = saved || index < step;
        const current = !saved && index === step;
        const entry = element('li', {
          class: 'wizard-progress-item' + (done ? ' is-done' : '') + (current ? ' is-current' : ''),
          'aria-current': current ? 'step' : null
        });
        entry.append(element('span', { class: 'wizard-step-number', 'aria-hidden': 'true', text: done ? '✓' : String(index + 1) }));
        entry.append(element('span', { class: 'wizard-step-label', text: item.label }));
        if (done) entry.append(element('span', { class: 'visually-hidden', text: ' (erledigt)' }));
        progress.append(entry);
      });
    }

    function setStatus(message, isError) {
      status.textContent = message || '';
      status.classList.toggle('is-error', Boolean(isError));
    }

    function nextLabel() {
      if (busy) return options.busyLabel || 'Wird gespeichert …';
      if (step === steps.length - 1) return options.finalLabel || 'Speichern';
      return options.nextLabel || 'Weiter';
    }

    function updateFooter() {
      if (footer) footer.hidden = saved;
      backButton.disabled = busy || saved || step === 0 || (typeof options.backDisabled === 'function' && options.backDisabled(step, api));
      nextButton.disabled = busy || saved || (typeof options.nextDisabled === 'function' && options.nextDisabled(step, api));
      nextButton.textContent = nextLabel();
    }

    function render() {
      renderProgress();
      body.replaceChildren();
      body.setAttribute('aria-busy', busy ? 'true' : 'false');
      if (saved && successNode) {
        body.append(successNode);
        updateFooter();
        return;
      }
      let node = null;
      try {
        node = options.renderStep ? options.renderStep(step, api) : null;
      } catch (error) {
        node = element('section', { class: 'wizard-step' });
        node.append(element('div', { class: 'wizard-save-error', role: 'alert' }));
        node.lastChild.append(element('p', { text: error?.message || 'Der Schritt konnte nicht angezeigt werden.' }));
      }
      if (node) body.append(node);
      updateFooter();
    }

    function focusStep() {
      if (saved) {
        const successTitle = body.querySelector('#wizard-success-title') || body.querySelector('.wizard-success .wizard-step-title');
        successTitle?.focus?.();
        return;
      }
      const autofocus = body.querySelector('[data-autofocus]');
      if (autofocus && !autofocus.disabled) {
        autofocus.focus({ preventScroll: true });
        return;
      }
      const title = body.querySelector('.wizard-step-title');
      if (title) {
        title.focus({ preventScroll: true });
        return;
      }
      body.querySelector('input,select,textarea,button')?.focus({ preventScroll: true });
    }

    function freeze() {
      frozen = [...body.querySelectorAll('input,select,textarea,button')].map(control => [control, control.disabled]);
      for (const [control] of frozen) control.disabled = true;
    }

    function unfreeze() {
      for (const [control, wasDisabled] of frozen) {
        if (control.isConnected) control.disabled = wasDisabled;
      }
      frozen = [];
    }

    function showSuccess(node) {
      if (!node) return;
      saved = true;
      busy = false;
      successNode = node;
      setStatus('');
      body.setAttribute('aria-busy', 'false');
      body.replaceChildren(node);
      renderProgress();
      if (footer) footer.hidden = true;
      focusStep();
    }

    async function finish() {
      if (busy || saved) return;
      busy = true;
      setStatus('');
      freeze();
      updateFooter();
      try {
        let result = true;
        if (typeof options.onFinish === 'function') result = await options.onFinish(api);
        if (saved) return;
        if (result === false) return;
        if (result && result.node) {
          showSuccess(result.node);
          return;
        }
        if (typeof options.renderSuccess === 'function') {
          showSuccess(options.renderSuccess(result, api));
          return;
        }
      } catch (error) {
        if (!saved) {
          setStatus(error?.message || 'Speichern fehlgeschlagen. Bitte Eingaben prüfen und erneut versuchen.', true);
          if (typeof options.onError === 'function') options.onError(error, api);
        }
      } finally {
        if (!saved) {
          busy = false;
          unfreeze();
          updateFooter();
          body.setAttribute('aria-busy', 'false');
        }
      }
    }

    async function nextStep() {
      if (busy || saved) return;
      setStatus('');
      let valid = true;
      try {
        if (typeof options.validateStep === 'function') valid = await options.validateStep(step, api);
      } catch (error) {
        setStatus(error?.message || 'Bitte Eingaben prüfen.', true);
        return;
      }
      if (valid === false || saved) return;
      if (step < steps.length - 1) {
        step++;
        render();
        focusStep();
        if (typeof options.onEnterStep === 'function') {
          Promise.resolve(options.onEnterStep(step, api)).catch(error => {
            if (!saved) setStatus(error?.message || 'Schritt konnte nicht vorbereitet werden.', true);
          });
        }
        return;
      }
      await finish();
    }

    function backStep() {
      if (busy || saved || step === 0) return;
      setStatus('');
      if (typeof options.onBack === 'function' && options.onBack(step, api) === false) return;
      step--;
      render();
      focusStep();
    }

    function setStep(index, focus) {
      if (saved) return;
      const target = Math.max(0, Math.min(steps.length - 1, Number(index)));
      step = target;
      render();
      if (focus !== false) focusStep();
    }

    function reset() {
      if (busy) return;
      step = Math.max(0, Math.min(steps.length - 1, Number(options.startStep) || 0));
      busy = false;
      saved = false;
      successNode = null;
      frozen = [];
      if (typeof options.onReset === 'function') options.onReset(api);
      setStatus('');
      if (footer) footer.hidden = false;
      render();
      focusStep();
    }

    Object.defineProperties(api, {
      step: { get: () => step },
      stepCount: { get: () => steps.length },
      saved: { get: () => saved },
      busy: { get: () => busy },
      elements: { get: () => ({ progress, body, status, back: backButton, next: nextButton, footer }) },
      render: { value: render },
      focusStep: { value: focusStep },
      setStatus: { value: setStatus },
      updateFooter: { value: updateFooter },
      setStep: { value: setStep },
      next: { value: nextStep },
      back: { value: backStep },
      showSuccess: { value: showSuccess },
      reset: { value: reset }
    });

    backButton.addEventListener('click', backStep);
    nextButton.addEventListener('click', nextStep);

    render();
    focusStep();
    return api;
  }

  window.Wizard = {
    create,
    ui: {
      SIZE_KEYS,
      element,
      blank,
      textOr,
      fillSelect,
      makeSelect,
      controlLabel,
      setPath,
      clearError,
      markError,
      clearErrors,
      control,
      parsePlate,
      plateValue,
      safeReceiptUrl,
      clearPlaceParams,
      formatDateTime,
      dataRow,
      summaryCard
    }
  };
})();
