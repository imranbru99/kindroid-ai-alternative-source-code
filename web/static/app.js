(() => {
  const $ = (s, r = document) => r.querySelector(s), $$ = (s, r = document) => [...r.querySelectorAll(s)];
  $$('[data-toggle]').forEach(b => b.onclick = () => document.getElementById(b.dataset.toggle).classList.toggle('open'));
  $$('[data-submit]').forEach(s => s.onchange = () => s.form.submit());
  $$('[data-print]').forEach(b => b.onclick = () => print());
  const sent = new WeakMap();
  document.addEventListener('submit', e => {
    const b = e.submitter, f = e.target; if (b && b.dataset.confirm && !confirm(b.dataset.confirm)) return e.preventDefault();
    if (e.defaultPrevented || f.getAttribute('method') !== 'post') return;
    const what = [b?.getAttribute('formaction') || f.getAttribute('action'), ...[...new FormData(f)].map(([k, v]) => k + '=' + (v.name ?? v)), b?.name, b?.value].join('\n');
    if (sent.get(f) === what) return e.preventDefault(); // a double click sends the same form only once
    setTimeout(() => { if (!e.defaultPrevented) { sent.set(f, what); setTimeout(() => sent.delete(f), 10000); } });
  });
  const links = $$('aside nav a').filter(a => location.pathname === a.pathname || (!['/app', '/admin'].includes(a.pathname) && location.pathname.startsWith(a.pathname + '/')));
  if (links.length) links.at(-1).classList.add('on');
  if (document.body.classList.contains('app')) {
    const es = new EventSource('/app/live'); window.live = es;
    addEventListener('pagehide', () => es.close()); addEventListener('pageshow', e => { if (e.persisted) location.reload(); });
    es.addEventListener('notification', e => {
      const d = JSON.parse(e.data), u = $('#unread'); u.hidden = false; u.textContent = +(u.textContent || 0) + 1;
      const t = document.createElement('a'); t.className = 'toast'; t.textContent = d.title; t.href = d.href || '/app/notifications'; document.body.append(t); setTimeout(() => t.remove(), 6000);
    });
  }
})();
(() => {
  const $ = (s, r = document) => r.querySelector(s), live = $('#live'), form = $('#compose');
  if (form) {
    const kind = form.kind, text = form.text, fit = () => {
      const k = kind.value, none = k === 'tell' || k === 'note';
      $('.whos', form).hidden = none; $('.aside', form).hidden = !(k === 'say' || k === 'act');
      text.placeholder = { say: 'Write the line', act: 'What does the character do?', tell: 'What happens?', enter: 'How does it look? You can leave this empty.', leave: 'How does it look? You can leave this empty.', note: 'Only the team sees this' }[k];
    };
    kind.onchange = fit; fit();
    text.addEventListener('keydown', e => { if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) { e.preventDefault(); form.requestSubmit(); } });
    if (location.hash === '#end') text.focus({ preventScroll: true });
  }
  if (live) {
    // take in what others write without touching a line that is being typed
    let busy = false, more = false;
    const pull = async () => {
      if (busy) { more = true; return; } busy = true;
      try {
        const r = await fetch(location.pathname + location.search); if (!r.ok) return;
        const d = new DOMParser().parseFromString(await r.text(), 'text/html');
        for (const id of ['script', 'turn']) { const a = $('#' + id), b = $('#' + id, d); if (a && b && a.innerHTML !== b.innerHTML && !a.contains(document.activeElement)) a.replaceChildren(...b.childNodes); }
        const f = $('#compose', d); if (form && f) { form.seen.value = f.seen.value; if (!form.text.value) { const on = f.querySelector('[name=character]:checked'); const me = on && form.querySelector(`[name=character][value="${on.value}"]`); if (me) me.checked = true; } }
      } finally { busy = false; if (more) { more = false; pull(); } }
    };
    if (window.live) window.live.addEventListener('scene', e => { if (JSON.parse(e.data).id === +live.dataset.scene) pull(); });
    setInterval(() => { if ($('.ask form[action$="/stop"]')) pull(); }, 5000);
  }
  if ($('#busy')) setTimeout(() => location.reload(), 3500);
})();
