// Only product entry points with their own manifest gate and session recovery belong here.
const products = Object.freeze({ dice: '/games/dice/' });

export function fundedEntry(manifest, product) {
  if (manifest?.schema !== '420bet-lobby-funded-v1' || manifest.status !== 'PROMOTED'
      || !Object.hasOwn(products, product) || !Object.hasOwn(manifest.products ?? {}, product)) return null;
  const entry = manifest.products[product];
  if (entry?.path !== products[product] || !Number.isSafeInteger(entry.chainId) || entry.chainId <= 0
      || !/^[a-f0-9]{64}$/.test(entry.deploymentSha256 ?? '')) return null;
  return entry.path + '?' + new URLSearchParams({
    mode: 'funded', chain: String(entry.chainId), release: entry.deploymentSha256,
  });
}
