import { APP_CATEGORIES, APP_SERVICES, buildAppCatalog, filterAppCatalog } from './core/apps.js';
import { APP_RELEASE_STAGE_LABELS } from './core/genesis-app-catalog.js';
import { walletTokenDiscovery420 } from './core/token-discovery.js';
import { mountTokenCatalogue420 } from './token-catalogue-ui.js';
import { loadWalletHelpBundle, resolveWalletHelp } from './core/docs-help.js';
import { creativeRelease } from './core/cannaseur-creative.js';
import { resolveServices } from './core/services.js';
import { filterEcosystemWebsites, isApprovedEcosystemWebsite } from './core/ecosystem-websites.js';

function installAppsStylesheet() {
  if (document.querySelector('link[data-wallet-apps-styles]')) return;
  const link = document.createElement('link');
  link.rel = 'stylesheet';
  link.href = './apps.css';
  link.dataset.walletAppsStyles = 'true';
  document.head.append(link);
}

function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text != null) node.textContent = text;
  return node;
}

function makeAppCard(app, helpBundle, tokenDiscovery) {
  const internalToken = app.walletIntegrated === true && app.serviceId === '420/service/token/v1';
  const available = app.available && !internalToken;
  const card = el(available ? 'a' : 'article', `app-card${available ? '' : ' unavailable'}${internalToken ? ' token-integrated' : ''}`);
  if (available) {
    card.href = app.url;
    card.target = '_blank';
    card.rel = 'noopener noreferrer';
  }

  const top = el('div', 'app-card-top');
  const mark = el('span', 'app-mark', app.name.replace(/^420\s*/i, '').slice(0, 2).toUpperCase());
  const identity = el('div', 'app-identity');
  identity.append(el('strong', null, app.name), el('span', 'app-category', app.category));
  top.append(mark, identity);

  const description = el('p', 'app-description', app.description);
  const footer = el('div', 'app-card-footer');
  const tokenLabels = {unconfigured:'Release not configured',disconnected:'Connect Wallet to verify',checking:'Verifying Registry',verified:'Registry verified · read-only',blocked:'Runtime unavailable'};
  const label = internalToken ? (tokenLabels[tokenDiscovery?.status] || tokenLabels.unconfigured) :
    (app.available ? 'Verified' : (APP_RELEASE_STAGE_LABELS[app.releaseStage] || 'Not published'));
  const verification = el('span', `verification-badge ${available ? 'verified' : 'unavailable'}`, label);
  const action = el('span', 'app-open-label', internalToken ? 'Wallet-integrated' : (app.available ? 'Open ↗' : 'Unavailable'));
  footer.append(verification, action);
  card.append(top, description, footer);
  if(internalToken){
    const browse=el('button','ghost-button','Browse Token templates');browse.type='button';
    browse.addEventListener('click',()=>{
      const catalogue=card.closest('#services-section')?.querySelector('#token-template-catalogue');
      if(catalogue){catalogue.open=true;catalogue.querySelector('summary')?.focus();}
    });
    card.append(browse);
  }
  if (app.helpContextId && !app.available) {
    const help = resolveWalletHelp(helpBundle, app.helpContextId, 'genesis');
    if (help.available) {
      const link = el('a', null, 'Wallet connection help');
      link.href = help.url;
      card.append(link);
    }
  }
  return card;
}

function makeWebsiteCard(app) {
  // Navigation is not a dApp connection, verification or authorization grant.
  const card = el('a', 'app-card ecosystem-website');
  if (!isApprovedEcosystemWebsite(app)) throw new Error('Unapproved ecosystem website URL');
  card.href = app.url;
  card.target = '_blank';
  card.rel = 'noopener noreferrer';
  const top = el('div', 'app-card-top');
  const mark = el('span', 'app-mark', app.name.slice(0, 2).toUpperCase());
  const identity = el('div', 'app-identity');
  identity.append(el('strong', null, app.name), el('span', 'app-category', app.category));
  top.append(mark, identity);
  const footer = el('div', 'app-card-footer');
  footer.append(el('span', 'verification-badge unavailable', 'Website shortcut · not verified'), el('span', 'app-open-label', 'Visit ↗'));
  card.append(top, el('p', 'app-description', app.description), footer);
  return card;
}

function ensurePage(section) {
  if (section.dataset.appsPageInitialized === 'true') return;
  section.dataset.appsPageInitialized = 'true';
  section.replaceChildren();

  const heading = el('div', 'section-heading apps-heading');
  const copy = el('div');
  copy.append(el('p', 'eyebrow', 'Verified ecosystem gateway'), el('h2', null, '420 Apps'), el('p', 'muted', 'Launch only services resolved through the verified 420 ecosystem manifest.'));
  const trust = el('span', 'status-pill', 'Fail-closed discovery');
  trust.id = 'apps-trust-state';
  heading.append(copy, trust);

  const controls = el('div', 'apps-controls account-card');
  const search = document.createElement('input');
  search.id = 'apps-search';
  search.type = 'search';
  search.placeholder = 'Search verified apps…';
  search.autocomplete = 'off';
  search.setAttribute('aria-label', 'Search 420 Apps');
  const filters = el('div', 'apps-filters');
  for (const category of APP_CATEGORIES) {
    const button = el('button', `app-filter${category === 'all' ? ' active' : ''}`, category === 'all' ? 'All' : category[0].toUpperCase() + category.slice(1));
    button.type = 'button';
    button.dataset.category = category;
    filters.append(button);
  }
  controls.append(search, filters);
  const gateway = el('div','wallet-ecosystem-gateway');
  gateway.append(el('p','wallet-ecosystem-caption','Browse by verified service category. Unpublished services remain disabled.'));
  const quick = el('div','wallet-ecosystem-shortcuts');
  for (const category of APP_CATEGORIES.filter(value => value !== 'all')) {
    const button=el('button','wallet-ecosystem-shortcut',category[0].toUpperCase()+category.slice(1));
    button.type='button';
    button.dataset.categoryJump=category;
    button.setAttribute('aria-label','Show '+category+' applications');
    quick.append(button);
  }
  gateway.append(quick);


  const featuredHeading = el('div', 'section-heading compact-heading');
  featuredHeading.append(el('div', null), el('span', 'section-kicker', 'Featured verified services'));
  featuredHeading.firstChild.append(el('p', 'eyebrow', 'Featured'), el('h3', null, 'Quick launch'));
  const featured = el('div', 'featured-app-grid');
  featured.id = 'featured-apps';

  const allHeading = el('div', 'section-heading compact-heading');
  allHeading.append(el('div', null), el('span', 'section-kicker', 'Unavailable services remain disabled'));
  allHeading.firstChild.append(el('p', 'eyebrow', 'Catalog'), el('h3', null, 'All ecosystem apps'));
  const grid = el('div', 'app-grid');
  grid.id = 'services';
  grid.setAttribute('aria-live', 'polite');

  const note = el('div', 'apps-verification-note');
  note.innerHTML = '<strong>Verified service discovery</strong><span>Launch links are enabled only after the configured ecosystem manifest passes schema, verification and safe-protocol checks.</span>';

  const websitesHeading = el('div', 'section-heading compact-heading');
  websitesHeading.append(el('div', null), el('span', 'section-kicker', 'External website navigation only'));
  websitesHeading.firstChild.append(el('p', 'eyebrow', 'Websites'), el('h3', null, '420Integrated websites'));
  const websiteNote = el('p', 'muted', 'Website shortcuts are not verified Registry services. Visiting a site never connects your wallet or grants signing or spending permission. Links may be offline until deployed.');
  const websiteGrid = el('div', 'app-grid');
  websiteGrid.id = 'ecosystem-websites';
  const tokenCatalogue=el('details','token-catalogue account-card');
  tokenCatalogue.id='token-template-catalogue';
  section.append(heading, gateway, controls, tokenCatalogue, featuredHeading, featured, allHeading, grid, note, websitesHeading, websiteNote, websiteGrid);
}

export async function loadVerifiedApps(fetchImpl = globalThis.fetch) {
  const runtimeResponse = await fetchImpl('./runtime-config.json', { cache: 'no-store' });
  if (!runtimeResponse.ok) throw new Error(`runtime config ${runtimeResponse.status}`);
  const config = await runtimeResponse.json();
  let creativeAvailable=false;
  try { creativeAvailable=creativeRelease(config)!==null; } catch { /* Invalid optional pins stay disabled. */ }
  if (!config.manifest?.url) {
    return { apps: buildAppCatalog(APP_SERVICES.map((app) => ({ ...app, available: false, url: null }))), trust: 'Awaiting manifest', creativeAvailable };
  }
  const manifestResponse = await fetchImpl(config.manifest.url, { cache: 'no-store' });
  if (!manifestResponse.ok) throw new Error(`ecosystem manifest ${manifestResponse.status}`);
  const resolved = resolveServices(await manifestResponse.json(), APP_SERVICES);
  return { apps: buildAppCatalog(resolved), trust: 'Verified manifest', creativeAvailable };
}

export function renderApps(section, apps, { query = '', category = 'all', trust = 'Verified manifest', helpBundle, tokenDiscovery } = {}) {
  ensurePage(section);
  const featured = section.querySelector('#featured-apps');
  const grid = section.querySelector('#services');
  const trustState = section.querySelector('#apps-trust-state');
  const websiteGrid = section.querySelector('#ecosystem-websites');
  trustState.textContent = trust;
  trustState.dataset.state = trust === 'Verified manifest' ? 'passed' : 'idle';

  const filtered = filterAppCatalog(apps, { query, category });
  featured.replaceChildren(...filtered.filter((app) => app.featured && app.available).slice(0, 3).map((app) => makeAppCard(app, helpBundle, tokenDiscovery)));
  if (!featured.children.length) featured.append(el('p', 'muted', 'No featured verified services match this view.'));

  grid.replaceChildren(...filtered.map((app) => makeAppCard(app, helpBundle, tokenDiscovery)));
  if (!grid.children.length) grid.append(el('p', 'muted', 'No ecosystem apps match this search or category.'));
  // Named website shortcuts are always separate from manifest-verified services.
  const websites = filterEcosystemWebsites(query).filter((app) => category === 'all' || app.category === category);
  websiteGrid.replaceChildren(...websites.map(makeWebsiteCard));
  if (!websites.length) websiteGrid.append(el('p', 'muted', 'No website shortcuts match this search or category.'));
}

export async function initAppsPage() {
  const section = document.querySelector('#services-section');
  if (!section) return;
  installAppsStylesheet();
  ensurePage(section);
  const disposeCatalogue=mountTokenCatalogue420(section.querySelector('#token-template-catalogue'));

  let tokenDiscovery;
  let refresh=()=>{};
  const unsubscribe=walletTokenDiscovery420.subscribe(snapshot=>{tokenDiscovery=snapshot;refresh();});
  const helpBundlePromise = loadWalletHelpBundle().catch(() => null);
  let apps;
  let trust, creativeAvailable;
  try {
    ({ apps, trust, creativeAvailable } = await loadVerifiedApps());
  } catch (error) {
    apps = buildAppCatalog(APP_SERVICES.map((app) => ({ ...app, available: false, url: null })));
    trust = `Discovery blocked: ${error.message}`;
  }

  if (creativeAvailable === true) {
    const creative = el('a', 'ghost-button', 'View Cannaseur creative');
    creative.href = './cannaseur.html';
    section.querySelector('.wallet-ecosystem-gateway').append(creative);
  }
  const helpBundle = await helpBundlePromise;
  let category = 'all';
  const search = section.querySelector('#apps-search');
  refresh = () => renderApps(section, apps, { query: search.value, category, trust, helpBundle, tokenDiscovery });
  search.addEventListener('input', refresh);
  const chooseCategory=(value)=>{
    category=value;
    for(const peer of section.querySelectorAll('.app-filter')) peer.classList.toggle('active',peer.dataset.category===value);
    for(const peer of section.querySelectorAll('[data-category-jump]')) peer.setAttribute('aria-pressed',String(peer.dataset.categoryJump===value));
    refresh();
  };
  for (const button of section.querySelectorAll('.app-filter')) {
    button.addEventListener('click', () => chooseCategory(button.dataset.category));
  }
  for (const button of section.querySelectorAll('[data-category-jump]')) {
    button.addEventListener('click', () => chooseCategory(button.dataset.categoryJump));
  }
  refresh();

  // app.js may re-render the legacy service grid after connection-state updates.
  // Reassert this verified page without creating a second trust source.
  const observer = new MutationObserver(() => {
    if (!section.querySelector('#apps-search')) {
      observer.disconnect();
      unsubscribe();
      disposeCatalogue();
      delete section.dataset.appsPageInitialized;
      initAppsPage();
    }
  });
  observer.observe(section, { childList: true, subtree: true });
}

if (typeof document !== 'undefined') initAppsPage();
