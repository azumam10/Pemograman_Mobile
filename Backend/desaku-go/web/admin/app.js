// Panel pegawai desa DesaKu. Tanpa framework dan tanpa build.
// Keamanan: semua teks dirender lewat textContent (fungsi h), tidak pernah innerHTML,
// sehingga isian warga (nama, jawaban formulir, alasan) tidak bisa menyuntikkan skrip.
'use strict';

const API = '/graphql';
const store = {
  get token() { return sessionStorage.getItem('desaku_token'); },
  set token(v) { v ? sessionStorage.setItem('desaku_token', v) : sessionStorage.removeItem('desaku_token'); },
};
let ME = null;

// ------------------------------------------------------------------ util DOM
function h(tag, props, ...kids) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(props || {})) {
    if (v == null || v === false) continue;
    if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
    else if (k === 'class') el.className = v;
    else if (k === 'value') el.value = v;
    else if (v === true) el.setAttribute(k, '');
    else el.setAttribute(k, v);
  }
  for (const kid of kids.flat(Infinity)) {
    if (kid == null || kid === false) continue;
    el.append(kid.nodeType ? kid : document.createTextNode(String(kid)));
  }
  return el;
}
const fmt = (iso) => iso ? new Date(iso).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' }) : '—';
const fmtDate = (iso) => iso ? new Date(iso).toLocaleDateString('id-ID', { dateStyle: 'medium' }) : '—';
const bytes = (n) => n > 1048576 ? (n / 1048576).toFixed(1) + ' MB' : Math.max(1, Math.round(n / 1024)) + ' KB';
const toLocalInput = (iso) => { const d = new Date(iso); d.setMinutes(d.getMinutes() - d.getTimezoneOffset()); return d.toISOString().slice(0, 16); };

function toast(msg) {
  const t = h('div', { class: 'toast' }, msg);
  document.body.append(t);
  setTimeout(() => t.remove(), 3200);
}

function badge(text, kind) { return h('span', { class: 'badge ' + (kind ? 'b-' + kind : '') }, text); }
const STATUS_KIND = { SENT: 'info', VERIFYING: 'warn', NEEDS_FIX: 'warn', APPROVED: 'ok', REJECTED: 'bad',
  PENDING: 'warn', VERIFIED: 'ok', pending: 'warn', sent: 'ok', failed: 'bad', skipped: '' };

function modal(title, body, actions) {
  const bg = h('div', { class: 'modal-bg', onclick: (e) => { if (e.target === bg) bg.remove(); } });
  const close = () => bg.remove();
  bg.append(h('div', { class: 'modal' }, h('h2', null, title), body,
    h('div', { class: 'acts' }, actions(close))));
  document.body.append(bg);
  return close;
}


// ------------------------------------------------------------------ ikon, avatar, peran
const ICONS = {
  home: ['M3 11l9-8 9 8v9a1 1 0 0 1-1 1h-5v-6H9v6H4a1 1 0 0 1-1-1z'],
  userCheck: ['M16 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2', 'M8.5 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8z', 'M17 11l2 2 4-4'],
  fileText: ['M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z', 'M14 2v6h6', 'M8 13h8', 'M8 17h8'],
  heart: ['M20.8 4.6a5.5 5.5 0 0 0-7.8 0L12 5.7l-1-1.1a5.5 5.5 0 0 0-7.8 7.8l1 1.1L12 21l7.8-7.5 1-1.1a5.5 5.5 0 0 0 0-7.8z'],
  calendar: ['M8 2v4', 'M16 2v4', 'M3 10h18', 'M5 4h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2z'],
  news: ['M4 22h16a2 2 0 0 0 2-2V4a2 2 0 0 0-2-2H8a2 2 0 0 0-2 2v16a2 2 0 0 1-2 2zm0 0a2 2 0 0 1-2-2v-9c0-1.1.9-2 2-2h2', 'M18 14h-8', 'M15 18h-5', 'M10 6h8v4h-8z'],
  send: ['M22 2L11 13', 'M22 2l-7 20-4-9-9-4z'],
  list: ['M8 6h13', 'M8 12h13', 'M8 18h13', 'M3 6h.01', 'M3 12h.01', 'M3 18h.01'],
  shield: ['M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z', 'M9 12l2 2 4-4'],
  server: ['M2 4h20v6H2z', 'M2 14h20v6H2z', 'M6 7h.01', 'M6 17h.01'],
  sun: ['M12 17a5 5 0 1 0 0-10 5 5 0 0 0 0 10z', 'M12 1v2', 'M12 21v2', 'M4.2 4.2l1.4 1.4', 'M18.4 18.4l1.4 1.4', 'M1 12h2', 'M21 12h2', 'M4.2 19.8l1.4-1.4', 'M18.4 5.6l1.4-1.4'],
  moon: ['M21 12.8A9 9 0 1 1 11.2 3 7 7 0 0 0 21 12.8z'],
  menu: ['M3 12h18', 'M3 6h18', 'M3 18h18'],
  logout: ['M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4', 'M16 17l5-5-5-5', 'M21 12H9'],
  users: ['M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2', 'M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8z', 'M22 21v-2a4 4 0 0 0-3-3.9', 'M16 3.1a4 4 0 0 1 0 7.8'],
  clock: ['M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20z', 'M12 6v6l4 2'],
  alert: ['M10.3 3.9L1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0z', 'M12 9v4', 'M12 17h.01'],
  info: ['M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20z', 'M12 16v-4', 'M12 8h.01'],
  inbox: ['M22 12h-6l-2 3h-4l-2-3H2', 'M5.5 5.1L2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.5-6.9A2 2 0 0 0 16.8 4H7.2a2 2 0 0 0-1.7 1.1z'],
  plus: ['M12 5v14', 'M5 12h14'],
};
function icon(name, size = 18) {
  const NSV = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(NSV, 'svg');
  for (const [k, v] of Object.entries({ width: size, height: size, viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 1.9, 'stroke-linecap': 'round', 'stroke-linejoin': 'round', 'aria-hidden': 'true' })) svg.setAttribute(k, v);
  for (const d of ICONS[name] || []) { const p = document.createElementNS(NSV, 'path'); p.setAttribute('d', d); svg.append(p); }
  return svg;
}
function avatar(name) {
  let hsh = 0; for (const c of String(name)) hsh = (hsh * 31 + c.charCodeAt(0)) >>> 0;
  const ini = String(name).trim().split(/\s+/).slice(0, 2).map((w) => w[0]).join('').toUpperCase();
  return h('span', { class: 'avatar', style: `background:hsl(${hsh % 360} 42% 40%)`, 'aria-hidden': 'true' }, ini || '?');
}
const ROLE_LABEL = { SUPER_ADMIN: 'Super Admin', ADMIN: 'Admin', CONTENT_ADMIN: 'Admin Konten', RESIDENT: 'Warga' };
const roleBadge = (r) => h('span', { class: 'badge b-role-' + String(r).toLowerCase() }, ROLE_LABEL[r] || r);
const ago = (iso) => {
  if (!iso) return 'Belum pernah';
  const s = (Date.now() - new Date(iso)) / 1000;
  if (s < 90) return 'Baru saja'; if (s < 3600) return Math.round(s / 60) + ' menit lalu';
  if (s < 86400) return Math.round(s / 3600) + ' jam lalu'; if (s < 86400 * 30) return Math.round(s / 86400) + ' hari lalu';
  return fmtDate(iso);
};
const dur = (sec) => { const d = Math.floor(sec / 86400), hh = Math.floor((sec % 86400) / 3600), m = Math.floor((sec % 3600) / 60); return d ? `${d} hari ${hh} jam` : hh ? `${hh} jam ${m} menit` : `${m} menit`; };
function setTheme(t) { if (t) { document.documentElement.dataset.theme = t; localStorage.setItem('desaku_theme', t); } }
(function initTheme() { const t = localStorage.getItem('desaku_theme'); if (t) document.documentElement.dataset.theme = t; })();
const isDark = () => document.documentElement.dataset.theme === 'dark' || (!document.documentElement.dataset.theme && matchMedia('(prefers-color-scheme: dark)').matches);

// ------------------------------------------------------------------ GraphQL
class GqlError extends Error { constructor(m, code, fields) { super(m); this.code = code; this.fields = fields; } }

async function gql(query, variables, files) {
  const headers = {};
  if (store.token) headers.Authorization = 'Bearer ' + store.token;
  let body;
  if (files && Object.keys(files).length) { // spesifikasi graphql-multipart-request
    body = new FormData();
    body.append('operations', JSON.stringify({ query, variables }));
    const map = {}; const keys = Object.keys(files);
    keys.forEach((k, i) => { map[i] = ['variables.' + k]; });
    body.append('map', JSON.stringify(map));
    keys.forEach((k, i) => body.append(String(i), files[k]));
  } else {
    headers['Content-Type'] = 'application/json';
    body = JSON.stringify({ query, variables });
  }
  let res;
  try { res = await fetch(API, { method: 'POST', headers, body }); }
  catch { throw new GqlError('Server tidak terjangkau. Periksa koneksi.', 'NETWORK'); }
  const json = await res.json().catch(() => ({}));
  if (json.errors && json.errors.length) {
    const e = json.errors[0]; const x = e.extensions || {};
    if (x.code === 'UNAUTHENTICATED' && store.token) { store.token = null; ME = null; route(); }
    let msg = e.message;
    if (x.fields) msg += ' ' + Object.values(x.fields).flat().join(' ');
    throw new GqlError(msg, x.code, x.fields);
  }
  return json.data;
}

async function act(fn, okMsg) { // jalankan aksi, tampilkan hasil atau galat
  try { const r = await fn(); if (okMsg) toast(okMsg); return r; }
  catch (e) { toast('Gagal: ' + e.message); throw e; }
}

// ------------------------------------------------------------------ rute
const isFull = () => ME && (ME.role === 'ADMIN' || ME.role === 'SUPER_ADMIN');
const isSuper = () => ME && ME.role === 'SUPER_ADMIN';
const ACCESS = { staff: () => true, full: isFull, super: isSuper };
const PAGES = [
  { id: 'dashboard', label: 'Beranda', icon: 'home', access: 'staff', group: null, render: pDashboard },
  { id: 'warga', label: 'Verifikasi Warga', icon: 'userCheck', access: 'full', group: 'Layanan Warga', badge: 'pending', render: pResidents },
  { id: 'pengajuan', label: 'Pengajuan Bantuan', icon: 'fileText', access: 'full', group: 'Layanan Warga', badge: 'waiting', render: pApplications },
  { id: 'program', label: 'Program Bantuan', icon: 'heart', access: 'full', group: 'Layanan Warga', render: pPrograms },
  { id: 'kegiatan', label: 'Kegiatan', icon: 'calendar', access: 'staff', group: 'Konten & Kegiatan', render: pActivities },
  { id: 'berita', label: 'Berita & Pengumuman', icon: 'news', access: 'staff', group: 'Konten & Kegiatan', render: pNews },
  { id: 'pengiriman', label: 'Pengiriman Pesan', icon: 'send', access: 'full', group: 'Komunikasi', badge: 'failed', render: pDeliveries },
  { id: 'log', label: 'Log Aktivitas', icon: 'list', access: 'full', group: 'Administrasi', render: pLogs },
  { id: 'pengguna', label: 'Pengguna & Peran', icon: 'shield', access: 'super', group: 'Administrasi', render: pUsers },
  { id: 'sistem', label: 'Kondisi Sistem', icon: 'server', access: 'super', group: 'Administrasi', render: pSystem },
];
const COUNTS = { pending: 0, waiting: 0, failed: 0 };
const allowed = (p) => ACCESS[p.access]();

function parseHash() {
  const [id, arg] = (location.hash.replace(/^#\/?/, '') || 'dashboard').split('/');
  return { id, arg };
}

async function loadCounts() {
  if (!isFull()) return;
  try {
    const d = await gql('{ adminDashboard(range: 7) { kpi { pending waiting } } deliveries(perPage: 1) { failed } }');
    COUNTS.pending = d.adminDashboard.kpi.pending; COUNTS.waiting = d.adminDashboard.kpi.waiting; COUNTS.failed = d.deliveries.failed;
  } catch { /* lencana hanya pelengkap */ }
}

async function route() {
  const app = document.getElementById('app');
  Charts.hideTip();
  if (!store.token) { app.replaceChildren(loginView()); return; }
  if (!ME) {
    try { ME = (await gql('{ me { id name email role } }')).me; }
    catch { store.token = null; app.replaceChildren(loginView()); return; }
    if (ME.role === 'RESIDENT') { store.token = null; ME = null; app.replaceChildren(loginView('Akun warga tidak dapat membuka panel ini.')); return; }
  }
  const { id, arg } = parseHash();
  const page = PAGES.find((p) => p.id === id && allowed(p)) || PAGES[0];
  const main = h('main', { class: 'main', id: 'main' }, skeleton());
  const shell = h('div', { class: 'shell' }, sidebar(page.id, shellClose), h('div', { class: 'scrim', onclick: shellClose }), h('div', { class: 'content' }, topbar(page), main));
  function shellClose() { shell.classList.remove('open'); }
  shell._open = () => shell.classList.toggle('open');
  app.replaceChildren(shell);
  window.__shell = shell;
  loadCounts().then(() => { const nav = shell.querySelector('.nav'); if (nav) nav.replaceWith(navEl(page.id, shellClose)); });
  try { main.replaceChildren(...[await page.render(arg)].flat().filter(Boolean)); }
  catch (e) { main.replaceChildren(h('div', { class: 'alert err' }, icon('alert'), 'Gagal memuat: ' + e.message)); }
  document.title = page.label + ' · DesaKu';
}
window.addEventListener('hashchange', route);

function skeleton() {
  return h('div', null, h('div', { class: 'skel', style: 'height:30px;width:240px;margin-bottom:22px' }),
    h('div', { class: 'grid g-kpi' }, [1, 2, 3, 4].map(() => h('div', { class: 'skel', style: 'height:104px' }))),
    h('div', { class: 'skel', style: 'height:260px' }));
}

function navEl(active, close) {
  const groups = []; const seen = new Map();
  for (const p of PAGES.filter(allowed)) {
    const key = p.group || '';
    if (!seen.has(key)) { seen.set(key, { label: p.group, items: [] }); groups.push(seen.get(key)); }
    seen.get(key).items.push(p);
  }
  return h('nav', { class: 'nav', 'aria-label': 'Menu utama' }, groups.map((g) => h('div', { class: 'nav-group' }, g.label ? h('div', { class: 'nav-label' }, g.label) : null,
    g.items.map((p) => h('a', { href: '#/' + p.id, class: p.id === active ? 'on' : '', 'aria-current': p.id === active ? 'page' : null, onclick: close },
      icon(p.icon), p.label, p.badge && COUNTS[p.badge] ? h('span', { class: 'count' + (p.badge === 'failed' ? ' bad' : '') }, COUNTS[p.badge]) : null)))));
}

function sidebar(active, close) {
  return h('aside', { class: 'side' },
    h('div', { class: 'brand' }, h('div', { class: 'logo' }, 'D'), h('div', null, h('b', null, 'DesaKu'), h('span', null, 'Panel Pegawai Desa'))),
    navEl(active, close),
    h('div', { class: 'foot' }, isSuper() ? 'Mode Super Admin' : isFull() ? 'Mode Admin' : 'Mode Admin Konten'));
}

function topbar(page) {
  const themeBtn = h('button', { class: 'icon-btn ghost', title: 'Ganti tema', 'aria-label': 'Ganti tema terang/gelap', onclick: () => { setTheme(isDark() ? 'light' : 'dark'); themeBtn.replaceChildren(icon(isDark() ? 'sun' : 'moon')); route(); } }, icon(isDark() ? 'sun' : 'moon'));
  return h('header', { class: 'topbar' },
    h('button', { class: 'icon-btn ghost menu-btn', 'aria-label': 'Buka menu', onclick: () => window.__shell && window.__shell._open() }, icon('menu')),
    h('div', { class: 'crumb' }, page.group ? [page.group, h('span', null, '/')] : null, h('b', null, page.label)),
    h('div', { class: 'spacer' }), themeBtn,
    h('div', { class: 'userchip' }, avatar(ME.name), h('div', { class: 't' }, h('b', null, ME.name), h('span', null, ROLE_LABEL[ME.role]))),
    h('button', { class: 'icon-btn ghost', title: 'Keluar', 'aria-label': 'Keluar', onclick: logout }, icon('logout')));
}

function pageHead(title, desc, actions) {
  return h('div', { class: 'page-head' }, h('div', null, h('h1', null, title), desc ? h('p', null, desc) : null), actions ? h('div', { class: 'page-actions' }, actions) : null);
}

async function logout() {
  try { await gql('mutation { logout { message } }'); } catch { /* token mungkin sudah tidak berlaku */ }
  store.token = null; ME = null; route();
}

function loginView(msg) {
  const err = h('div', { class: 'alert err', style: 'display:' + (msg ? 'flex' : 'none') }, msg || '');
  const email = h('input', { type: 'email', autocomplete: 'username', required: true, placeholder: 'nama@desa.go.id' });
  const pass = h('input', { type: 'password', autocomplete: 'current-password', required: true });
  const btn = h('button', { class: 'p', style: 'width:100%;justify-content:center;margin-top:20px;padding:10px' }, 'Masuk');
  const form = h('form', { onsubmit: async (e) => {
    e.preventDefault(); btn.disabled = true; err.style.display = 'none';
    try {
      const d = await gql('mutation($e:String!,$p:String!){ adminLogin(email:$e,password:$p){ token user { id name role } } }', { e: email.value, p: pass.value });
      store.token = d.adminLogin.token; ME = null; route();
    } catch (x) { err.textContent = x.message; err.style.display = 'flex'; btn.disabled = false; }
  } }, h('h2', null, 'Masuk ke panel'), h('p', { class: 'muted', style: 'margin:0 0 22px' }, 'Khusus pegawai desa.'), err,
    h('label', null, 'Email'), email, h('label', null, 'Kata sandi'), pass, btn);
  return h('div', { class: 'login-wrap' },
    h('div', { class: 'login-hero' }, h('div', { class: 'brand', style: 'padding:0' }, h('div', { class: 'logo', style: 'background:rgba(255,255,255,.18);box-shadow:none' }, 'D'), h('b', { style: 'font-size:18px' }, 'DesaKu')),
      h('div', null, h('h1', null, 'Layanan desa, lebih dekat dan transparan.'), h('p', null, 'Verifikasi warga, proses pengajuan bantuan, kelola kegiatan dan pengumuman dalam satu tempat.')),
      h('span', { class: 'small', style: 'opacity:.7' }, 'Akses dicatat dalam log aktivitas.')),
    h('div', { class: 'login-card' }, form));
}

// ------------------------------------------------------------------ komponen
function pager(info, go) {
  if (!info || info.lastPage <= 1) return h('div');
  return h('div', { class: 'pager' }, h('span', null, `Halaman ${info.page} dari ${info.lastPage} · ${info.total} data`),
    h('div', null, h('button', { class: 'sm', disabled: info.page <= 1, onclick: () => go(info.page - 1) }, '‹ Sebelumnya'),
      h('button', { class: 'sm', disabled: info.page >= info.lastPage, onclick: () => go(info.page + 1) }, 'Berikutnya ›')));
}

function empty(text) { return h('div', { class: 'empty' }, icon('inbox', 30), h('span', null, text || 'Belum ada data.')); }

function table(cols, rows, onRow) {
  if (!rows.length) return empty();
  return h('div', { style: 'overflow:auto' }, h('table', null,
    h('thead', null, h('tr', null, cols.map((c) => h('th', null, c.t)))),
    h('tbody', null, rows.map((r) => h('tr', { class: onRow ? 'click' : '', onclick: onRow ? () => onRow(r) : null },
      cols.map((c) => h('td', null, c.f(r))))))));
}

function field(label, input) { return h('div', null, h('label', null, label), input); }

function person(name, sub) { return h('div', { class: 'who' }, avatar(name), h('div', { style: 'min-width:0' }, h('div', { class: 'n' }, name), sub ? h('div', { class: 'e' }, sub) : null)); }

// komponen yang memuat ulang dirinya: load(run, ...args) -> node(s)
function live(load) {
  const box = h('div');
  const run = async (...a) => {
    box.style.opacity = .55;
    try { box.replaceChildren(...[await load(run, ...a)].flat().filter(Boolean)); }
    catch (e) { box.replaceChildren(h('div', { class: 'alert err' }, icon('alert'), e.message)); }
    box.style.opacity = 1;
  };
  run();
  return box;
}

// ------------------------------------------------------------------ Beranda
const STATUS_COLOR = { 'Disetujui': 'var(--good)', 'Ditolak': 'var(--critical)', 'Perlu Perbaikan': 'var(--serious)', 'Dikirim': 'var(--c7)', 'Sedang Diverifikasi': 'var(--c3)',
  'Terverifikasi': 'var(--good)', 'Menunggu Verifikasi': 'var(--warning)' };
const colorOf = (label, i) => STATUS_COLOR[label] || `var(--c${(i % 8) + 1})`;

function kpiCard(ic, label, value, note, opts = {}) {
  return h('div', { class: 'card kpi' }, h('div', { class: 'top' }, h('span', { class: 'chip ' + (opts.tone || '') }, icon(ic, 16)), label),
    h('div', { class: 'v' }, value), h('div', { class: 'd' }, note || ''), opts.spark ? Charts.spark(opts.spark, opts.color) : null);
}
const deltaPill = (n, suffix = '') => h('span', { class: 'pill ' + (n > 0 ? 'up' : n < 0 ? 'down' : '') }, (n > 0 ? '▲ +' : n < 0 ? '▼ ' : '') + n + suffix);

function pDashboard() {
  let range = 30;
  return [pageHead('Beranda', `Halo, ${ME.name}. Ringkasan layanan desa.`),
    live(async function load(run, r) {
      if (r) range = r;
      const q = `query($r:Int){ adminDashboard(range: $r) { full kpi { verified residentsTotal newResidents newResidentsDelta pending waiting waitingLate apps appsDelta upcoming upcomingRegistered programsOpen programsTotal news announcements }
        newResidentsSeries { label title value } appsSeries { label title value } statusParts { label value } verificationParts { label value }
        programRows { label total segments { label value } } activities { id name sub value max percent state tone }
        pendingResidents { id name nikMasked createdAt } waitingApplications { id user { name } program { name } statusLabel submittedAt } latestNews { id title categoryLabel publishedAt } } }`;
      const d = (await gql(q, { r: range })).adminDashboard; const k = d.kpi;
      const filter = h('div', { class: 'toolbar' }, h('div', { class: 'seg', role: 'group', 'aria-label': 'Rentang waktu' }, [[7, '7 hari'], [30, '30 hari'], [90, '90 hari']].map(([v, l]) =>
        h('button', { class: v === range ? 'on' : '', 'aria-pressed': String(v === range), onclick: () => run(v) }, l))), h('span', { class: 'small muted' }, `Grafik dan angka "baru" mengikuti rentang ${range} hari terakhir`));
      const out = d.full ? [filter] : [];
      const meters = d.activities.map((a) => ({ name: a.name, sub: a.sub, state: a.state, value: a.value, max: a.max, percent: a.percent, tone: a.tone }));
      if (d.full) {
        out.push(h('div', { class: 'grid g-kpi' },
          kpiCard('users', 'Warga terverifikasi', k.verified, h('span', null, deltaPill(k.newResidents), ` baru`), { spark: d.newResidentsSeries.map((p) => p.value), color: 'var(--c1)' }),
          kpiCard('userCheck', 'Menunggu verifikasi', k.pending, k.pending ? 'Perlu ditinjau' : 'Semua sudah diproses', { tone: k.pending ? 'warn' : '' }),
          kpiCard('clock', 'Pengajuan menunggu', k.waiting, k.waitingLate ? h('span', { class: 'pill warn' }, `${k.waitingLate} lewat batas`) : 'Tidak ada yang terlambat', { tone: k.waitingLate ? 'bad' : 'info' }),
          kpiCard('fileText', 'Pengajuan masuk', k.apps, h('span', null, deltaPill(k.appsDelta), ' vs periode lalu'), { spark: d.appsSeries.map((p) => p.value), color: 'var(--c2)' }),
          kpiCard('heart', 'Program dibuka', `${k.programsOpen}/${k.programsTotal}`, 'dari seluruh program'),
          kpiCard('calendar', 'Kegiatan mendatang', k.upcoming, `${k.upcomingRegistered} pendaftar`, { tone: 'info' })));
        const rows = (pts) => pts.map((p) => [p.title, p.value]);
        out.push(h('div', { class: 'grid g-2' },
          Charts.card('Warga baru mendaftar', `Per hari, ${range} hari terakhir`, Charts.line({ points: d.newResidentsSeries, color: 'var(--c1)', unit: 'warga', label: 'Warga baru' }), { cols: ['Tanggal', 'Warga baru'], rows: rows(d.newResidentsSeries) }),
          Charts.card('Pengajuan bantuan masuk', `Per hari, ${range} hari terakhir`, Charts.line({ points: d.appsSeries, color: 'var(--c2)', unit: 'pengajuan', label: 'Pengajuan masuk' }), { cols: ['Tanggal', 'Pengajuan'], rows: rows(d.appsSeries) })));
        const sp = d.statusParts.map((p, i) => ({ ...p, color: colorOf(p.label, i) })), vp = d.verificationParts.map((p, i) => ({ ...p, color: colorOf(p.label, i) }));
        out.push(h('div', { class: 'grid g-2' },
          Charts.card('Status pengajuan', 'Posisi seluruh pengajuan saat ini', Charts.donut({ parts: sp, centerLabel: 'pengajuan', label: 'Status pengajuan' }), { cols: ['Status', 'Jumlah'], rows: sp.map((p) => [p.label, p.value]) }),
          Charts.card('Verifikasi warga', 'Status akun warga terdaftar', Charts.donut({ parts: vp, centerLabel: 'warga', label: 'Verifikasi warga' }), { cols: ['Status', 'Jumlah'], rows: vp.map((p) => [p.label, p.value]) })));
        const legend = d.statusParts.map((p, i) => ({ label: p.label, color: colorOf(p.label, i) }));
        const prow = d.programRows.map((r) => ({ label: r.label, parts: r.segments.map((s, i) => ({ ...s, color: colorOf(s.label, i) })) }));
        out.push(Charts.card('Pengajuan per program', 'Jumlah pengajuan dan komposisi statusnya', Charts.stacked({ rows: prow, legend }),
          { cols: ['Program', ...legend.map((l) => l.label)], rows: d.programRows.map((r) => [r.label, ...legend.map((l) => (r.segments.find((s) => s.label === l.label) || { value: 0 }).value)]) }));
        out.push(h('div', { class: 'grid g-2' },
          h('section', { class: 'card sec' }, h('div', { class: 'ch' }, h('div', null, h('h2', null, 'Keterisian kegiatan'), h('p', { class: 'sub' }, 'Kegiatan mendatang vs kuota'))), h('div', { class: 'cb' }, meters.length ? Charts.meters(meters) : empty('Belum ada kegiatan mendatang.'))),
          h('section', { class: 'card sec' }, h('div', { class: 'ch' }, h('div', null, h('h2', null, 'Perlu tindakan'), h('p', { class: 'sub' }, 'Antrean yang menunggu pegawai'))), h('div', { class: 'cb', style: 'padding:6px 6px 10px' },
            table([{ t: 'Warga menunggu verifikasi', f: (r) => person(r.name, r.nikMasked) }, { t: '', f: (r) => h('span', { class: 'small muted' }, fmt(r.createdAt)) }], d.pendingResidents, () => { location.hash = '#/warga'; }),
            table([{ t: 'Pengajuan menunggu', f: (r) => person(r.user ? r.user.name : '—', r.program.name) }, { t: '', f: (r) => badge(r.statusLabel, 'warn') }], d.waitingApplications, (r) => { location.hash = '#/pengajuan/' + r.id; })))));
      } else {
        out.push(h('div', { class: 'grid g-kpi' }, kpiCard('calendar', 'Kegiatan mendatang', k.upcoming, ''), kpiCard('users', 'Pendaftar kegiatan', k.upcomingRegistered, ''), kpiCard('news', 'Berita', k.news, ''), kpiCard('news', 'Pengumuman', k.announcements, '')));
        out.push(h('section', { class: 'card sec' }, h('div', { class: 'ch' }, h('div', null, h('h2', null, 'Keterisian kegiatan'))), h('div', { class: 'cb' }, meters.length ? Charts.meters(meters) : empty('Belum ada kegiatan mendatang.'))));
      }
      out.push(h('section', { class: 'card tbl' }, h('div', { class: 'ch' }, h('h2', null, 'Berita & pengumuman terbaru')),
        table([{ t: 'Judul', f: (r) => r.title }, { t: 'Jenis', f: (r) => badge(r.categoryLabel, r.categoryLabel === 'Pengumuman' ? 'warn' : 'info') }, { t: 'Terbit', f: (r) => fmt(r.publishedAt) }], d.latestNews, () => { location.hash = '#/berita'; })));
      return out;
    })];
}

// ------------------------------------------------------------------ Verifikasi warga
function pResidents() {
  let status = 'PENDING', query = '';
  return [pageHead('Verifikasi Warga', 'Periksa data warga yang mendaftar sebelum mereka dapat mengajukan bantuan.'),
    live(async function load(run, page = 1) {
      const d = (await gql(`query($s:VerificationStatus,$q:String,$p:Int){ residents(status:$s, query:$q, page:$p, perPage:15){ items { id name nikMasked kkMasked phone contactEmail verificationStatus rejectReason createdAt } pageInfo { total page perPage lastPage } } }`,
        { s: status, q: query || null, p: page })).residents;
      const tabs = h('div', { class: 'seg' }, [['PENDING', 'Menunggu'], ['VERIFIED', 'Terverifikasi'], ['REJECTED', 'Ditolak']].map(([v, l]) =>
        h('button', { class: v === status ? 'on' : '', onclick: () => { status = v; run(1); } }, l)));
      const search = h('input', { type: 'search', placeholder: 'Cari nama / NIK / HP…', value: query,
        onkeydown: (e) => { if (e.key === 'Enter') { query = e.target.value.trim(); run(1); } } });
      const reload = () => run(page);
      return [tabs, h('div', { class: 'row' }, search), h('div', { class: 'card tbl' }, table([
        { t: 'Nama', f: (r) => r.name }, { t: 'NIK', f: (r) => r.nikMasked }, { t: 'KK', f: (r) => r.kkMasked },
        { t: 'HP', f: (r) => r.phone ? '+62' + r.phone : '—' }, { t: 'Mendaftar', f: (r) => fmt(r.createdAt) },
        { t: status === 'REJECTED' ? 'Alasan' : 'Aksi', f: (r) => r.verificationStatus === 'PENDING'
          ? h('span', null, h('button', { class: 'p', onclick: () => approve(r, reload) }, 'Setujui'), ' ', h('button', { class: 'd', onclick: () => reject(r, reload) }, 'Tolak'))
          : (r.rejectReason || badge('Terverifikasi', 'ok')) },
      ], d.items), pager(d.pageInfo, run))];
    })];
}
async function approve(r, reload) {
  if (!confirm(`Setujui akun ${r.name}? Warga akan diberi tahu.`)) return;
  await act(() => gql('mutation($id:ID!){ approveResident(id:$id){ id } }', { id: r.id }), 'Akun disetujui'); reload();
}
function reject(r, reload) {
  const reason = h('textarea', { placeholder: 'Mis. foto KK tidak sesuai dengan NIK.' });
  modal('Tolak ' + r.name, h('div', null, h('p', { class: 'small muted' }, 'Alasan akan dikirim ke warga.'), field('Alasan penolakan', reason)), (close) => [
    h('button', { onclick: close }, 'Batal'),
    h('button', { class: 'd', onclick: async () => {
      await act(() => gql('mutation($id:ID!,$r:String!){ rejectResident(id:$id, reason:$r){ id } }', { id: r.id, r: reason.value }), 'Akun ditolak'); close(); reload();
    } }, 'Tolak akun')]);
}

// ------------------------------------------------------------------ Pengajuan bantuan
const APP_STATUSES = [['', 'Semua'], ['SENT', 'Terkirim'], ['VERIFYING', 'Diverifikasi'], ['NEEDS_FIX', 'Perlu perbaikan'], ['APPROVED', 'Disetujui'], ['REJECTED', 'Ditolak']];

function pApplications(arg) { return arg ? appDetail(arg) : appList(); }

function appList() {
  let status = '', query = '';
  return [pageHead('Pengajuan Bantuan', 'Klik pengajuan untuk memeriksa berkas dan mengubah status.'),
    live(async function load(run, page = 1) {
      const d = (await gql(`query($s:ApplicationStatus,$q:String,$p:Int){ adminApplications(status:$s, query:$q, page:$p, perPage:15){ items { id user { name nikMasked } program { name } status statusLabel submittedAt } pageInfo { total page perPage lastPage } } }`,
        { s: status || null, q: query || null, p: page })).adminApplications;
      return [h('div', { class: 'seg' }, APP_STATUSES.map(([v, l]) => h('button', { class: v === status ? 'on' : '', onclick: () => { status = v; run(1); } }, l))),
        h('div', { class: 'row' }, h('input', { type: 'search', placeholder: 'Cari nama pemohon…', value: query, onkeydown: (e) => { if (e.key === 'Enter') { query = e.target.value.trim(); run(1); } } })),
        h('div', { class: 'card tbl' }, table([{ t: '#', f: (r) => r.id }, { t: 'Pemohon', f: (r) => r.user ? r.user.name : '—' }, { t: 'Program', f: (r) => r.program.name },
          { t: 'Status', f: (r) => badge(r.statusLabel, STATUS_KIND[r.status]) }, { t: 'Diajukan', f: (r) => fmt(r.submittedAt) }], d.items, (r) => { location.hash = '#/pengajuan/' + r.id; }), pager(d.pageInfo, run))];
    })];
}

async function openDocument(d) {
  try {
    const res = await fetch(new URL(d.downloadUrl, location.origin).pathname, { headers: { Authorization: 'Bearer ' + store.token } });
    if (!res.ok) throw new Error('HTTP ' + res.status);
    window.open(URL.createObjectURL(await res.blob()), '_blank', 'noopener');
  } catch (e) { toast('Gagal membuka berkas: ' + e.message); }
}

function appDetail(id) {
  return live(async function load(run) {
    const a = (await gql(`query($id:ID!){ adminApplication(id:$id){ id status statusLabel reason submittedAt user { id name nikMasked kkMasked phone contactEmail }
      program { name } answers { label value } documents { id label fileName sizeBytes downloadUrl } history { status statusLabel reason time } } }`, { id })).adminApplication;
    const final = a.status === 'APPROVED' || a.status === 'REJECTED';
    const sel = h('select', null, [['VERIFYING', 'Sedang diverifikasi'], ['NEEDS_FIX', 'Perlu perbaikan'], ['APPROVED', 'Disetujui'], ['REJECTED', 'Ditolak']].map(([v, l]) => h('option', { value: v }, l)));
    const reason = h('textarea', { placeholder: 'Wajib diisi untuk "Perlu perbaikan" dan "Ditolak". Alasan dikirim ke warga.' });
    const save = h('button', { class: 'p', onclick: async () => {
      if (sel.value === 'APPROVED' && !confirm('Setujui pengajuan ini? Status akhir tidak dapat diubah lagi.')) return;
      if (sel.value === 'REJECTED' && !confirm('Tolak pengajuan ini? Status akhir tidak dapat diubah lagi.')) return;
      await act(() => gql('mutation($id:ID!,$s:ApplicationStatus!,$r:String){ changeApplicationStatus(applicationId:$id,status:$s,reason:$r){ id } }', { id, s: sel.value, r: reason.value.trim() || null }), 'Status diperbarui. Warga diberi tahu.'); run();
    } }, 'Simpan & beri tahu warga');
    return [h('p', null, h('a', { href: '#/pengajuan' }, '‹ Kembali')), pageHead(`Pengajuan #${a.id}`, a.program.name),
      h('div', { class: 'card' }, h('h2', null, 'Pemohon'), h('dl', { class: 'kv' },
        h('dt', null, 'Nama'), h('dd', null, a.user ? a.user.name : '—'), h('dt', null, 'NIK'), h('dd', null, a.user && a.user.nikMasked),
        h('dt', null, 'KK'), h('dd', null, a.user && a.user.kkMasked), h('dt', null, 'HP'), h('dd', null, a.user && a.user.phone ? '+62' + a.user.phone : '—'),
        h('dt', null, 'Email'), h('dd', null, (a.user && a.user.contactEmail) || '—'), h('dt', null, 'Status'), h('dd', null, badge(a.statusLabel, STATUS_KIND[a.status]), a.reason ? '  ' + a.reason : ''))),
      h('div', { class: 'card' }, h('h2', null, 'Jawaban formulir'), a.answers.length ? h('dl', { class: 'kv' }, a.answers.flatMap((x) => [h('dt', null, x.label), h('dd', null, x.value)])) : h('p', { class: 'muted' }, 'Tidak ada.')),
      h('div', { class: 'card' }, h('h2', null, 'Dokumen'), table([{ t: 'Dokumen', f: (d) => d.label }, { t: 'Berkas', f: (d) => d.fileName }, { t: 'Ukuran', f: (d) => bytes(d.sizeBytes) },
        { t: '', f: (d) => h('button', { onclick: () => openDocument(d) }, 'Buka') }], a.documents)),
      h('div', { class: 'card' }, h('h2', null, 'Ubah status'), final ? h('div', { class: 'alert note' }, icon('info'), 'Status akhir (disetujui/ditolak) tidak dapat diubah lagi.') : [field('Status baru', sel), field('Alasan', reason), h('p', null, save)]),
      h('div', { class: 'card' }, h('h2', null, 'Riwayat'), h('div', { class: 'hist' }, a.history.map((x) => h('div', null, h('b', null, x.statusLabel), ' · ', h('span', { class: 'muted small' }, fmt(x.time)), x.reason ? h('div', { class: 'small' }, x.reason) : null))))];
  });
}

// ------------------------------------------------------------------ Program bantuan
function pPrograms() {
  return [pageHead('Program Bantuan', 'Atur jenis bantuan, formulir, dan dokumen yang diminta dari warga.'),
    live(async function load(run) {
      const d = (await gql('{ adminPrograms(perPage:50){ items { id name isActive isOpen periodStart periodEnd applicationsCount } } }')).adminPrograms;
      return [h('p', null, h('button', { class: 'p', onclick: () => programForm(null, run) }, '+ Program baru')),
        h('div', { class: 'card tbl' }, table([{ t: 'Program', f: (r) => r.name }, { t: 'Periode', f: (r) => `${r.periodStart} s/d ${r.periodEnd}` },
          { t: 'Status', f: (r) => r.isOpen ? badge('Dibuka', 'ok') : badge(r.isActive ? 'Di luar periode' : 'Nonaktif') }, { t: 'Pengajuan', f: (r) => r.applicationsCount },
          { t: '', f: (r) => h('span', null, h('button', { onclick: () => programForm(r.id, run) }, 'Ubah'), ' ',
            h('button', { class: 'd', onclick: async () => { if (!confirm(`Hapus program "${r.name}"?`)) return;
              await act(() => gql('mutation($id:ID!){ deleteAidProgram(id:$id){ message } }', { id: r.id }), 'Program dihapus'); run(); } }, 'Hapus')) }], d.items))];
    })];
}

async function programForm(id, reload) {
  let p = { name: '', description: '', icon: 'volunteer_activism', requirements: [], requiredDocuments: ['Foto KTP', 'Foto KK'], formFields: [], periodStart: '', periodEnd: '', isActive: true };
  if (id) p = (await gql('query($id:ID!){ adminProgram(id:$id){ name description icon requirements requiredDocuments formFields { key label kind hint options } periodStart periodEnd isActive } }', { id })).adminProgram;
  const name = h('input', { value: p.name }), desc = h('textarea', { value: p.description }), icon = h('input', { value: p.icon });
  const req = h('textarea', { value: p.requirements.join('\n') }), docs = h('textarea', { value: p.requiredDocuments.join('\n') });
  const ps = h('input', { type: 'date', value: p.periodStart }), pe = h('input', { type: 'date', value: p.periodEnd });
  const active = h('input', { type: 'checkbox', style: 'width:auto' }); active.checked = p.isActive;
  const fieldsBox = h('div'); const rows = [];
  const addRow = (f = { key: '', label: '', kind: 'TEXT', hint: '', options: [] }) => {
    const r = { key: h('input', { placeholder: 'kunci', value: f.key }), label: h('input', { placeholder: 'label', value: f.label }),
      kind: h('select', null, ['TEXT', 'NUMBER', 'MULTILINE', 'CHOICE'].map((k) => h('option', { value: k }, k))), hint: h('input', { placeholder: 'petunjuk', value: f.hint || '' }),
      opts: h('input', { placeholder: 'opsi (pisah koma)', value: (f.options || []).join(', ') }) };
    r.kind.value = f.kind;
    r.el = h('div', { class: 'fr' }, r.key, r.label, r.kind, r.hint, r.opts, h('button', { class: 'd', onclick: () => { r.el.remove(); rows.splice(rows.indexOf(r), 1); } }, '×'));
    rows.push(r); fieldsBox.append(r.el);
  };
  p.formFields.forEach(addRow);
  const lines = (t) => t.value.split('\n').map((s) => s.trim()).filter(Boolean);
  modal(id ? 'Ubah program' : 'Program baru', h('div', null, field('Nama program', name), field('Deskripsi', desc), field('Ikon (nama ikon Material)', icon),
    field('Persyaratan (satu per baris)', req), field('Dokumen yang diminta (satu per baris, urutan = nomor dokumen)', docs),
    h('label', null, 'Kolom formulir'), h('p', { class: 'small muted' }, 'kunci · label · jenis · petunjuk · opsi (untuk CHOICE)'), fieldsBox, h('button', { onclick: () => addRow() }, '+ Kolom'),
    h('div', { class: 'row', style: 'margin-top:8px' }, field('Mulai', ps), field('Selesai', pe)), h('label', null, active, ' Program aktif')), (close) => [
    h('button', { onclick: close }, 'Batal'),
    h('button', { class: 'p', onclick: async () => {
      const input = { name: name.value, description: desc.value, icon: icon.value, requirements: lines(req), requiredDocuments: lines(docs),
        formFields: rows.map((r) => ({ key: r.key.value.trim(), label: r.label.value.trim(), kind: r.kind.value, hint: r.hint.value.trim() || null,
          options: r.kind.value === 'CHOICE' ? r.opts.value.split(',').map((s) => s.trim()).filter(Boolean) : null })),
        periodStart: ps.value, periodEnd: pe.value, isActive: active.checked };
      await act(() => id ? gql('mutation($id:ID!,$i:AidProgramInput!){ updateAidProgram(id:$id,input:$i){ id } }', { id, i: input })
        : gql('mutation($i:AidProgramInput!){ createAidProgram(input:$i){ id } }', { i: input }), 'Program disimpan');
      close(); reload();
    } }, 'Simpan')]);
}

// ------------------------------------------------------------------ Kegiatan
function pActivities() {
  return [pageHead('Kegiatan Desa', 'Kegiatan baru otomatis diumumkan ke warga terverifikasi.'),
    live(async function load(run, page = 1) {
      const d = (await gql('query($p:Int){ adminActivities(page:$p, perPage:15){ items { id title startsAt location category quota registered status isPast } pageInfo { total page perPage lastPage } } }', { p: page })).adminActivities;
      return [h('p', null, h('button', { class: 'p', onclick: () => activityForm(null, () => run(page)) }, '+ Kegiatan baru')),
        h('div', { class: 'card tbl' }, table([{ t: 'Kegiatan', f: (r) => r.title }, { t: 'Waktu', f: (r) => fmt(r.startsAt) }, { t: 'Lokasi', f: (r) => r.location },
          { t: 'Terisi', f: (r) => `${r.registered}/${r.quota}` }, { t: 'Status', f: (r) => r.status === 'CANCELLED' ? badge('Dibatalkan', 'bad') : r.isPast ? badge('Selesai') : badge('Aktif', 'ok') },
          { t: '', f: (r) => h('span', null, h('button', { onclick: () => participants(r) }, 'Peserta'), ' ', h('button', { onclick: () => activityForm(r, () => run(page)) }, 'Ubah'), ' ',
            r.status !== 'CANCELLED' && !r.isPast ? h('button', { class: 'd', onclick: async () => { if (!confirm(`Batalkan "${r.title}"? Semua peserta akan diberi tahu.`)) return;
              await act(() => gql('mutation($id:ID!){ cancelActivity(id:$id){ id } }', { id: r.id }), 'Kegiatan dibatalkan'); run(page); } }, 'Batalkan') : null) }], d.items), pager(d.pageInfo, run))];
    })];
}
function activityForm(a, reload) {
  const v = a || { title: '', description: '', startsAt: new Date(Date.now() + 7 * 864e5).toISOString(), location: '', organizer: '', category: '', quota: 50 };
  const f = { title: h('input', { value: v.title }), description: h('textarea', { value: v.description || '' }), startsAt: h('input', { type: 'datetime-local', value: toLocalInput(v.startsAt) }),
    location: h('input', { value: v.location }), organizer: h('input', { value: v.organizer || '' }), category: h('input', { value: v.category, placeholder: 'Kesehatan, Kebersihan, …' }), quota: h('input', { type: 'number', min: 1, value: v.quota }) };
  modal(a ? 'Ubah kegiatan' : 'Kegiatan baru', h('div', null, field('Judul', f.title), field('Deskripsi', f.description), field('Waktu mulai', f.startsAt), field('Lokasi', f.location), field('Penyelenggara', f.organizer), field('Kategori', f.category), field('Kuota peserta', f.quota)), (close) => [
    h('button', { onclick: close }, 'Batal'),
    h('button', { class: 'p', onclick: async () => {
      const input = { title: f.title.value, description: f.description.value, startsAt: new Date(f.startsAt.value).toISOString(), location: f.location.value, organizer: f.organizer.value, category: f.category.value, quota: parseInt(f.quota.value, 10) || 0 };
      await act(() => a ? gql('mutation($id:ID!,$i:ActivityInput!){ updateActivity(id:$id,input:$i){ id } }', { id: a.id, i: input }) : gql('mutation($i:ActivityInput!){ createActivity(input:$i){ id } }', { i: input }), 'Kegiatan disimpan');
      close(); reload();
    } }, 'Simpan')]);
}
async function participants(a) {
  const d = (await gql('query($id:ID!){ activityParticipants(activityId:$id){ id registeredAt user { name phone } } }', { id: a.id })).activityParticipants;
  modal('Peserta: ' + a.title, table([{ t: 'Nama', f: (r) => r.user.name }, { t: 'HP', f: (r) => r.user.phone ? '+62' + r.user.phone : '—' }, { t: 'Mendaftar', f: (r) => fmt(r.registeredAt) }], d), (close) => [h('button', { onclick: close }, 'Tutup')]);
}

// ------------------------------------------------------------------ Berita
function pNews() {
  return [pageHead('Berita & Pengumuman', 'Pengumuman yang diterbitkan akan dikirim ke warga terverifikasi.'),
    live(async function load(run, page = 1) {
      const d = (await gql('query($p:Int){ adminNews(page:$p, perPage:15){ items { id title body category categoryLabel publishedAt author } pageInfo { total page perPage lastPage } } }', { p: page })).adminNews;
      return [h('p', null, h('button', { class: 'p', onclick: () => newsForm(null, () => run(page)) }, '+ Tulis baru')),
        h('div', { class: 'card tbl' }, table([{ t: 'Judul', f: (r) => r.title }, { t: 'Jenis', f: (r) => badge(r.categoryLabel, r.category === 'PENGUMUMAN' ? 'warn' : 'info') }, { t: 'Terbit', f: (r) => fmt(r.publishedAt) }, { t: 'Penulis', f: (r) => r.author },
          { t: '', f: (r) => h('span', null, h('button', { onclick: () => newsForm(r, () => run(page)) }, 'Ubah'), ' ', h('button', { class: 'd', onclick: async () => { if (!confirm(`Hapus "${r.title}"?`)) return;
            await act(() => gql('mutation($id:ID!){ deleteNews(id:$id){ message } }', { id: r.id }), 'Dihapus'); run(page); } }, 'Hapus')) }], d.items), pager(d.pageInfo, run))];
    })];
}
function newsForm(n, reload) {
  const v = n || { title: '', body: '', category: 'BERITA', publishedAt: new Date().toISOString() };
  const f = { title: h('input', { value: v.title }), body: h('textarea', { value: v.body, style: 'min-height:160px' }),
    category: h('select', null, [['BERITA', 'Berita'], ['PENGUMUMAN', 'Pengumuman']].map(([a, b]) => h('option', { value: a }, b))), publishedAt: h('input', { type: 'datetime-local', value: toLocalInput(v.publishedAt) }),
    image: h('input', { type: 'file', accept: 'image/jpeg,image/png' }) };
  f.category.value = v.category;
  modal(n ? 'Ubah tulisan' : 'Tulisan baru', h('div', null, field('Judul', f.title), field('Jenis', f.category), field('Isi', f.body), field('Waktu terbit', f.publishedAt), field('Gambar (opsional, JPG/PNG)', f.image)), (close) => [
    h('button', { onclick: close }, 'Batal'),
    h('button', { class: 'p', onclick: async () => {
      const input = { title: f.title.value, body: f.body.value, category: f.category.value, publishedAt: new Date(f.publishedAt.value).toISOString(), image: null };
      const file = f.image.files[0];
      const upd = 'mutation($id:ID!,$i:NewsInput!){ updateNews(id:$id,input:$i){ id } }';
      const crt = 'mutation($i:NewsInput!){ createNews(input:$i){ id } }';
      await act(() => gql(n ? upd : crt, n ? { id: n.id, i: input } : { i: input }, file ? { 'i.image': file } : null), 'Tersimpan');
      close(); reload();
    } }, 'Simpan')]);
}

// ------------------------------------------------------------------ Pengiriman pesan
function pDeliveries() {
  let status = '';
  return [pageHead('Pengiriman Pesan', 'Pesan WhatsApp/email ke warga (OTP, status bantuan, kegiatan). Isi pesan dan tujuan lengkap sengaja tidak ditampilkan.'),
    live(async function load(run, page = 1) {
      const d = (await gql('query($s:String,$p:Int){ deliveries(status:$s, page:$p, perPage:20){ pending failed items { id channel kind recipientMasked status attempts lastError createdAt sentAt } pageInfo { total page perPage lastPage } } }', { s: status || null, p: page })).deliveries;
      return [d.failed ? h('div', { class: 'alert err' }, icon('alert'), `${d.failed} pesan gagal terkirim. Periksa pengaturan SMTP/WhatsApp di server, lalu kirim ulang.`) : null,
        h('div', { class: 'seg' }, [['', 'Semua'], ['pending', `Antre (${d.pending})`], ['sent', 'Terkirim'], ['failed', 'Gagal'], ['skipped', 'Dilewati']].map(([v, l]) => h('button', { class: v === status ? 'on' : '', onclick: () => { status = v; run(1); } }, l))),
        h('div', { class: 'card tbl' }, table([{ t: 'Waktu', f: (r) => fmt(r.createdAt) }, { t: 'Saluran', f: (r) => r.channel === 'whatsapp' ? 'WhatsApp' : 'Email' }, { t: 'Jenis', f: (r) => r.kind }, { t: 'Tujuan', f: (r) => r.recipientMasked },
          { t: 'Status', f: (r) => badge({ pending: 'Antre', sent: 'Terkirim', failed: 'Gagal', skipped: 'Dilewati' }[r.status] || r.status, STATUS_KIND[r.status]) }, { t: 'Catatan', f: (r) => r.lastError ? h('span', { class: 'small muted' }, r.lastError) : '' },
          { t: '', f: (r) => r.status === 'failed' && r.kind !== 'otp' && r.kind !== 'verify' ? h('button', { onclick: async () => { await act(() => gql('mutation($id:ID!){ retryDelivery(id:$id){ id } }', { id: r.id }), 'Dijadwalkan ulang'); run(page); } }, 'Kirim ulang') : '' }], d.items), pager(d.pageInfo, run))];
    })];
}

// ------------------------------------------------------------------ Log aktivitas
function pLogs() {
  return [pageHead('Log Aktivitas', 'Jejak tindakan pegawai (FR-30).'),
    live(async function load(run, page = 1) {
      const d = (await gql('query($p:Int){ activityLogs(page:$p, perPage:25){ items { id action description createdAt admin { name } } pageInfo { total page perPage lastPage } } }', { p: page })).activityLogs;
      return h('div', { class: 'card tbl' }, table([{ t: 'Waktu', f: (r) => fmt(r.createdAt) }, { t: 'Pegawai', f: (r) => r.admin ? r.admin.name : 'Sistem' }, { t: 'Tindakan', f: (r) => r.description }], d.items), pager(d.pageInfo, run));
    })];
}

// ------------------------------------------------------------------ Pengguna & peran (Super Admin)
const PERM = [
  ['Lihat beranda dan ringkasan', [1, 1, 1]], ['Kelola kegiatan', [1, 1, 1]], ['Tulis berita & pengumuman', [1, 1, 1]],
  ['Verifikasi warga', [0, 1, 1]], ['Proses pengajuan bantuan', [0, 1, 1]], ['Kelola program bantuan', [0, 1, 1]],
  ['Pengiriman pesan & log aktivitas', [0, 1, 1]], ['Kelola pengguna, peran, dan sandi', [0, 0, 1]], ['Kondisi sistem', [0, 0, 1]],
];

function pUsers() {
  let role = '', status = '', query = '';
  const roleTabs = [['', 'Semua'], ['SUPER_ADMIN', 'Super Admin'], ['ADMIN', 'Admin'], ['CONTENT_ADMIN', 'Admin Konten'], ['RESIDENT', 'Warga']];
  return [pageHead('Pengguna & Peran', 'Kelola akun pegawai dan warga: buat akun, atur peran, nonaktifkan, atau reset kata sandi. Semua tindakan tercatat di Log Aktivitas.'),
    live(async function load(run, page = 1) {
      const d = (await gql(`query($r:UserRole,$s:String,$q:String,$p:Int){ users(role:$r, status:$s, query:$q, page:$p, perPage:15){ items { id name email phone role isDisabled lastActiveAt createdAt } pageInfo { total page perPage lastPage } } }`,
        { r: role || null, s: status || null, q: query || null, p: page })).users;
      const reload = () => run(page);
      const search = h('input', { type: 'search', placeholder: 'Cari nama, email, HP, atau NIK…', value: query, onkeydown: (e) => { if (e.key === 'Enter') { query = e.target.value.trim(); run(1); } } });
      const st = h('select', { 'aria-label': 'Filter status akun', onchange: (e) => { status = e.target.value; run(1); } }, [['', 'Semua status'], ['active', 'Aktif'], ['disabled', 'Nonaktif']].map(([v, l]) => h('option', { value: v }, l)));
      st.value = status;
      return [h('div', { class: 'toolbar' }, h('div', { class: 'seg', role: 'group', 'aria-label': 'Filter peran' }, roleTabs.map(([v, l]) => h('button', { class: v === role ? 'on' : '', onclick: () => { role = v; run(1); } }, l))),
        h('div', { class: 'row', style: 'margin:0' }, search, st, h('button', { class: 'p', onclick: () => userCreateForm(reload) }, icon('plus', 16), 'Akun pegawai'))),
        h('div', { class: 'card tbl' }, table([
          { t: 'Pengguna', f: (r) => person(r.name, r.email || (r.phone ? '+62' + r.phone : '—')) },
          { t: 'Peran', f: (r) => roleBadge(r.role) },
          { t: 'Status', f: (r) => r.isDisabled ? badge('Nonaktif', 'bad') : badge('Aktif', 'ok') },
          { t: 'Terakhir aktif', f: (r) => h('span', { class: 'small muted', title: r.lastActiveAt ? fmt(r.lastActiveAt) : '' }, ago(r.lastActiveAt)) },
          { t: '', f: (r) => String(r.id) === String(ME.id) ? h('span', { class: 'small muted' }, 'Akun Anda') : h('div', { class: 'row', style: 'margin:0;gap:6px;flex-wrap:nowrap' },
            r.role !== 'RESIDENT' ? h('button', { class: 'sm', onclick: () => userEditForm(r, reload) }, 'Ubah') : null,
            r.role !== 'RESIDENT' ? h('button', { class: 'sm', onclick: () => userResetForm(r) }, 'Reset sandi') : null,
            h('button', { class: 'sm ' + (r.isDisabled ? '' : 'd'), onclick: async () => {
              if (!r.isDisabled && !confirm(`Nonaktifkan ${r.name}? Semua sesinya langsung dikeluarkan.`)) return;
              await act(() => gql('mutation($id:ID!,$x:Boolean!){ setUserDisabled(id:$id, disabled:$x){ id } }', { id: r.id, x: !r.isDisabled }), r.isDisabled ? 'Akun diaktifkan' : 'Akun dinonaktifkan'); reload();
            } }, r.isDisabled ? 'Aktifkan' : 'Nonaktifkan'),
            r.role !== 'RESIDENT' ? h('button', { class: 'sm d', onclick: async () => { if (!confirm(`Hapus akun ${r.name} secara permanen?`)) return;
              await act(() => gql('mutation($id:ID!){ deleteAdminUser(id:$id){ message } }', { id: r.id }), 'Akun dihapus'); reload(); } }, 'Hapus') : null) },
        ], d.items), pager(d.pageInfo, run)),
        h('section', { class: 'card sec' }, h('div', { class: 'ch' }, h('div', null, h('h2', null, 'Hak akses per peran'), h('p', { class: 'sub' }, 'Dijaga oleh server, bukan sekadar disembunyikan di menu. Akun warga hanya memakai aplikasi mobile.'))),
          h('div', { class: 'cb', style: 'padding:6px 6px 10px' }, h('table', null, h('thead', null, h('tr', null, h('th', null, 'Fitur'), ['Admin Konten', 'Admin', 'Super Admin'].map((c) => h('th', { style: 'text-align:center' }, c)))),
            h('tbody', null, PERM.map(([f, v]) => h('tr', null, h('td', null, f), v.map((x) => h('td', { style: 'text-align:center;color:' + (x ? 'var(--good-ink)' : 'var(--text-3)') }, x ? '✓' : '–'))))))))];
    })];
}

function pwGen() { const a = new Uint32Array(14); crypto.getRandomValues(a); const cs = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789'; return Array.from(a, (n) => cs[n % cs.length]).join(''); }

function userCreateForm(reload) {
  const f = { name: h('input'), email: h('input', { type: 'email' }), password: h('input', { type: 'text', autocomplete: 'off', value: pwGen() }), role: h('select', null, [['CONTENT_ADMIN', 'Admin Konten: kegiatan & berita'], ['ADMIN', 'Admin: layanan warga lengkap'], ['SUPER_ADMIN', 'Super Admin: semua + kelola pengguna']].map(([a, b]) => h('option', { value: a }, b))) };
  modal('Akun pegawai baru', h('div', null, field('Nama', f.name), field('Email', f.email), field('Peran', f.role),
    field('Kata sandi awal (min. 8 karakter)', h('div', { class: 'row', style: 'margin:0;flex-wrap:nowrap' }, f.password, h('button', { onclick: () => { f.password.value = pwGen(); } }, 'Acak'))),
    h('p', { class: 'small muted' }, 'Sampaikan kata sandi langsung kepada pemilik akun dan minta segera menggantinya. Sandi tidak ditampilkan lagi setelah ini.')), (close) => [
    h('button', { onclick: close }, 'Batal'),
    h('button', { class: 'p', onclick: async () => {
      await act(() => gql('mutation($i:AdminUserInput!){ createAdminUser(input:$i){ id } }', { i: { name: f.name.value, email: f.email.value, password: f.password.value, role: f.role.value } }), 'Akun dibuat');
      close(); reload();
    } }, 'Buat akun')]);
}

function userEditForm(u, reload) {
  const f = { name: h('input', { value: u.name }), email: h('input', { type: 'email', value: u.email || '' }), role: h('select', null, [['CONTENT_ADMIN', 'Admin Konten'], ['ADMIN', 'Admin'], ['SUPER_ADMIN', 'Super Admin']].map(([a, b]) => h('option', { value: a }, b))) };
  f.role.value = u.role;
  modal('Ubah ' + u.name, h('div', null, field('Nama', f.name), field('Email', f.email), field('Peran', f.role),
    h('p', { class: 'small muted' }, 'Mengubah peran langsung mengeluarkan semua sesi akun ini agar hak lama tidak terbawa.')), (close) => [
    h('button', { onclick: close }, 'Batal'),
    h('button', { class: 'p', onclick: async () => {
      await act(() => gql('mutation($id:ID!,$i:UserUpdateInput!){ updateUser(id:$id,input:$i){ id } }', { id: u.id, i: { name: f.name.value, email: f.email.value, role: f.role.value } }), 'Akun diperbarui');
      close(); reload();
    } }, 'Simpan')]);
}

function userResetForm(u) {
  const pw = h('input', { type: 'text', autocomplete: 'off', value: pwGen() });
  modal('Reset kata sandi: ' + u.name, h('div', null, field('Kata sandi baru', h('div', { class: 'row', style: 'margin:0;flex-wrap:nowrap' }, pw, h('button', { onclick: () => { pw.value = pwGen(); } }, 'Acak'))),
    h('div', { class: 'alert warnbox', style: 'margin-top:14px' }, icon('alert'), 'Semua sesi akun ini akan dikeluarkan. Sampaikan sandi baru langsung kepada pemiliknya.')), (close) => [
    h('button', { onclick: close }, 'Batal'),
    h('button', { class: 'p', onclick: async () => {
      await act(() => gql('mutation($id:ID!,$p:String!){ resetUserPassword(id:$id,password:$p){ message } }', { id: u.id, p: pw.value }), 'Kata sandi direset');
      close();
    } }, 'Reset sandi')]);
}

// ------------------------------------------------------------------ Kondisi sistem (Super Admin)
function pSystem() {
  return [pageHead('Kondisi Sistem', 'Ringkasan lingkungan, layanan pengiriman, dan data. Tidak menampilkan kunci, kata sandi, atau token.'),
    live(async function load() {
      const s = (await gql('{ systemInfo { appEnv goVersion dbDriver debug playground fcmEnabled whatsappEnabled emailEnabled uptimeSeconds startedAt counts { label value } deliveryStats { channel status count } } }')).systemInfo;
      const prod = s.appEnv === 'production';
      const out = [];
      if (prod && s.debug) out.push(h('div', { class: 'alert err' }, icon('alert'), 'APP_DEBUG menyala di production: kode OTP ikut dikirim di respons API. Matikan segera.'));
      if (prod && s.playground) out.push(h('div', { class: 'alert warnbox' }, icon('alert'), 'GraphQL Playground aktif di production. Sebaiknya dimatikan (GRAPHQL_PLAYGROUND=false).'));
      if (!s.emailEnabled && !s.whatsappEnabled) out.push(h('div', { class: 'alert warnbox' }, icon('alert'), 'Tidak ada saluran pengiriman aktif: kode OTP dan pemberitahuan tidak akan sampai ke warga. Atur SMTP atau gateway WhatsApp di .env.'));
      const svc = (ok, name, note) => h('div', { class: 'healthy', style: 'padding:9px 0;border-bottom:1px solid var(--line)' }, h('span', { class: 'dot ' + (ok ? 'on' : 'off') }), h('div', null, h('b', null, name), h('div', { class: 'small muted' }, note)), h('span', { style: 'margin-left:auto' }, badge(ok ? 'Aktif' : 'Nonaktif', ok ? 'ok' : '')));
      out.push(h('div', { class: 'grid g-kpi' }, kpiCard('server', 'Lingkungan', s.appEnv, prod ? 'Mode produksi' : 'Bukan produksi', { tone: prod ? '' : 'warn' }), kpiCard('server', 'Database', s.dbDriver.toUpperCase(), ''),
        kpiCard('clock', 'Berjalan sejak', dur(s.uptimeSeconds), fmt(s.startedAt), { tone: 'info' }), kpiCard('info', 'Versi runtime', s.goVersion, '')));
      out.push(h('div', { class: 'grid g-2' },
        h('section', { class: 'card sec' }, h('div', { class: 'ch' }, h('h2', null, 'Layanan & mode')), h('div', { class: 'cb', style: 'padding-top:8px' },
          svc(s.emailEnabled, 'Email (SMTP)', 'OTP, konfirmasi email, siaran kegiatan'), svc(s.whatsappEnabled, 'WhatsApp', 'OTP dan kabar penting (cadangan: email)'), svc(s.fcmEnabled, 'Push notification (FCM)', 'Notifikasi ke perangkat'),
          svc(!s.debug, 'Mode aman (debug mati)', s.debug ? 'Debug menyala: hanya untuk development' : 'Kode OTP tidak bocor di respons'), svc(!s.playground, 'GraphQL Playground nonaktif', s.playground ? 'Playground & introspeksi aktif' : 'Introspeksi dimatikan'))),
        (() => {
          const ch = ['email', 'whatsapp'], order = [['sent', 'Terkirim', 'var(--good)'], ['pending', 'Antre', 'var(--warning)'], ['failed', 'Gagal', 'var(--critical)'], ['skipped', 'Dilewati', 'var(--text-3)']];
          const rows = ch.map((c) => ({ label: c === 'email' ? 'Email' : 'WhatsApp', parts: order.map(([k, l, col]) => ({ label: l, color: col, value: (s.deliveryStats.find((x) => x.channel === c && x.status === k) || { count: 0 }).count })) }));
          return Charts.card('Pengiriman pesan', '30 hari terakhir, per saluran', Charts.stacked({ rows, legend: order.map(([, l, col]) => ({ label: l, color: col })) }),
            { cols: ['Saluran', ...order.map((o) => o[1])], rows: rows.map((r) => [r.label, ...r.parts.map((p) => p.value)]) });
        })()));
      out.push(h('section', { class: 'card sec' }, h('div', { class: 'ch' }, h('h2', null, 'Data sistem')), h('div', { class: 'cb' }, h('div', { class: 'grid g-kpi', style: 'margin:0;grid-template-columns:repeat(auto-fill,minmax(180px,1fr))' },
        s.counts.map((c) => h('div', null, h('div', { class: 'small muted' }, c.label), h('div', { style: 'font-size:24px;font-weight:700' }, Number(c.value).toLocaleString('id-ID'))))))));
      return out;
    })];
}

route();
