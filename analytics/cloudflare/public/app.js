const byId = id => document.getElementById(id);
const fmt = value => value === undefined || value === null || value === '' ? '—' : String(value);
let generation = 0;
let expires;
const labels = ['chainId','indexedHeight','safeHeight','finalizedHeight','indexedAt'];

function unavailable() {
  clearTimeout(expires);
  for (const id of labels) byId(id).textContent = '—';
  byId('readiness').textContent = 'projection unavailable';
  byId('readiness').className = 'warn';
  byId('backendNotice').hidden = false;
  byId('metricGrid').replaceChildren();
}

async function refresh() {
  const request = ++generation;
  const notice = byId('backendNotice');
  const readiness = byId('readiness');
  const grid = byId('metricGrid');
  try {
    const response = await fetch('/v1/overview', { headers: { accept:'application/json' }, cache:'no-store', signal:AbortSignal.timeout(7000) });
    const data = await response.json();
    if (request !== generation) return;
    if (!response.ok || data.ready !== true || data.status?.stale !== false) throw new Error('Projection unavailable');
    const status = data.status;
    const remaining = Date.parse(status.freshUntil) - Date.now();
    if (!Number.isFinite(remaining) || remaining <= 0) throw new Error('Projection expired');
    clearTimeout(expires);
    expires = setTimeout(unavailable, Math.min(remaining, 2147483647));
    for (const id of labels) byId(id).textContent = fmt(status[id]);
    readiness.textContent = `ready · ${status.finalityMode}`;
    readiness.className = 'good';
    notice.hidden = true;
    grid.replaceChildren(...data.metrics.map(metric => {
      const card = document.createElement('article');
      card.className = 'card';
      const name = document.createElement('span');
      name.textContent = metric.label;
      const value = document.createElement('strong');
      value.textContent = `${fmt(metric.value)} ${metric.unit}`;
      const provenance = document.createElement('span');
      provenance.textContent = `${metric.provenance.source} · ${metric.methodology.id} ${metric.methodology.version} · ${metric.window.kind} · ${metric.provenance.indexedHeadHash}`;
      card.append(name,value,provenance);
      return card;
    }));
  } catch {
    if (request !== generation) return;
    unavailable();
  }
}

byId('refresh').addEventListener('click',refresh);
refresh();
