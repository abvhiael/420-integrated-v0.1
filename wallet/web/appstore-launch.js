import { parseAppStoreLaunch, resolveAppStoreLaunch } from './core/appstore-launch.js';

const status = document.querySelector('#launch-status');
const button = document.querySelector('#launch-continue');
let generation = 0;

async function review() {
  const attempt = ++generation;
  const fragment = location.hash;
  button.disabled = true;
  button.hidden = true;
  button.onclick = null;
  status.textContent = 'Checking the Registry and Wallet release policy…';
  const fail = error => {
    if (attempt === generation) status.textContent = error.message || 'Wallet launch unavailable.';
  };
  try {
    const request = parseAppStoreLaunch(fragment);
    async function verify() {
      const response = await fetch('./runtime-config.json', { cache: 'no-store', redirect: 'error' });
      if (!response.ok) throw new Error('Wallet launch configuration is unavailable.');
      const config = await response.json();
      const endpoint = new URL(config.network.rpcUrl);
      if (endpoint.protocol !== 'https:' || endpoint.username || endpoint.password) throw new Error('Wallet read RPC is unavailable.');
      let nextID = 0;
      async function rpc(method, params) {
        const id = ++nextID;
        const response = await fetch(endpoint, {
          method: 'POST', credentials: 'omit', redirect: 'error', cache: 'no-store',
          headers: { 'Content-Type': 'application/json' }, signal: AbortSignal.timeout(5000),
          body: JSON.stringify({ jsonrpc: '2.0', id, method, params }),
        });
        if (!response.ok) throw new Error('Wallet read RPC is unavailable.');
        const result = await response.json();
        if (result.id !== id || result.jsonrpc !== '2.0' || result.error || !Object.hasOwn(result, 'result')) {
          throw new Error('Wallet could not verify the Registry response.');
        }
        return result.result;
      }
      return resolveAppStoreLaunch(request, config, rpc);
    }
    const approved = await verify();
    if (attempt !== generation) return;
    status.textContent = `Version ${approved.version} · ${approved.origin}`;
    button.hidden = false;
    button.disabled = false;
    button.onclick = async event => {
      if (!event.isTrusted) return;
      button.disabled = true;
      try {
        const fresh = await verify();
        if (attempt === generation && fragment === location.hash) location.assign(fresh.url);
      } catch (error) {
        fail(error);
      }
    };
  } catch (error) {
    fail(error);
  }
}

window.addEventListener('hashchange', review);
review();
