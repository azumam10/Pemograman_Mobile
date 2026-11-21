/* DesaKu Admin: menu samping (mobile) dan lapisan interaksi grafik (tooltip, crosshair, keyboard). */
(() => {
  const body = document.body;

  // ---- menu samping pada layar kecil
  document.addEventListener('click', (e) => {
    if (e.target.closest('[data-nav-toggle]')) body.classList.toggle('nav-open');
  });
  document.addEventListener('keydown', (e) => { if (e.key === 'Escape') body.classList.remove('nav-open'); });

  // ---- tooltip tunggal untuk semua grafik
  const tip = document.createElement('div');
  tip.className = 'tip';
  tip.setAttribute('role', 'tooltip');
  document.body.appendChild(tip);

  // Teks berasal dari data (nama program, dst.): selalu lewat textContent, tidak pernah innerHTML.
  function fill(data) {
    tip.replaceChildren();
    if (data.title) {
      const t = document.createElement('div'); t.className = 'tip-title'; t.textContent = data.title; tip.appendChild(t);
    }
    (data.rows || []).forEach((r) => {
      const row = document.createElement('div'); row.className = 'tip-row';
      const key = document.createElement('span'); key.className = 'tip-key'; key.style.background = r.color || '#4A1D6B';
      const val = document.createElement('span'); val.className = 'tip-val'; val.textContent = r.value;
      const name = document.createElement('span'); name.className = 'tip-name'; name.textContent = r.name || '';
      row.append(key, val, name); tip.appendChild(row);
    });
  }

  function place(x, y) {
    const pad = 14, r = tip.getBoundingClientRect();
    let left = x + pad, top = y + pad;
    if (left + r.width > innerWidth - 8) left = x - r.width - pad;
    if (top + r.height > innerHeight - 8) top = y - r.height - pad;
    tip.style.left = Math.max(8, left) + 'px';
    tip.style.top = Math.max(8, top) + 'px';
  }

  function hide() {
    tip.classList.remove('on');
    document.querySelectorAll('.chart .crosshair, .chart .hover-dot').forEach((n) => (n.style.opacity = 0));
  }

  function highlight(el) { // crosshair + titik pada grafik garis
    const svg = el.closest('svg.chart');
    if (!svg || el.dataset.x === undefined) return;
    const ch = svg.querySelector('.crosshair'), dot = svg.querySelector('.hover-dot');
    if (ch) { ch.setAttribute('x1', el.dataset.x); ch.setAttribute('x2', el.dataset.x); ch.style.opacity = 1; }
    if (dot) { dot.setAttribute('cx', el.dataset.x); dot.setAttribute('cy', el.dataset.y); dot.style.opacity = 1; }
  }

  function show(el, x, y) {
    let data; try { data = JSON.parse(el.dataset.tip); } catch { return; }
    fill(data); tip.classList.add('on'); place(x, y); highlight(el);
  }

  document.addEventListener('pointerover', (e) => {
    const el = e.target.closest('[data-tip]');
    if (el && e.pointerType !== 'touch') show(el, e.clientX, e.clientY);
  });
  document.addEventListener('pointermove', (e) => {
    if (tip.classList.contains('on')) {
      const el = e.target.closest('[data-tip]');
      if (el) { show(el, e.clientX, e.clientY); } else { hide(); }
    }
  });
  document.addEventListener('pointerout', (e) => {
    const el = e.target.closest('[data-tip]');
    if (el && !el.contains(e.relatedTarget)) hide();
  });

  // ---- keyboard: elemen berfokus menampilkan isi yang sama dengan hover
  document.addEventListener('focusin', (e) => {
    const el = e.target;
    if (el.matches('svg.chart[data-chart]')) { // grafik garis: panah kiri/kanan menggeser titik
      const hits = el.querySelectorAll('.hit');
      el._i = hits.length - 1; focusHit(el);
    } else if (el.matches('[data-tip]')) {
      const r = el.getBoundingClientRect(); show(el, r.left + 24, r.bottom - 6);
    }
  });
  document.addEventListener('focusout', (e) => { if (e.target.matches('[data-tip], svg.chart[data-chart]')) hide(); });
  document.addEventListener('keydown', (e) => {
    const svg = e.target.closest && e.target.closest('svg.chart[data-chart]');
    if (!svg) return;
    const n = svg.querySelectorAll('.hit').length;
    if (e.key === 'ArrowRight') svg._i = Math.min(n - 1, (svg._i ?? n - 1) + 1);
    else if (e.key === 'ArrowLeft') svg._i = Math.max(0, (svg._i ?? n - 1) - 1);
    else if (e.key === 'Home') svg._i = 0;
    else if (e.key === 'End') svg._i = n - 1;
    else return;
    e.preventDefault(); focusHit(svg);
  });
  function focusHit(svg) {
    const hit = svg.querySelectorAll('.hit')[svg._i]; if (!hit) return;
    const r = hit.getBoundingClientRect(); show(hit, r.left + r.width / 2, r.top + 12);
  }
})();
