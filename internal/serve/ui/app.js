/* draft editor — vanilla JS, no build step */
'use strict';

const state = {
  projects: [],
  name: null,
  doc: null,
  pageId: null,
  blockId: null,
  catalog: {},
  presets: {},
  tab: 'content',
  history: [],
  historyPos: -1,
};

const $ = (sel) => document.querySelector(sel);

function toast(msg, ms) {
  const el = $('#toast');
  el.textContent = msg;
  el.hidden = false;
  clearTimeout(toast._t);
  toast._t = setTimeout(() => (el.hidden = true), ms || 1800);
}

async function api(path, opts) {
  const res = await fetch(path, opts);
  if (!res.ok) {
    let msg = 'request failed';
    try { msg = (await res.json()).error || msg; } catch (e) {}
    throw new Error(msg);
  }
  const ct = res.headers.get('content-type') || '';
  return ct.includes('json') ? res.json() : res;
}

function currentPage() {
  return (state.doc.pages || []).find((p) => p.id === state.pageId);
}

function currentBlock() {
  const pg = currentPage();
  if (!pg) return null;
  return (pg.blocks || []).find((b) => b.id === state.blockId) || null;
}

/* ---------- project / page loading ---------- */

async function init() {
  const meta = await api('/api/catalog');
  state.catalog = meta.blocks.reduce((m, b) => ((m[b.type] = b), m), {});
  state.presets = meta.presets;
  await loadProjects();
  document.addEventListener('keydown', onKey);
  wireWelcome();
}

async function loadProjects() {
  const data = await api('/api/projects');
  state.projects = data.projects;
  const sel = $('#project-select');
  sel.innerHTML = '';
  state.projects.forEach((p) => {
    const o = document.createElement('option');
    o.value = p.name;
    o.textContent = p.name;
    sel.appendChild(o);
  });
  if (state.projects.length) {
    await selectProject(sel.value);
  } else {
    showWelcome();
  }
}

async function selectProject(name) {
  state.name = name;
  state.history = [];
  state.historyPos = -1;
  state.doc = await api('/api/projects/' + encodeURIComponent(name));
  $('#project-select').value = name;
  const pages = state.doc.pages || [];
  hideWelcome();
  await selectPage(pages[0] ? pages[0].id : null, true);
}

/* ---------- welcome / get started ---------- */

function showWelcome() {
  state.name = null;
  $('#app').hidden = true;
  const box = $('#welcome-projects');
  box.innerHTML = '<div class="welcome-projects-label">Open a project</div>';
  box.hidden = state.projects.length === 0;
  state.projects.forEach((p) => {
    const chip = document.createElement('button');
    chip.className = 'project-chip';
    chip.innerHTML = '<span class="chip-name"></span>';
    chip.querySelector('.chip-name').textContent = p.name;
    chip.onclick = (e) => {
      if (e.target.classList.contains('chip-x')) return;
      $('#project-select').value = p.name;
      selectProject(p.name);
    };
    const x = document.createElement('span');
    x.className = 'chip-x';
    x.textContent = '✕';
    x.onclick = async (ev) => {
      ev.stopPropagation();
      await api('/api/projects/' + encodeURIComponent(p.name), { method: 'DELETE' });
      await loadProjects();
    };
    chip.appendChild(x);
    box.appendChild(chip);
  });
  $('#welcome').hidden = false;
  $('#welcome-start').disabled = false;
}

function hideWelcome() {
  $('#welcome').hidden = true;
  $('#app').hidden = false;
}

function wireWelcome() {
  const input = $('#welcome-name');
  const start = $('#welcome-start');
  async function getStarted() {
    const name = (input.value || 'my-site').trim();
    if (!name) { input.focus(); return; }
    start.disabled = true;
    try {
      const res = await fetch('/api/projects', {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ name }),
      });
      const data = await res.json().catch(() => ({}));
      if (res.status === 409) {
        $('#project-select').value = data.name || name;
        await selectProject(data.name || name);
      } else if (res.ok) {
        await loadProjects();
      } else {
        toast(data.error || 'could not create project');
        start.disabled = false;
      }
    } catch (err) {
      toast('could not create project: ' + err.message);
      start.disabled = false;
    }
  }
  start.onclick = getStarted;
  input.onkeydown = (e) => { if (e.key === 'Enter') getStarted(); };
}

function selectPage(id, skipSave) {
  state.pageId = id;
  state.blockId = null;
  const pages = state.doc.pages || [];
  const sel = $('#page-select');
  sel.innerHTML = '';
  pages.forEach((p) => {
    const o = document.createElement('option');
    o.value = p.id;
    o.textContent = p.name || p.id;
    sel.appendChild(o);
  });
  sel.value = id;
  renderLibrary();
  renderPreview();
  renderInspector();
  if (!skipSave) saveNow();
}

/* ---------- preview ---------- */

function renderPreview() {
  if (!state.name || !state.pageId) return;
  const iframe = $('#preview');
  const src = '/api/preview/' + encodeURIComponent(state.name) + '/index.html?page=' + encodeURIComponent(state.pageId);
  clearTimeout(renderPreview._t);
  renderPreview._t = setTimeout(() => {
    if (iframe.src !== src) iframe.src = src;
    else iframe.contentWindow && iframe.contentWindow.location.reload();
  }, 150);
}

/* ---------- save ---------- */

function scheduleSave() {
  $('#save-state').textContent = 'saving…';
  clearTimeout(scheduleSave._t);
  scheduleSave._t = setTimeout(() => {
    saveNow();
  }, 400);
}

async function saveNow() {
  if (!state.doc) return;
  try {
    await api('/api/projects/' + encodeURIComponent(state.name), {
      method: 'PUT',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify(state.doc),
    });
    $('#save-state').textContent = 'saved';
  } catch (e) {
    $('#save-state').textContent = 'error!';
    toast('save failed: ' + e.message, 3000);
  }
}

/* ---------- history / undo ---------- */

function snapshot() {
  if (state.historyPos < state.history.length - 1) {
    state.history = state.history.slice(0, state.historyPos + 1);
  }
  state.history.push(JSON.stringify(state.doc));
  if (state.history.length > 40) state.history.shift();
  state.historyPos = state.history.length - 1;
}

function undo() {
  if (state.historyPos <= 0) return;
  state.historyPos--;
  state.doc = JSON.parse(state.history[state.historyPos]);
  const pg = currentPage();
  state.pageId = pg ? pg.id : null;
  renderLibrary();
  renderPreview();
  renderInspector();
  saveNow();
}

function onKey(e) {
  if (!state.doc) return;
  if ((e.ctrlKey || e.metaKey) && e.key === 'z') {
    e.preventDefault();
    undo();
  }
  if ((e.ctrlKey || e.metaKey) && e.key === 's') {
    e.preventDefault();
    saveNow();
    toast('saved');
  }
}

/* ---------- mutations ---------- */

function mutate(fn, opts) {
  snapshot();
  const result = fn();
  scheduleSave();
  renderLibrary();
  renderPreview();
  renderInspector();
  return result;
}

function addBlock(type) {
  mutate(() => {
    const pg = currentPage();
    if (!pg) return;
    const blk = { id: newId('blk'), type, content: defaultContent(type), style: {}, animation: null, transform3d: null };
    pg.blocks = pg.blocks || [];
    const idx = pg.blocks.findIndex((b) => b.id === state.blockId);
    if (idx >= 0) pg.blocks.splice(idx + 1, 0, blk);
    else pg.blocks.push(blk);
    state.blockId = blk.id;
  });
}

function deleteBlock() {
  const blk = currentBlock();
  if (!blk) return;
  mutate(() => {
    const pg = currentPage();
    pg.blocks = pg.blocks.filter((b) => b.id !== blk.id);
    state.blockId = null;
  });
}

function moveBlock(dir) {
  const pg = currentPage();
  const idx = pg.blocks.findIndex((b) => b.id === state.blockId);
  const to = idx + dir;
  if (idx < 0 || to < 0 || to >= pg.blocks.length) return;
  mutate(() => {
    const [b] = pg.blocks.splice(idx, 1);
    pg.blocks.splice(to, 0, b);
  });
}

function addPage() {
  const name = prompt('Page name');
  if (!name) return;
  snapshot();
  const pg = { id: newId('pg'), name, blocks: [] };
  state.doc.pages.push(pg);
  state.pageId = pg.id;
  state.blockId = null;
  saveNow();
  selectPage(pg.id, true);
}

/* ---------- left library ---------- */

function renderLibrary() {
  const lib = $('#block-library');
  const groups = {};
  Object.values(state.catalog).forEach((c) => {
    (groups[c.group] = groups[c.group] || []).push(c);
  });
  lib.innerHTML = '';
  Object.keys(groups).forEach((g) => {
    const lbl = document.createElement('div');
    lbl.className = 'group-label';
    lbl.textContent = g;
    lib.appendChild(lbl);
    groups[g].forEach((c) => {
      const b = document.createElement('button');
      b.className = 'block-btn';
      b.innerHTML = `<strong>${c.label}</strong><small>${c.summary}</small>`;
      b.onclick = () => addBlock(c.type);
      lib.appendChild(b);
    });
  });

  const pg = currentPage();
  const title = document.createElement('div');
  title.className = 'group-label';
  title.textContent = 'Page blocks';
  lib.appendChild(title);
  if (!pg || !pg.blocks.length) {
    const empty = document.createElement('div');
    empty.className = 'group-label';
    empty.textContent = '(empty — pick a block above)';
    lib.appendChild(empty);
    return;
  }
  pg.blocks.forEach((b) => {
    const meta = state.catalog[b.type] || { label: b.type };
    const btn = document.createElement('button');
    btn.className = 'block-btn' + (b.id === state.blockId ? ' selected' : '');
    btn.textContent = meta.label;
    btn.onclick = () => {
      state.blockId = b.id;
      renderInspector();
      renderLibrary();
    };
    lib.appendChild(btn);
  });
}

/* ---------- inspector ---------- */

function renderInspector() {
  const blk = currentBlock();
  $('#inspector-empty').hidden = !!blk;
  $('#inspector').hidden = !blk;
  if (!blk) return;
  const meta = state.catalog[blk.type] || { label: blk.type };
  $('#block-type-label').textContent = meta.label;
  renderTab();
}

function renderTab() {
  const blk = currentBlock();
  if (!blk) return;
  const body = $('#tab-content');
  body.innerHTML = '';
  if (state.tab === 'content') renderContentTab(body, blk);
  else if (state.tab === 'style') renderStyleTab(body, blk);
  else if (state.tab === 'animation') renderAnimationTab(body, blk);
  else renderThreeTab(body, blk);
}

function setContent(blk, key, value) {
  snapshot();
  blk.content = blk.content || {};
  if (value === '' || value === null || value === undefined) delete blk.content[key];
  else blk.content[key] = value;
  scheduleSave();
  renderPreview();
}

/* ---------- content tab ---------- */

function renderContentTab(body, blk) {
  const meta = state.catalog[blk.type];
  if (meta && meta.fields) {
    meta.fields.forEach((f) => {
      body.appendChild(fieldEl(blk, f));
    });
  }
  // generic list items (features, testimonials, pricing, faq, tilt)
  if (blk.type === 'features' || blk.type === 'testimonials' || blk.type === 'pricing' || blk.type === 'faq' || blk.type === 'tilt3d') {
    renderItemsEditor(body, blk, 'items');
  }
  // plain string lists
  if (blk.type === 'nav' || blk.type === 'trust' || blk.type === 'footer') {
    renderStringList(body, blk, 'links', 'links (one per line)');
    if (blk.type === 'trust') renderStringList(body, blk, 'logos', 'logos (one per line)');
  }
}

function fieldEl(blk, f) {
  const wrap = document.createElement('div');
  wrap.className = 'field';
  const val = blk.content ? blk.content[f.key] : undefined;
  let input;
  switch (f.kind) {
    case 'textarea':
      input = document.createElement('textarea');
      input.rows = 3;
      input.value = val || '';
      break;
    case 'number':
      input = document.createElement('input');
      input.type = 'number';
      input.step = '0.1';
      input.value = val === undefined ? '' : val;
      break;
    case 'select': {
      input = document.createElement('select');
      (f.options || []).forEach((o) => {
        const op = document.createElement('option');
        op.value = o.value;
        op.textContent = o.label;
        input.appendChild(op);
      });
      input.value = val || '';
      break;
    }
    case 'checkbox':
      wrap.classList.remove('field');
      wrap.className = 'checkbox-row';
      input = document.createElement('input');
      input.type = 'checkbox';
      input.checked = !!val;
      const lbl = document.createElement('label');
      lbl.textContent = f.label;
      wrap.appendChild(input);
      wrap.appendChild(lbl);
      input.onchange = () => setContent(blk, f.key, input.checked);
      return wrap;
    case 'image':
      return imageField(blk, f);
    default: {
      input = document.createElement('input');
      input.type = 'text';
      input.value = val || '';
    }
  }
  input.oninput = () => setContent(blk, f.key, input.value);
  const label = document.createElement('label');
  label.textContent = f.label;
  wrap.appendChild(label);
  wrap.appendChild(input);
  return wrap;
}

function imageField(blk, f) {
  const wrap = document.createElement('div');
  wrap.className = 'field';
  const label = document.createElement('label');
  label.textContent = f.label;
  const input = document.createElement('input');
  input.type = 'text';
  input.placeholder = 'https://… or upload';
  input.value = blk.content[f.key] || '';
  input.oninput = () => setContent(blk, f.key, input.value);
  const up = document.createElement('button');
  up.className = 'btn ghost sm';
  up.textContent = 'Upload';
  up.style.marginTop = '4px';
  const file = document.createElement('input');
  file.type = 'file';
  file.hidden = true;
  file.onchange = async () => {
    if (!file.files.length) return;
    const fd = new FormData();
    fd.append('file', file.files[0]);
    try {
      const r = await fetch(`/api/projects/${encodeURIComponent(state.name)}/assets/upload`, { method: 'POST', body: fd });
      const j = await r.json();
      if (!r.ok) throw new Error(j.error || 'upload failed');
      input.value = j.path;
      setContent(blk, f.key, j.path);
      toast('uploaded');
    } catch (e) {
      toast(e.message, 3000);
    }
  };
  up.onclick = () => file.click();
  wrap.appendChild(label);
  wrap.appendChild(input);
  wrap.appendChild(up);
  wrap.appendChild(file);
  return wrap;
}

function renderItemsEditor(body, blk, key) {
  const label = document.createElement('div');
  label.className = 'group-label';
  label.textContent = key;
  body.appendChild(label);

  const list = blk.content[key] || [];
  const container = document.createElement('div');
  body.appendChild(container);

  function draw() {
    container.innerHTML = '';
    list.forEach((item, i) => {
      const card = document.createElement('div');
      card.className = 'item-editor';
      const rm = document.createElement('button');
      rm.className = 'item-remove';
      rm.textContent = '✕';
      rm.onclick = () => {
        snapshot();
        list.splice(i, 1);
        scheduleSave();
        renderPreview();
        draw();
      };
      card.appendChild(rm);
      const fields = document.createElement('div');
      fields.className = 'item-fields';
      const keys = Object.keys(item);
      keys.forEach((k) => {
        const fw = document.createElement('div');
        fw.className = 'field';
        const fl = document.createElement('label');
        fl.textContent = k;
        fw.appendChild(fl);
        if (Array.isArray(item[k])) {
          const ta = document.createElement('textarea');
          ta.rows = 3;
          ta.value = item[k].join('\n');
          ta.oninput = () => {
            snapshot();
            item[k] = ta.value.split('\n').filter((x) => x.trim());
            scheduleSave();
            renderPreview();
          };
          fw.appendChild(ta);
        } else {
          const inp = document.createElement('input');
          inp.value = item[k] || '';
          inp.oninput = () => {
            snapshot();
            item[k] = inp.value;
            scheduleSave();
            renderPreview();
          };
          fw.appendChild(inp);
        }
        fields.appendChild(fw);
      });
      card.appendChild(fields);
      container.appendChild(card);
    });
  }
  draw();

  const add = document.createElement('button');
  add.className = 'btn ghost sm item-add';
  add.textContent = '+ Add item';
  add.onclick = () => {
    snapshot();
    const seed = list[0] ? Object.keys(list[0]).reduce((m, k) => ((m[k] = Array.isArray(list[0][k]) ? [] : ''), m), {}) : { title: '', body: '' };
    list.push(seed);
    scheduleSave();
    renderPreview();
    draw();
  };
  body.appendChild(add);
}

function renderStringList(body, blk, key, labelText) {
  const fw = document.createElement('div');
  fw.className = 'field';
  const fl = document.createElement('label');
  fl.textContent = labelText;
  const ta = document.createElement('textarea');
  ta.rows = 3;
  ta.value = (blk.content[key] || []).join('\n');
  ta.oninput = () => setContent(blk, key, ta.value.split('\n').filter((x) => x.trim()));
  fw.appendChild(fl);
  fw.appendChild(ta);
  body.appendChild(fw);
}

/* ---------- style tab ---------- */

function renderStyleTab(body, blk) {
  blk.style = blk.style || {};
  const fields = [
    ['background-color', 'Background', 'color'],
    ['color', 'Text color', 'color'],
    ['padding', 'Padding', 'text'],
    ['text-align', 'Text align', 'select:left:center:right'],
    ['border-radius', 'Radius', 'text'],
    ['max-width', 'Max width', 'text'],
  ];
  fields.forEach(([key, label, kind]) => {
    const fw = document.createElement('div');
    fw.className = 'field';
    const fl = document.createElement('label');
    fl.textContent = label;
    let input;
    if (kind.startsWith('select:')) {
      input = document.createElement('select');
      kind.split(':').slice(1).forEach((v) => {
        const o = document.createElement('option');
        o.value = v;
        o.textContent = v;
        input.appendChild(o);
      });
      input.value = blk.style[key] || '';
      input.onchange = () => setStyle(blk, key, input.value);
    } else if (kind === 'color') {
      input = document.createElement('input');
      input.type = 'color';
      input.value = cssColor(blk.style[key]);
      input.oninput = () => setStyle(blk, key, input.value);
    } else {
      input = document.createElement('input');
      input.type = 'text';
      input.value = blk.style[key] || '';
      input.oninput = () => setStyle(blk, key, input.value);
    }
    fw.appendChild(fl);
    fw.appendChild(input);
    body.appendChild(fw);
  });
}

function setStyle(blk, key, value) {
  snapshot();
  blk.style = blk.style || {};
  if (value === '' || value === 'auto' && key !== 'max-width') delete blk.style[key];
  else blk.style[key] = value;
  scheduleSave();
  renderPreview();
}

function cssColor(v) {
  if (!v) return '#121829';
  if (/^#/.test(v)) return v;
  return '#6366f1';
}

/* ---------- animation tab ---------- */

function renderAnimationTab(body, blk) {
  const a = blk.animation;
  const noneSel = document.createElement('select');
  noneSel.innerHTML = `<option value="">None</option><option value="entrance">Entrance (on scroll)</option><option value="hover">Hover</option><option value="loop">Loop</option><option value="scrub">Scroll scrub</option>`;
  noneSel.value = a ? a.kind : '';
  noneSel.onchange = () => {
    snapshot();
    if (!noneSel.value) { blk.animation = null; }
    else {
      blk.animation = { kind: noneSel.value, preset: firstPreset(noneSel.value), duration: 0.7, delay: 0, easing: 'cubic-bezier(0.22,1,0.36,1)', stagger: 0.12, parallax: 0.3 };
      blk.animation = Object.assign(blk.animation, a || {});
      blk.animation.kind = noneSel.value;
    }
    scheduleSave();
    renderPreview();
    renderInspector();
  };
  body.appendChild(fieldRow('Animation', noneSel));

  if (!a) return;

  const presetSel = document.createElement('select');
  (state.presets[a.kind] || [a.preset]).forEach((p) => {
    const o = document.createElement('option');
    o.value = p;
    o.textContent = p;
    presetSel.appendChild(o);
  });
  presetSel.value = a.preset;
  presetSel.onchange = () => { snapshot(); a.preset = presetSel.value; saveAn(); };
  body.appendChild(fieldRow('Preset', presetSel));

  const dur = numField(a.duration, (v) => { snapshot(); a.duration = v; saveAn(); });
  body.appendChild(fieldRow('Duration (s)', dur));

  if (a.kind === 'entrance') {
    const delay = numField(a.delay, (v) => { snapshot(); a.delay = v; saveAn(); });
    body.appendChild(fieldRow('Delay (s)', delay));
    if (String(a.preset).startsWith('stagger')) {
      const stag = numField(a.stagger, (v) => { snapshot(); a.stagger = v; saveAn(); });
      body.appendChild(fieldRow('Stagger (s)', stag));
    }
  }
  if (a.kind === 'scrub') {
    const para = numField(a.parallax, (v) => { snapshot(); a.parallax = v; saveAn(); });
    body.appendChild(fieldRow('Parallax strength', para));
  }
  const ease = document.createElement('input');
  ease.type = 'text';
  ease.value = a.easing;
  ease.oninput = () => { snapshot(); a.easing = ease.value; saveAn(); };
  body.appendChild(fieldRow('Easing', ease));
}

function firstPreset(kind) {
  const p = state.presets[kind];
  return p && p[0] ? p[0] : 'fade-up';
}

function numField(value, onChange) {
  const input = document.createElement('input');
  input.type = 'number';
  input.step = '0.05';
  input.value = value;
  input.oninput = () => onChange(parseFloat(input.value) || 0);
  return input;
}

function saveAn() {
  scheduleSave();
  renderPreview();
}

function fieldRow(label, input) {
  const fw = document.createElement('div');
  fw.className = 'field';
  const fl = document.createElement('label');
  fl.textContent = label;
  fw.appendChild(fl);
  fw.appendChild(input);
  return fw;
}

/* ---------- 3D tab ---------- */

function renderThreeTab(body, blk) {
  const t = blk.transform3d || { rotateX: 0, rotateY: 0, rotateZ: 0, translateX: 0, translateY: 0, translateZ: 0, scale: 0, transformOrigin: '' };
  const nums = [
    ['rotateX', 'Rotate X'],
    ['rotateY', 'Rotate Y'],
    ['rotateZ', 'Rotate Z'],
    ['translateX', 'Translate X'],
    ['translateY', 'Translate Y'],
    ['translateZ', 'Translate Z'],
    ['scale', 'Scale'],
  ];
  const row = document.createElement('div');
  row.className = 'field-row';
  nums.forEach(([key, label]) => {
    const fw = document.createElement('div');
    fw.className = 'field';
    const fl = document.createElement('label');
    fl.textContent = label;
    const inp = document.createElement('input');
    inp.type = 'number';
    inp.step = '1';
    inp.value = t[key] || 0;
    inp.oninput = () => {
      snapshot();
      const nt = Object.assign({}, blk.transform3d || {}, { [key]: parseFloat(inp.value) || 0 });
      blk.transform3d = nt;
      scheduleSave();
      renderPreview();
    };
    fw.appendChild(fl);
    fw.appendChild(inp);
    row.appendChild(fw);
  });
  body.appendChild(row);

  const persp = document.createElement('input');
  persp.type = 'text';
  persp.value = t.perspective || '';
  persp.placeholder = 'e.g. 1200px';
  persp.oninput = () => {
    snapshot();
    blk.transform3d = Object.assign({}, blk.transform3d || {}, { perspective: persp.value });
    scheduleSave();
    renderPreview();
  };
  body.appendChild(fieldRow('Perspective', persp));

  const origin = document.createElement('input');
  origin.type = 'text';
  origin.value = t.transformOrigin || '';
  origin.oninput = () => {
    snapshot();
    blk.transform3d = Object.assign({}, blk.transform3d || {}, { transformOrigin: origin.value });
    scheduleSave();
    renderPreview();
  };
  body.appendChild(fieldRow('Transform origin', origin));

  const clear = document.createElement('button');
  clear.className = 'btn ghost sm';
  clear.textContent = 'Reset 3D transform';
  clear.onclick = () => {
    snapshot();
    blk.transform3d = null;
    scheduleSave();
    renderPreview();
    renderInspector();
  };
  body.appendChild(clear);
}

/* ---------- tokens modal ---------- */

function renderTokens() {
  const wrap = $('#tokens-fields');
  wrap.innerHTML = '';
  const t = state.doc.tokens || {};
  const fields = [
    ['background', 'Background', 'color'],
    ['surface', 'Surface', 'color'],
    ['text', 'Text', 'color'],
    ['muted', 'Muted', 'color'],
    ['accent', 'Accent', 'color'],
    ['onAccent', 'On accent', 'color'],
    ['fontFamily', 'Font family', 'text'],
    ['fontSize', 'Font size', 'text'],
    ['radius', 'Radius', 'text'],
    ['maxWidth', 'Max width', 'text'],
    ['gutter', 'Gutter', 'text'],
    ['easeDefault', 'Easing', 'text'],
  ];
  fields.forEach(([key, label, kind]) => {
    const fw = document.createElement('div');
    fw.className = 'field';
    const fl = document.createElement('label');
    fl.textContent = label;
    let input;
    if (kind === 'color') {
      input = document.createElement('input');
      input.type = 'color';
      input.value = cssColor(t[key]);
    } else {
      input = document.createElement('input');
      input.type = 'text';
      input.value = t[key] || '';
    }
    input.oninput = () => {
      snapshot();
      state.doc.tokens = state.doc.tokens || {};
      state.doc.tokens[key] = input.value;
      scheduleSave();
      renderPreview();
    };
    fw.appendChild(fl);
    fw.appendChild(input);
    wrap.appendChild(fw);
  });
}

/* ---------- exports ---------- */

function exportAs(fmt) {
  if (!state.name || !state.pageId) return;
  window.location = `/api/export/${encodeURIComponent(state.name)}/${fmt}?page=${encodeURIComponent(state.pageId)}`;
}

/* ---------- wiring ---------- */

function wire() {
  $('#project-select').onchange = (e) => selectProject(e.target.value);
  $('#new-project').onclick = () => { state.projects = state.projects || []; showWelcome(); };
  $('#page-select').onchange = (e) => selectPage(e.target.value);
  $('#add-page').onclick = addPage;
  $('#tokens-btn').onclick = () => {
    renderTokens();
    $('#tokens-modal').hidden = false;
  };
  $('#tokens-close').onclick = () => ($('#tokens-modal').hidden = true);
  $('#block-up').onclick = () => moveBlock(-1);
  $('#block-down').onclick = () => moveBlock(1);
  $('#block-delete').onclick = deleteBlock;
  $('#export-html').onclick = () => exportAs('html');
  $('#export-png').onclick = () => exportAs('png');
  $('#export-pdf').onclick = () => exportAs('pdf');
  $('#export-mp4').onclick = () => exportAs('mp4');
  $('#export-gif').onclick = () => exportAs('gif');
  document.querySelectorAll('.tab').forEach((b) => {
    b.onclick = () => {
      document.querySelectorAll('.tab').forEach((x) => x.classList.remove('active'));
      b.classList.add('active');
      state.tab = b.dataset.tab;
      renderInspector();
    };
  });
}

/* ---------- helpers ---------- */

function newId(prefix) {
  const rnd = Math.random().toString(36).slice(2, 10);
  return prefix + '_' + rnd;
}

function defaultContent(type) {
  return {
    nav: { logo: 'Acme', links: ['Features', 'Pricing'], cta: 'Get started', ctaHref: '#pricing' },
    hero: { badge: 'New', title: 'A great headline', subtitle: 'Supporting copy goes here.', primary: 'Start now', secondary: 'Learn more', image: '' },
    trust: { title: 'Trusted by teams', logos: ['Acme', 'Globex', 'Initech'] },
    features: { title: 'Features', subtitle: 'What you get.', items: [
      { icon: '⚡', title: 'Fast', body: 'Describe it.' },
      { icon: '🎨', title: 'Beautiful', body: 'Describe it.' },
      { icon: '🧊', title: '3D ready', body: 'Describe it.' },
    ] },
    testimonials: { title: 'Testimonials', items: [
      { quote: 'Great tool.', name: 'Alex', role: 'Founder' },
      { quote: 'Loved it.', name: 'Sam', role: 'Engineer' },
    ] },
    pricing: { title: 'Pricing', items: [
      { name: 'Free', price: '$0', features: ['Basic'], cta: 'Start' },
      { name: 'Pro', price: '$9', features: ['Advanced'], cta: 'Go Pro' },
    ] },
    faq: { title: 'FAQ', items: [{ q: 'Question?', a: 'Answer.' }] },
    cta: { title: 'Call to action', subtitle: 'Subtext.', primary: 'Start', secondary: 'Contact' },
    contact: { title: 'Contact', subtitle: 'Say hi.', email: 'hello@example.com', button: 'Send' },
    footer: { brand: 'Acme', tagline: 'Ship fast.', links: ['Features', 'Pricing'], copyright: '© 2026 Acme' },
    text: { heading: 'A heading', body: 'Some text.' },
    image: { src: '', alt: 'Image', caption: '' },
    button: { label: 'Learn more', href: '#' },
    divider: {},
    scene3d: { title: '3D scene', subtitle: 'Orbit the model.', model: '', rotationSpeed: 0.5, light: 'studio', background: 'transparent', autoRotate: true, showControls: true, height: '420' },
    tilt3d: { title: 'Tilt cards', subtitle: 'Hover me.', items: [
      { title: 'Card one', body: 'Text.' },
      { title: 'Card two', body: 'Text.' },
      { title: 'Card three', body: 'Text.' },
    ] },
    parallax: { title: 'Depth', subtitle: 'Scroll to feel it.', speed: 0.25 },
  }[type] || {};
}

init();
wire();
