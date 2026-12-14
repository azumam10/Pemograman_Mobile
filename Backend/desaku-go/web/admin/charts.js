// Grafik SVG/HTML tanpa dependensi untuk panel DesaKu.
// Aturan: garis 2px, ujung batang membulat 4px, jarak 2px antar-segmen, grid tipis, legenda bila >= 2 seri,
// tooltip saat hover & fokus, semua teks lewat textContent (data tidak dipercaya), dan tampilan tabel.
'use strict';
const Charts = (() => {
  const NS = 'http://www.w3.org/2000/svg';
  const S = (tag, attrs, ...kids) => {
    const el = document.createElementNS(NS, tag);
    for (const [k, v] of Object.entries(attrs || {})) if (v != null) el.setAttribute(k, v);
    for (const kid of kids.flat()) if (kid != null) el.append(kid.nodeType ? kid : document.createTextNode(String(kid)));
    return el;
  };
  const H = (tag, attrs, ...kids) => {
    const el = document.createElement(tag);
    for (const [k, v] of Object.entries(attrs || {})) {
      if (v == null || v === false) continue;
      if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
      else if (k === 'class') el.className = v;
      else if (k === 'style') el.setAttribute('style', v);
      else el.setAttribute(k, v);
    }
    for (const kid of kids.flat(Infinity)) if (kid != null && kid !== false) el.append(kid.nodeType ? kid : document.createTextNode(String(kid)));
    return el;
  };
  const num = (n) => Number(n).toLocaleString('id-ID');

  // ---------------------------------------------------------------- tooltip tunggal
  let tip;
  function showTip(x, y, title, rows) {
    if (!tip) { tip = H('div', { class: 'viz-tip', role: 'status' }); document.body.append(tip); }
    tip.replaceChildren(
      title ? H('div', { class: 'tt' }, title) : null,
      ...rows.map((r) => H('div', { class: 'tr' }, r.color ? H('i', { style: 'background:' + r.color }) : null, H('b', null, r.value), r.label ? H('span', null, r.label) : null)));
    tip.style.display = 'block';
    const w = tip.offsetWidth, h = tip.offsetHeight;
    let left = x + 14, top = y - h - 12;
    if (left + w > innerWidth - 8) left = x - w - 14;
    if (top < 8) top = y + 16;
    tip.style.left = Math.max(8, left) + 'px'; tip.style.top = top + 'px';
  }
  function hideTip() { if (tip) tip.style.display = 'none'; }

  // render ulang saat lebar kontainer berubah
  function responsive(box, draw) {
    let last = 0, raf;
    const go = () => { const w = Math.floor(box.clientWidth); if (w > 0 && w !== last) { last = w; draw(w); } };
    new ResizeObserver(() => { cancelAnimationFrame(raf); raf = requestAnimationFrame(go); }).observe(box);
    requestAnimationFrame(go);
  }

  function niceStep(raw) {
    const p = Math.pow(10, Math.floor(Math.log10(raw || 1))); const f = raw / p;
    return (f <= 1 ? 1 : f <= 2 ? 2 : f <= 5 ? 5 : 10) * p;
  }

  // ---------------------------------------------------------------- garis / area (satu seri; seri lain = grafik lain)
  // opts: {points:[{label,title,value}], color:'var(--c1)', unit:'warga', height}
  function line(opts) {
    const box = H('div', { class: 'viz' });
    const pts = opts.points || [];
    const color = opts.color || 'var(--c1)';
    const hgt = opts.height || 220;
    responsive(box, (W) => {
      const m = { l: 34, r: 16, t: 14, b: 26 }, iw = W - m.l - m.r, ih = hgt - m.t - m.b;
      const max = Math.max(...pts.map((p) => p.value), 1);
      const step = Math.max(1, niceStep(max / 4)); const top = Math.ceil(max / step) * step;
      const x = (i) => m.l + (pts.length < 2 ? iw / 2 : (i * iw) / (pts.length - 1));
      const y = (v) => m.t + ih - (v / top) * ih;
      const svg = S('svg', { width: W, height: hgt, viewBox: `0 0 ${W} ${hgt}`, role: 'img', tabindex: 0,
        'aria-label': `${opts.label || 'Grafik'}: ${pts.length} titik, tertinggi ${num(max)}. Lihat tampilan tabel untuk rincian.` });
      for (let v = 0; v <= top; v += step) {
        svg.append(S('line', { class: 'gl', x1: m.l, x2: W - m.r, y1: y(v), y2: y(v) }), S('text', { class: 'ax', x: m.l - 8, y: y(v) + 4, 'text-anchor': 'end' }, num(v)));
      }
      const every = Math.max(1, Math.ceil(pts.length / Math.max(2, Math.floor(iw / 78))));
      pts.forEach((p, i) => { if (i % every === 0 || i === pts.length - 1 && (pts.length - 1) % every > every / 2) svg.append(S('text', { class: 'ax', x: x(i), y: hgt - 6, 'text-anchor': i === 0 ? 'start' : i === pts.length - 1 ? 'end' : 'middle' }, p.label)); });
      if (pts.length) {
        const d = pts.map((p, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)},${y(p.value).toFixed(1)}`).join('');
        svg.append(S('path', { d: `${d}L${x(pts.length - 1)},${y(0)}L${x(0)},${y(0)}Z`, fill: color, opacity: .1 }),
          S('path', { d, fill: 'none', stroke: color, 'stroke-width': 2, 'stroke-linejoin': 'round', 'stroke-linecap': 'round' }));
        const lastP = pts[pts.length - 1], lx = x(pts.length - 1), ly = y(lastP.value);
        svg.append(S('circle', { cx: lx, cy: ly, r: 5, fill: color, stroke: 'var(--surface)', 'stroke-width': 2 }),
          S('text', { class: 'lbl', x: lx - 10, y: ly - 11, 'text-anchor': 'end' }, num(lastP.value)));
      }
      const guide = S('line', { x1: 0, x2: 0, y1: m.t, y2: m.t + ih, stroke: 'var(--text-3)', 'stroke-width': 1, opacity: 0 });
      const dot = S('circle', { r: 5, fill: color, stroke: 'var(--surface)', 'stroke-width': 2, opacity: 0 });
      const hit = S('rect', { x: m.l, y: m.t, width: iw, height: ih, fill: 'transparent' });
      svg.append(guide, dot, hit);
      const at = (i, clientX, clientY) => {
        const p = pts[i]; if (!p) return;
        guide.setAttribute('x1', x(i)); guide.setAttribute('x2', x(i)); guide.setAttribute('opacity', .5);
        dot.setAttribute('cx', x(i)); dot.setAttribute('cy', y(p.value)); dot.setAttribute('opacity', 1);
        const r = svg.getBoundingClientRect();
        showTip(clientX ?? r.left + x(i), clientY ?? r.top + y(p.value), p.title || p.label, [{ color, value: num(p.value), label: opts.unit || '' }]);
      };
      const clear = () => { guide.setAttribute('opacity', 0); dot.setAttribute('opacity', 0); hideTip(); };
      hit.addEventListener('pointermove', (e) => {
        const r = svg.getBoundingClientRect();
        const i = pts.length < 2 ? 0 : Math.round(((e.clientX - r.left - m.l) / iw) * (pts.length - 1));
        at(Math.min(pts.length - 1, Math.max(0, i)), e.clientX, e.clientY);
      });
      hit.addEventListener('pointerleave', clear);
      let ki = pts.length - 1;
      svg.addEventListener('keydown', (e) => {
        if (e.key === 'ArrowLeft') ki = Math.max(0, ki - 1); else if (e.key === 'ArrowRight') ki = Math.min(pts.length - 1, ki + 1); else if (e.key === 'Escape') return clear(); else return;
        e.preventDefault(); at(ki);
      });
      svg.addEventListener('blur', clear);
      box.replaceChildren(svg);
    });
    return box;
  }

  // ---------------------------------------------------------------- donat
  // opts: {parts:[{label,value,color}], center:'72', centerLabel:'warga'}
  function donut(opts) {
    const parts = (opts.parts || []).filter((p) => p.value > 0);
    const all = opts.parts || [];
    const total = all.reduce((a, p) => a + p.value, 0);
    const size = 164, th = 22, r = (size - th) / 2, C = 2 * Math.PI * r, gap = parts.length > 1 ? 2.5 : 0;
    const svg = S('svg', { width: size, height: size, viewBox: `0 0 ${size} ${size}`, role: 'img', 'aria-label': `${opts.label || 'Grafik donat'}: total ${num(total)}` });
    svg.append(S('circle', { cx: size / 2, cy: size / 2, r, fill: 'none', stroke: 'var(--grid)', 'stroke-width': th }));
    let acc = 0;
    const segs = parts.map((p) => {
      const len = (p.value / total) * C;
      const c = S('circle', { cx: size / 2, cy: size / 2, r, fill: 'none', stroke: p.color, 'stroke-width': th, 'stroke-dasharray': `${Math.max(len - gap, 0.5)} ${C}`,
        'stroke-dashoffset': -acc, transform: `rotate(-90 ${size / 2} ${size / 2})`, tabindex: 0, style: 'transition:stroke-width .12s;outline:none' });
      acc += len;
      const on = (e) => { c.setAttribute('stroke-width', th + 4); const b = c.getBoundingClientRect(); showTip(e.clientX ?? b.left + b.width / 2, e.clientY ?? b.top, p.label, [{ color: p.color, value: num(p.value), label: `${Math.round((p.value / total) * 100)}%` }]); };
      const off = () => { c.setAttribute('stroke-width', th); hideTip(); };
      c.addEventListener('pointermove', on); c.addEventListener('pointerleave', off); c.addEventListener('focus', on); c.addEventListener('blur', off);
      svg.append(c); return c;
    });
    svg.append(S('text', { x: size / 2, y: size / 2 + 4, 'text-anchor': 'middle', style: 'font-size:26px;font-weight:700;fill:var(--text)' }, opts.center ?? num(total)),
      S('text', { x: size / 2, y: size / 2 + 22, 'text-anchor': 'middle', class: 'ax' }, total ? (opts.centerLabel || '') : 'Belum ada data'));
    const legend = H('div', { class: 'donut-leg' }, all.map((p) => H('div', null, H('i', { style: 'background:' + p.color }), H('span', null, p.label), H('b', null, num(p.value)),
      H('em', null, total ? Math.round((p.value / total) * 100) + '%' : '–'))));
    void segs;
    return H('div', { class: 'viz donut-wrap' }, svg, legend);
  }

  // ---------------------------------------------------------------- batang bertumpuk horizontal
  // opts: {rows:[{label, parts:[{label,value,color}]}], legend:[{label,color}]}
  function stacked(opts) {
    const rows = opts.rows || [];
    const max = Math.max(...rows.map((r) => r.parts.reduce((a, p) => a + p.value, 0)), 1);
    const body = H('div', { class: 'hb' }, rows.map((r) => {
      const tot = r.parts.reduce((a, p) => a + p.value, 0);
      const bar = H('div', { class: 'hb-bar', style: `width:${(tot / max) * 100}%` }, r.parts.filter((p) => p.value > 0).map((p) => {
        const seg = H('i', { style: `flex:${p.value} 0 0;background:${p.color}`, tabindex: 0, 'aria-label': `${r.label}, ${p.label}: ${p.value}` });
        const on = (e) => { const b = seg.getBoundingClientRect(); showTip(e.clientX ?? b.left + b.width / 2, e.clientY ?? b.top, r.label, [{ color: p.color, value: num(p.value), label: p.label }]); };
        seg.addEventListener('pointermove', on); seg.addEventListener('pointerleave', hideTip); seg.addEventListener('focus', on); seg.addEventListener('blur', hideTip);
        return seg;
      }));
      return H('div', { class: 'hb-row' }, H('span', { class: 'lab', title: r.label }, r.label), H('div', { class: 'hb-track' }, bar), H('span', { class: 'val' }, num(tot)));
    }));
    const legend = H('div', { class: 'legend', style: 'margin-bottom:14px' }, (opts.legend || []).map((l) => H('span', null, H('i', { style: 'background:' + l.color }), l.label)));
    return H('div', { class: 'viz' }, legend, rows.length ? body : H('p', { class: 'muted' }, 'Belum ada data.'));
  }

  // ---------------------------------------------------------------- meter (isi vs kapasitas)
  function meters(items) {
    return H('div', { class: 'viz' }, items.map((m) => H('div', { class: 'meter' + (m.tone === 'warn' ? ' warn' : ''), role: 'meter', 'aria-valuenow': m.value, 'aria-valuemin': 0, 'aria-valuemax': m.max, 'aria-label': m.name },
      H('div', { class: 'mh' }, H('span', null, m.name), H('span', null, `${num(m.value)} / ${num(m.max)}`)),
      H('div', { class: 'tr' }, H('i', { style: `width:${Math.min(100, m.percent)}%` })),
      m.sub ? H('div', { class: 'ms' }, m.sub + (m.state ? ' · ' + m.state : '')) : null)));
  }

  // ---------------------------------------------------------------- sparkline
  function spark(values, color) {
    const w = 84, h = 28, p = 3;
    const max = Math.max(...values, 1), min = Math.min(...values, 0);
    const x = (i) => p + (values.length < 2 ? (w - 2 * p) / 2 : (i * (w - 2 * p)) / (values.length - 1));
    const y = (v) => h - p - ((v - min) / (max - min || 1)) * (h - 2 * p);
    const d = values.map((v, i) => `${i ? 'L' : 'M'}${x(i).toFixed(1)},${y(v).toFixed(1)}`).join('');
    return S('svg', { class: 'spark', width: w, height: h, viewBox: `0 0 ${w} ${h}`, 'aria-hidden': 'true' },
      S('path', { d, fill: 'none', stroke: color, 'stroke-width': 2, 'stroke-linejoin': 'round', 'stroke-linecap': 'round' }),
      S('circle', { cx: x(values.length - 1), cy: y(values[values.length - 1] || 0), r: 3.5, fill: color, stroke: 'var(--surface)', 'stroke-width': 2 }));
  }

  // ---------------------------------------------------------------- kartu grafik + tampilan tabel
  // table: {cols:['Tanggal','Warga baru'], rows:[[...]]}
  function card(title, sub, chart, table, extra) {
    let asTable = false;
    const body = H('div', { class: 'cb' }, chart);
    const btn = H('button', { class: 'toggle ghost', 'aria-pressed': 'false', onclick: () => {
      asTable = !asTable; btn.setAttribute('aria-pressed', String(asTable)); btn.textContent = asTable ? 'Grafik' : 'Tabel';
      body.replaceChildren(asTable ? H('div', { style: 'max-height:300px;overflow:auto' }, H('table', { class: 'vt' },
        H('thead', null, H('tr', null, table.cols.map((c) => H('th', null, c)))),
        H('tbody', null, table.rows.map((r) => H('tr', null, r.map((c) => H('td', null, String(c)))))))) : chart);
      hideTip();
    } }, 'Tabel');
    return H('section', { class: 'card sec' }, H('div', { class: 'ch' }, H('div', null, H('h2', null, title), sub ? H('p', { class: 'sub' }, sub) : null), table ? btn : null), body, extra || null);
  }

  return { line, donut, stacked, meters, spark, card, hideTip, H };
})();
