const byId = id => document.getElementById(id);
const fmt = value => value === undefined || value === null || value === '' ? '—' : String(value);
let generation = 0;

async function refresh() {
  const request = ++generation;
  const notice = byId('backendNotice');
  const readiness = byId('readiness');
  const grid = byId('metricGrid');
  const labels = ['chainId','indexedHeight','safeHeight','finalizedHeight','indexedAt'];
  try {
    const response = await fetch('/v1/overview', { headers: { accept:'application/json' }, cache:'no-store' });
    const data = await response.json();
    if (request !== generation) return;
    if (!response.ok || data.ready !== true || data.status?.stale !== false) throw new Error('Projection unavailable');
    const status = data.status;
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
    for (const id of labels) byId(id).textContent = '—';
    readiness.textContent = 'projection unavailable';
    readiness.className = 'warn';
    notice.hidden = false;
    grid.replaceChildren();
  }
}

byId('refresh').addEventListener('click',refresh);
refresh();
