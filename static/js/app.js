const byId = (id) => document.getElementById(id);
let links = {};

function utcDay(offset = 0) {
  return new Date(Date.now() + offset * 86400000).toISOString().slice(0, 10);
}

function showNotice(message, error = false) {
  const notice = byId('notice');
  notice.textContent = message;
  notice.className = error ? 'error' : '';
}

async function request(path, options) {
  const response = await fetch(path, { cache: 'no-store', ...options });
  if (!response.ok) {
    throw new Error((await response.text()).trim());
  }
  return response.status === 204 ? null : response.json();
}

function element(tag, text, className) {
  const node = document.createElement(tag);
  if (text !== undefined) node.textContent = text;
  if (className) node.className = className;
  return node;
}

function renderMetrics(entries) {
  byId('total').textContent = entries.length;
  byId('visits').textContent = entries.reduce((sum, [, link]) => sum + link.clicks, 0);
  const days = Array.from({ length: 7 }, (_, index) => utcDay(index - 6));
  const counts = days.map((date) => entries.reduce(
    (sum, [, link]) => sum + (link.daily?.[date] || 0), 0,
  ));
  byId('today').textContent = counts[6];
  const chart = byId('chart');
  chart.replaceChildren();
  const peak = Math.max(1, ...counts);
  days.forEach((date, index) => {
    const item = element('div', undefined, 'day');
    const bar = element('div', undefined, 'bar');
    bar.style.height = `${counts[index] / peak * 125}px`;
    item.append(element('small', counts[index]), bar, element('small', date.slice(5)));
    chart.append(item);
  });
}

async function copyLink(url) {
  try {
    await navigator.clipboard.writeText(url);
    showNotice('Link copied');
  } catch {
    showNotice(`Copy unavailable: ${url}`, true);
  }
}

async function deleteLink(id) {
  if (!confirm('Delete this link?')) return;
  try {
    await request(`/api/links/${encodeURIComponent(id)}`, { method: 'DELETE' });
    await loadLinks();
    showNotice('Link deleted');
  } catch (error) {
    showNotice(error.message, true);
  }
}

function createLinkRow(id, link) {
  const row = element('tr');
  const anchor = element('a', `/r/${id}`);
  anchor.href = `/r/${encodeURIComponent(id)}`;
  anchor.target = '_blank';
  anchor.rel = 'noopener';
  const shortLink = element('td');
  shortLink.append(anchor);
  const destination = element('td', link.url, 'dest');
  destination.title = link.url;
  const actions = element('td', undefined, 'actions');
  const copy = element('button', 'Copy');
  copy.addEventListener('click', () => copyLink(anchor.href));
  const remove = element('button', 'Delete');
  remove.addEventListener('click', () => deleteLink(id));
  actions.append(copy, remove);
  row.append(shortLink, destination, element('td', link.clicks),
    element('td', link.created?.slice(0, 10) || '—'), actions);
  return row;
}

function renderLinks(entries) {
  const rows = byId('rows');
  const filter = byId('search').value.toLowerCase();
  rows.replaceChildren();
  entries.sort((a, b) => (b[1].created || '').localeCompare(a[1].created || ''));
  for (const [id, link] of entries) {
    if (`${id} ${link.url}`.toLowerCase().includes(filter)) {
      rows.append(createLinkRow(id, link));
    }
  }
  if (!rows.children.length) {
    const row = element('tr');
    const cell = element('td', 'No matching links. Create a link to get started.');
    cell.colSpan = 5;
    row.append(cell);
    rows.append(row);
  }
}

function render() {
  const entries = Object.entries(links);
  renderMetrics(entries);
  renderLinks(entries);
}

async function loadLinks() {
  links = await request('/api/links');
  render();
}

async function createLink(event) {
  event.preventDefault();
  try {
    const result = await request('/api/links', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url: byId('url').value, alias: byId('alias').value }),
    });
    byId('form').reset();
    await loadLinks();
    showNotice(`Created: ${location.origin}${result.path}`);
  } catch (error) {
    showNotice(error.message, true);
  }
}

function toggleTheme() {
  const dark = document.body.classList.toggle('dark');
  localStorage.setItem('theme', dark ? 'dark' : 'light');
}

byId('form').addEventListener('submit', createLink);
byId('search').addEventListener('input', render);
byId('refresh').addEventListener('click', () => loadLinks().catch((error) => showNotice(error.message, true)));
byId('theme').addEventListener('click', toggleTheme);
if (localStorage.getItem('theme') === 'dark') document.body.classList.add('dark');
loadLinks().catch((error) => showNotice(error.message, true));
