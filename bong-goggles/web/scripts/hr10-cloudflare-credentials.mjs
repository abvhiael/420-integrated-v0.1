// Normalize only surrounding whitespace; never repair internal corruption.
// Cloudflare credentials must never appear in exceptions or diagnostics.
export function cloudflareCredentials(env=process.env){
 const token=(env.CLOUDFLARE_API_TOKEN??'').trim();
 const account=(env.CLOUDFLARE_ACCOUNT_ID??'').trim();
 if(!token||!account)throw Error('Cloudflare deployment secrets unavailable');
 if(!/^[A-Za-z0-9_-]+$/.test(token))throw Error('Cloudflare API token contains invalid characters; supply the raw token only');
 if(!/^[a-fA-F0-9]{32}$/.test(account))throw Error('Cloudflare account ID must be 32 hexadecimal characters');
 return {token,account:account.toLowerCase()};
}
