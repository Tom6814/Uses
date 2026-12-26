const $ = (selector, root = document) => root.querySelector(selector);
const $$ = (selector, root = document) => [...root.querySelectorAll(selector)];

const state = {
  data: null,
};

function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function setTheme(theme) {
  document.documentElement.dataset.theme = theme;
  try { localStorage.setItem('uses-theme', theme); } catch (_) {}
}

function initTheme() {
  let stored = null;
  try { stored = localStorage.getItem('uses-theme'); } catch (_) {}
  const preferred = matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
  setTheme(stored || preferred);
  $('[data-theme-toggle]')?.addEventListener('click', () => {
    setTheme(document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark');
  });
}

async function loadData() {
  const res = await fetch('/api/data', { headers: { accept: 'application/json' } });
  if (!res.ok) throw new Error(`API ${res.status}`);
  state.data = await res.json();
  renderProfile(state.data.profile, state.data.updatedAt);
  renderAll(state.data.items || []);
}

function renderProfile(profile, updatedAt) {
  if (!profile) return;
  const bio = $('[data-profile-bio]');
  const name = $('[data-profile-name]');
  const link = $('[data-profile-link]');
  if (bio && profile.bio) bio.textContent = profile.bio;
  if (name && profile.name) name.textContent = profile.name;
  if (link && profile.url) link.href = profile.url;
  const time = $('[data-updated]');
  if (time && updatedAt) {
    const date = new Date(updatedAt);
    time.textContent = Number.isNaN(date.getTime()) ? '已更新' : `更新于 ${new Intl.DateTimeFormat('zh-CN', { month: 'short', day: 'numeric' }).format(date)}`;
  }
}

function byKind(items, kind) {
  return items.filter((item) => item.kind === kind && !item.draft);
}

function renderAll(items) {
  renderStack(byKind(items, 'stack'));
  renderAI(byKind(items, 'ai'));
  renderSubscriptions(byKind(items, 'subscription'));
  renderHardware(byKind(items, 'hardware'));
  requestAnimationFrame(initReveal);
}

function emptyState(text = '这里还在整理。') {
  return el('div', 'empty', text);
}

function appendTags(parent, tags) {
  const wrap = el('div', 'tags');
  (tags || []).slice(0, 5).forEach((tag) => wrap.append(el('span', 'tag', tag)));
  parent.append(wrap);
}

function externalLink(item, label) {
  const a = el('a', 'item-link');
  a.href = item.url;
  a.target = '_blank';
  a.rel = 'noopener noreferrer';
  const span = el('span', '', label || `打开 ${item.name}`);
  a.append(span);
  return a;
}

function renderStack(items) {
  const root = $('[data-items="stack"]');
  if (!root) return;
  root.replaceChildren();
  if (!items.length) return root.append(emptyState());
  items.forEach((item) => {
    const article = el('article', `stack-item reveal${item.highlight ? ' highlight' : ''}`);
    const left = el('div');
    const title = el('h3', 'item-name', item.name);
    left.append(title);

    const main = el('div', 'item-main');
    if (item.tagline) main.append(el('strong', 'item-tagline', item.tagline));
    main.append(el('p', 'item-desc', item.description || item.tagline || ''));

    const meta = el('div', 'item-meta');
    if (item.status) meta.append(el('span', 'status', item.status));
    appendTags(meta, item.tags);

    article.append(left, main, meta);
    if (item.url) article.append(externalLink(item));
    root.append(article);
  });
}

function renderAI(items) {
  const root = $('[data-items="ai"]');
  if (!root) return;
  root.replaceChildren();
  if (!items.length) return root.append(emptyState());
  items.forEach((item, index) => {
    const article = el('article', `ai-card reveal${item.highlight ? ' highlight' : ''}`);
    article.dataset.index = String(index + 1).padStart(2, '0');
    const top = el('div');
    if (item.status) top.append(el('span', 'status', item.status));
    top.append(el('h3', 'item-name', item.name));
    if (item.tagline) top.append(el('strong', 'item-tagline', item.tagline));
    top.append(el('p', 'item-desc', item.description || ''));

    const bottom = el('div', 'ai-card-bottom');
    appendTags(bottom, item.tags);
    const arrow = el('span', 'ai-arrow', '↗');
    arrow.setAttribute('aria-hidden', 'true');
    bottom.append(arrow);

    article.append(top, bottom);
    if (item.url) article.append(externalLink(item));
    root.append(article);
  });
}

function renderSubscriptions(items) {
  const root = $('[data-items="subscription"]');
  if (!root) return;
  root.replaceChildren();
  if (!items.length) return root.append(emptyState());
  items.forEach((item) => {
    const row = el('article', 'ledger-row reveal');
    const name = el('div', 'ledger-name');
    name.append(el('strong', '', item.name));
    if (item.renewal || item.since) name.append(el('small', '', [item.renewal, item.since].filter(Boolean).join(' · ')));

    const desc = el('p', 'ledger-desc', item.description || item.tagline || '');

    const stateWrap = el('div', 'ledger-state');
    if (item.status) stateWrap.append(el('span', 'status', item.status));
    if (item.price) stateWrap.append(el('span', 'ledger-price', item.price));
    appendTags(stateWrap, item.tags);

    row.append(name, desc, stateWrap);
    if (item.url) row.append(externalLink(item));
    root.append(row);
  });
}

function renderHardware(items) {
  const root = $('[data-items="hardware"]');
  if (!root) return;
  root.replaceChildren();
  if (!items.length) return root.append(emptyState());
  items.forEach((item) => {
    const article = el('article', 'hardware-card reveal');
    article.append(el('h3', 'item-name', item.name));
    if (item.tagline) article.append(el('strong', 'item-tagline', item.tagline));
    article.append(el('p', 'item-desc', item.description || ''));
    appendTags(article, item.tags);
    if (item.url) article.append(externalLink(item));
    root.append(article);
  });
}

function initReveal() {
  const nodes = $$('.reveal');
  if (!('IntersectionObserver' in window)) {
    nodes.forEach((node) => node.classList.add('in-view'));
    return;
  }
  const io = new IntersectionObserver((entries) => {
    entries.forEach((entry) => {
      if (entry.isIntersecting) {
        entry.target.classList.add('in-view');
        io.unobserve(entry.target);
      }
    });
  }, { threshold: 0.08, rootMargin: '0px 0px -30px' });
  nodes.forEach((node) => io.observe(node));
}

function initCopy() {
  const button = $('[data-copy-mcp]');
  if (!button) return;
  button.addEventListener('click', async () => {
    const template = JSON.stringify({
      mcpServers: {
        'silver-uses': {
          url: `${location.origin}/mcp`,
          headers: { Authorization: 'Bearer <ADMIN_TOKEN>' },
        },
      },
    }, null, 2);
    try {
      await navigator.clipboard.writeText(template);
      button.textContent = '已复制';
    } catch (_) {
      button.textContent = template;
    }
    setTimeout(() => { button.textContent = '复制配置模板'; }, 1800);
  });
}

function renderLoading() {
  $$('[data-items]').forEach((root) => root.append(el('div', 'loading', '正在读取清单…')));
}

initTheme();
initCopy();
renderLoading();
loadData().catch((error) => {
  console.error(error);
  $$('[data-items]').forEach((root) => {
    root.replaceChildren(el('div', 'empty', '数据暂时没有加载成功。'));
  });
});
