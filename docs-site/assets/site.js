(() => {
  const data = JSON.parse(document.getElementById('docs-data').textContent);
  const component = document.body.dataset.component;
  const atComponent = location.pathname.includes('/components/');
  const base = atComponent ? '../' : '';
  const params = new URLSearchParams(location.search);
  let style = params.get('style') || 'soft';
  let theme = params.get('theme') || 'light';

  // Search: client-side, driven by the generated manifest index.
  const input = document.getElementById('search');
  const results = document.getElementById('search-results');
  if (input && results) {
    const render = () => {
      const q = input.value.trim().toLowerCase();
      const hits = q
        ? data.filter(e => (e.name + ' ' + e.group + ' ' + e.summary).toLowerCase().includes(q))
        : data;
      results.replaceChildren();
      if (!hits.length) {
        const li = document.createElement('li');
        li.className = 'empty';
        li.textContent = 'No components found';
        results.append(li);
      }
      for (const hit of hits) {
        const li = document.createElement('li');
        const a = document.createElement('a');
        a.href = base + hit.url + '?style=' + style + '&theme=' + theme;
        const name = document.createElement('span');
        name.textContent = hit.name;
        const group = document.createElement('span');
        group.className = 'r-group';
        group.textContent = hit.group;
        a.append(name, group);
        li.append(a);
        results.append(li);
      }
      results.hidden = false;
    };
    input.addEventListener('input', render);
    input.addEventListener('focus', render);
    input.addEventListener('keydown', e => {
      if (e.key === 'Escape') { results.hidden = true; input.blur(); }
      if (e.key === 'Enter') {
        const first = results.querySelector('a');
        if (first) { location.href = first.href; }
      }
    });
    document.addEventListener('click', e => {
      if (!e.target.closest('.topbar .search-wrap')) results.hidden = true;
    });
  }

  if (!component) return;

  // Preview: the iframe loads the WASM gallery with the same component code
  // as the native gallery. Changing style/theme is a deep-linkable URL state.
  const frame = document.getElementById('preview');
  const status = document.getElementById('preview-status');
  const buttons = [...document.querySelectorAll('.seg[data-style], .seg[data-theme]')];

  const syncButtons = () => {
    for (const b of buttons) {
      const key = b.dataset.style ? 'style' : 'theme';
      const value = key === 'style' ? style : theme;
      b.setAttribute('aria-pressed', String(b.dataset[key] === value));
    }
  };
  const load = () => {
    syncButtons();
    const q = new URLSearchParams({ component, style, theme });
    frame.classList.add('swapping');
    if (status) status.textContent = 'Loading WASM…';
    frame.src = base + 'wasm/index.html?' + q.toString();
  };
  frame.addEventListener('load', () => {
    frame.classList.remove('swapping');
    if (status) status.textContent = 'Rendered · WebGL2 canvas';
  });
  for (const b of buttons) {
    b.addEventListener('click', () => {
      const key = b.dataset.style ? 'style' : 'theme';
      const value = b.dataset[key];
      if (key === 'style' && value !== style) {
        params.set('style', value);
        style = value;
      } else if (key === 'theme' && value !== theme) {
        params.set('theme', value);
        theme = value;
      } else {
        return;
      }
      history.replaceState(null, '', location.pathname + '?' + params.toString());
      load();
    });
  }
  load();

  // Copy buttons. Clipboard API on localhost; textarea fallback elsewhere.
  const write = async text => {
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      const ta = document.createElement('textarea');
      ta.value = text;
      ta.style.position = 'fixed';
      ta.style.opacity = '0';
      document.body.append(ta);
      ta.select();
      document.execCommand('copy');
      ta.remove();
    }
  };
  for (const button of document.querySelectorAll('[data-copy]')) {
    button.addEventListener('click', async () => {
      const text = button.dataset.copy === 'code'
        ? document.getElementById('code').textContent
        : location.href;
      await write(text);
      const old = button.textContent;
      button.textContent = 'Copied';
      button.classList.add('done');
      setTimeout(() => { button.textContent = old; button.classList.remove('done'); }, 1500);
    });
  }
})();
