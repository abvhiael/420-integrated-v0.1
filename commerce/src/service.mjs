import { keccak256, toUtf8Bytes } from 'ethers';
import { requireThat, text, wallet, bytes32, integer, quantity, keys, id, hash, safeMedia, encryptDelivery, decryptDelivery } from './security.mjs';
import { fixedPrice, orderStates } from './authority.mjs';
import { canonicalRefundProposal, refundAccounting, refundRequestEvidence, arbitrationRefundCommitment } from './refund.mjs';
import {MARKET_ARBITRATION_DOMAIN,MARKET_ORIGIN_COMPONENT,CASE_STATES} from './arbitration.mjs';
import {conditionalCapabilities} from './shared-services.mjs';

const editableScopes = ['branding','catalogue','categories','media'];
const zeroAddress='0x'+'0'.repeat(40);
const uint64word=value=>{requireThat(typeof value==='string'&&/^(0|[1-9][0-9]{0,19})$/.test(value)&&BigInt(value)<2n**64n,'invalid_generation');return value;};
const delegateBinding=async(source,merchantId,controller)=>wallet(controller)+':'+uint64word(await source.merchantGeneration(merchantId));
const objectID = value => { requireThat(typeof value === 'string' && /^[a-f0-9]{64}$/.test(value), 'invalid_id'); return value; };
const word=value=>{requireThat(typeof value==='string'&&/^0x[0-9a-f]{64}$/.test(value),'invalid_bytes32');return value;};
const version = value => integer(value,1,Number.MAX_SAFE_INTEGER);
const slug = value => { requireThat(typeof value === 'string' && /^[a-z0-9][a-z0-9-]{1,62}[a-z0-9]$/.test(value), 'invalid_slug'); return value; };
export class CommerceService {
  constructor(db, authority, projection, { chainId, deliveryKey, now = Date.now, externalProjections=null, admission=null, sharedServices=null }) {
    this.db=db; this.authority=authority; this.projection=projection; this.chainId=chainId; this.deliveryKey=deliveryKey; this.now=now; this.activeUploads=0;this.externalProjections=externalProjections;this.admission=admission;this.sharedServices=sharedServices;
  }
  async source() {
    requireThat(this.projection.health().state !== 'halted','projection_halted',503);
    const source = await this.authority.snapshot();
    requireThat(source.finalized === true && source.chainId === this.chainId,'authority_mismatch',503);
    return source;
  }
  store(storeId) { const store=this.db.get('SELECT * FROM stores WHERE store_id=?',objectID(storeId)); requireThat(store,'not_found',404); return store; }
  async access(actor, storeId, scope) {
    actor=wallet(actor); const store=this.store(storeId), source=await this.source(), merchant=await source.merchant(store.merchant_id);
    requireThat(merchant.active && wallet(merchant.controller)!=='0x0000000000000000000000000000000000000000','inactive_merchant',403);
    if (actor !== wallet(merchant.controller)) {
      const delegate=this.db.get('SELECT * FROM delegates WHERE store_id=? AND wallet=?',storeId,actor);
      requireThat(editableScopes.includes(scope) && delegate && delegate.expires_at>this.now() && delegate.controller_reference===await delegateBinding(source,store.merchant_id,merchant.controller) && JSON.parse(delegate.scopes).includes(scope),'forbidden',403);
    }
    return {store,source,merchant,actor};
  }
  mutate(actor, store, operation, object, fn) { return this.db.transaction(() => { const result=fn(); this.db.audit(actor,store,operation,object,this.now()); return result; }); }
  async builder(actor,storeId) {
    actor=wallet(actor);const store=this.store(storeId),source=await this.source(),merchant=await source.merchant(store.merchant_id);
    requireThat(merchant.active&&wallet(merchant.controller)!==zeroAddress,'inactive_merchant',403);
    let permissions;
    if(wallet(merchant.controller)===actor)permissions=[...editableScopes,'publish','delegate'];
    else {const d=this.db.get('SELECT * FROM delegates WHERE store_id=? AND wallet=?',storeId,actor);requireThat(d&&d.expires_at>this.now()&&d.controller_reference===await delegateBinding(source,store.merchant_id,merchant.controller),'forbidden',403);permissions=JSON.parse(d.scopes);requireThat(permissions.length,'forbidden',403);}
    const has=s=>permissions.includes(s);
    return {store:{...store,controller_reference:wallet(merchant.controller)},permissions,branding:has('branding')?this.db.get('SELECT * FROM store_branding WHERE store_id=?',storeId):null,categories:has('categories')?this.db.all('SELECT * FROM store_categories WHERE store_id=?',storeId):[],products:has('catalogue')?this.db.all('SELECT * FROM products WHERE store_id=?',storeId):[],variants:has('catalogue')?this.db.all('SELECT v.* FROM product_variants v JOIN products p ON p.product_id=v.product_id WHERE p.store_id=?',storeId):[],media:has('media')?this.db.all('SELECT object_id,content_hash,content_type FROM media WHERE store_id=?',storeId):[],releases:has('branding')?this.db.all('SELECT version,branding,published_at FROM store_releases WHERE store_id=? ORDER BY version DESC LIMIT 50',storeId):[]};
  }
  async identity(actor,merchantId) {
    bytes32(merchantId); actor=wallet(actor); const source=await this.source(),merchant=await source.merchant(merchantId);
    const registered=wallet(merchant.controller)!=='0x0000000000000000000000000000000000000000';
    requireThat(!registered || wallet(merchant.controller)===actor,'forbidden',403);
    const store=registered?this.db.get('SELECT * FROM stores WHERE merchant_id=?',merchantId):null;
    let display=registered?{identity:{status:'NOT_VERIFIED',authority:'420Identity/420Verify',authorizesMerchantActions:false,authorizesPayout:false},names:{status:'NOT_VERIFIED',authority:'420Names',authorizesMerchantActions:false}}:null;
    if(registered&&source.merchantDisplay){
      try{display=await source.merchantDisplay(merchant);}catch{display={identity:{status:'UNAVAILABLE',authority:'420Identity/420Verify',authorizesMerchantActions:false,authorizesPayout:false},names:{status:'UNAVAILABLE',authority:'420Names',authorizesMerchantActions:false}};}
    }
    return {registered,merchant,store:store?{...store,controller_reference:wallet(merchant.controller)}:null,display,provenance:this.provenance(source)};
  }
  provenance(source) {return {chainId:this.chainId,blockHash:source.blockHash,blockNumber:source.blockNumber,finalized:true};}
  plan(source,contract,method,args,details) {
    const expiresAt=Math.min(this.now()+60000,source.expiresAt??this.now()+60000);
    return {...details,expiresAt,provenance:this.provenance(source),intent:source.transaction(contract,method,args)};
  }
  async registration(actor,input) {
    keys(input,['merchantId','profileId','metadataHash','payout']); actor=wallet(actor);
    const args=[bytes32(input.merchantId),word(input.profileId),word(input.metadataHash),wallet(input.payout)],source=await this.source(),merchant=await source.merchant(input.merchantId);
    requireThat(wallet(merchant.controller)==='0x0000000000000000000000000000000000000000','merchant_exists',409);
    return this.plan(source,'MerchantRegistry420','register',args,{merchantId:input.merchantId,controller:actor,payout:args[3]});
  }
  async merchantControl(actor,merchantId) {
    actor=wallet(actor);bytes32(merchantId);
    const source=await this.source(),merchant=await source.merchant(merchantId);
    requireThat(merchant.active&&wallet(merchant.controller)!==zeroAddress,'inactive_merchant',403);
    const control=await source.merchantControl(merchantId);
    requireThat(actor===wallet(merchant.controller)||actor===wallet(control.pendingController),'forbidden',403);
    return {merchantId,controller:wallet(merchant.controller),status:Number(merchant.status),payoutVersion:Number(merchant.payoutVersion),...control,provenance:this.provenance(source)};
  }
  async merchantControlPlan(actor,merchantId,input) {
    actor=wallet(actor);bytes32(merchantId);
    const source=await this.source(),merchant=await source.merchant(merchantId);
    requireThat(merchant.active&&wallet(merchant.controller)!==zeroAddress,'inactive_merchant',403);
    const control=await source.merchantControl(merchantId);
    requireThat(uint64word(input.generation)===control.generation,'stale_controller',409);
    const previous=wallet(merchant.controller);
    let args;
    if(input.method==='proposeController'){
      keys(input,['method','generation','successor']);requireThat(actor===previous,'forbidden',403);
      const successor=wallet(input.successor);requireThat(successor!==previous,'invalid_controller');
      args=[merchantId,successor,input.generation];
    }else if(input.method==='acceptController'){
      keys(input,['method','generation','previous']);requireThat(actor===wallet(control.pendingController)&&actor!==previous,'forbidden',403);
      requireThat(wallet(input.previous)===previous,'stale_controller',409);
      args=[merchantId,previous,input.generation];
    }else if(input.method==='schedulePayoutChecked'){
      keys(input,['method','generation','payout','planHash','activatesAt','payoutVersion']);requireThat(actor===previous,'forbidden',403);
      const payout=wallet(input.payout);requireThat(payout!==zeroAddress,'invalid_payout');
      integer(input.payoutVersion,1,2**32-2);requireThat(input.payoutVersion===Number(merchant.payoutVersion),'stale_payout',409);
      const timestamp=source.blockTimestamp;integer(timestamp,0,Number.MAX_SAFE_INTEGER);
      const min=timestamp+([2,3].includes(Number(merchant.status))?86400:0);
      integer(input.activatesAt,min,Number.MAX_SAFE_INTEGER);
      args=[merchantId,payout,word(input.planHash),input.activatesAt,input.payoutVersion,input.generation];
    }else requireThat(false,'invalid_control_method');
    return this.plan(source,'MerchantRegistry420',input.method,args,{merchantId,controller:actor,generation:input.generation});
  }
  async merchantListing(actor,storeId,listingId) {
    const {source,merchant}=await this.access(actor,storeId,'catalogue'),listing=await source.listing(bytes32(listingId));
    requireThat(listing && wallet(listing.seller)===wallet(merchant.controller),'listing_tenant',403);
    return {listingId,listing,provenance:this.provenance(source),reservationRequired:true};
  }
  async admit(source,merchantId,merchant,listingId,listing,operation){if(this.admission)await this.admission.check(source,merchantId,merchant,listingId,listing,operation);}
  async listingPlan(actor,storeId,productId,input) {
    keys(input,['version','method','listingId','revision','sellerProfileId','itemClass','assetRef','policyId','adapterId','quoteAsset','unitPrice','quantity','expiresAt']);
    const {source,merchant}=await this.access(actor,storeId,'publish'),p=this.db.get('SELECT * FROM products WHERE store_id=? AND product_id=?',storeId,objectID(productId));
    requireThat(p && p.version===version(input.version),'version_conflict',409);
    requireThat(['createListing','reviseListing'].includes(input.method),'invalid_listing_method');
    const listingId=bytes32(input.listingId),policyId=bytes32(input.policyId),adapterId=bytes32(input.adapterId),asset=wallet(input.quoteAsset);
    // Zero address is the canonical native $420 settlement-asset representation.
    // The owning Market and Pay contracts still validate their own policy/adapter.
    quantity(input.unitPrice);quantity(input.quantity);integer(input.expiresAt,0,Number.MAX_SAFE_INTEGER);
    requireThat(input.expiresAt===0 || input.expiresAt>Math.floor(this.now()/1000),'invalid_expiry');
    const policy=await source.policy(policyId,adapterId);requireThat(policy.policyActive&&policy.adapterActive,'inactive_policy',409);
    const listing=await source.listing(listingId);let args,revision;
    if(input.method==='createListing') {
      requireThat(!listing || wallet(listing.seller)==='0x0000000000000000000000000000000000000000','listing_exists',409);
      requireThat(['PHYSICAL_GOOD','SERVICE','DIGITAL_GOOD','LICENSE','GAME_ASSET','CREATIVE_PRODUCT','MERCHANT_INVENTORY'].map(x=>keccak256(toUtf8Bytes('420/MARKET/ITEM/'+x+'/V1'))).includes(input.itemClass),'invalid_item_class');
      args=[listingId,word(input.sellerProfileId),bytes32(input.itemClass),bytes32(input.assetRef),p.metadata_hash,policyId,fixedPrice,adapterId,asset,input.unitPrice,input.quantity,input.expiresAt];revision=1;
    } else {
      requireThat(listing && wallet(listing.seller)===wallet(merchant.controller) && Number(listing.revision)===integer(input.revision,1,2**32-2),'listing_binding',409);
      requireThat(input.quantity===listing.quantity,'quantity_immutable',409);
      args=[listingId,p.metadata_hash,policyId,fixedPrice,adapterId,asset,input.unitPrice,input.quantity,input.expiresAt];revision=input.revision+1;
    }
    const store=this.store(storeId);await this.admit(source,store.merchant_id,merchant,listingId,{seller:wallet(merchant.controller),itemClass:input.method==='createListing'?input.itemClass:listing.itemClass,assetRef:input.method==='createListing'?input.assetRef:listing.assetRef,metadataHash:p.metadata_hash,policyId,settlementAdapterId:adapterId,quoteAsset:asset,revision,unitPrice:input.unitPrice,quantity:input.quantity},'LISTING_PLAN');
    return this.plan(source,'ListingRegistry420',input.method,args,{productId,productVersion:p.version,metadataHash:p.metadata_hash,listingId,revision,controller:wallet(merchant.controller)});
  }
  async createStore(actor,input) {
    keys(input,['merchantId','slug']); bytes32(input.merchantId); slug(input.slug);
    const source=await this.source(), merchant=await source.merchant(input.merchantId); actor=wallet(actor);
    requireThat(merchant.active && wallet(merchant.controller)===actor,'forbidden',403);
    const storeId=id();
    return this.mutate(actor,storeId,'create_store',storeId,() => {
      this.db.run('INSERT INTO stores VALUES(?,?,?,?,\'draft\',?,?,1)',storeId,input.merchantId,actor,input.slug,this.now(),this.now());
      this.db.run('INSERT INTO store_branding VALUES(?,NULL,NULL,\'default\',\'\',1)',storeId);
      return this.store(storeId);
    });
  }
  async updateStore(actor,storeId,input) {
    keys(input,['version','status','slug','designVersion','categoryVersions']); version(input.version); slug(input.slug); requireThat(['draft','published'].includes(input.status),'invalid_status');
    const {store,source,merchant}=await this.access(actor,storeId,'publish');
    if(input.status==='published'&&this.admission)await this.admission.merchantEligible(source,store.merchant_id,merchant);
    return this.mutate(actor,storeId,'update_store',storeId,() => {
      if(input.designVersion!==undefined)requireThat(this.db.get('SELECT version FROM store_branding WHERE store_id=?',storeId).version===version(input.designVersion),'design_conflict',409);
      if(input.categoryVersions!==undefined){requireThat(Array.isArray(input.categoryVersions),'invalid_categories');const expected=this.db.all('SELECT category_id,version FROM store_categories WHERE store_id=? ORDER BY category_id',storeId);requireThat(JSON.stringify(expected)===JSON.stringify(input.categoryVersions),'design_conflict',409);}
      requireThat(this.db.run('UPDATE stores SET slug=?,status=?,updated_at=?,version=version+1 WHERE store_id=? AND version=?',input.slug,input.status,this.now(),storeId,input.version).changes===1,'version_conflict',409); if(input.status==='published') this.db.run('INSERT INTO store_releases VALUES(?,?,?,?,?)',storeId,input.version+1,JSON.stringify(this.db.get('SELECT * FROM store_branding WHERE store_id=?',storeId)),JSON.stringify(this.db.all("SELECT category_id,parent_id,global_taxonomy_id,slug,sort_order FROM store_categories WHERE store_id=? AND visibility='public' ORDER BY sort_order,category_id",storeId)),this.now()); return this.store(storeId);
    });
  }
  async delegate(actor,storeId,input) {
    keys(input,['wallet','scopes','expiresAt']); const {store,source,merchant}=await this.access(actor,storeId,'delegate');
    const binding=await delegateBinding(source,store.merchant_id,merchant.controller);
    const target=wallet(input.wallet); requireThat(Array.isArray(input.scopes) && input.scopes.every(s => editableScopes.includes(s)) && new Set(input.scopes).size===input.scopes.length,'invalid_scope'); integer(input.expiresAt,this.now(),this.now()+86400000);
    return this.mutate(actor,storeId,'delegate',target,() => this.db.run('INSERT INTO delegates VALUES(?,?,?,?,?) ON CONFLICT(store_id,wallet) DO UPDATE SET controller_reference=excluded.controller_reference,scopes=excluded.scopes,expires_at=excluded.expires_at',storeId,target,binding,JSON.stringify(input.scopes),input.expiresAt));
  }
  mediaReferences(storeId, ids) {
    requireThat(Array.isArray(ids) && ids.length<=12 && new Set(ids).size===ids.length,'invalid_media_manifest');
    return ids.map(mediaId => { const media=this.db.get('SELECT object_id,content_hash FROM media WHERE object_id=? AND store_id=?',objectID(mediaId),storeId); requireThat(media,'media_tenant',403); return media; });
  }
  async branding(actor,storeId,input) {
    keys(input,['version','avatar','banner','theme','description']); version(input.version); text(input.description); requireThat(['default','light','dark'].includes(input.theme),'invalid_theme');
    await this.access(actor,storeId,'branding'); this.mediaReferences(storeId,[...new Set([input.avatar,input.banner].filter(Boolean))]);
    return this.mutate(actor,storeId,'branding',storeId,() => {
      requireThat(this.db.run('UPDATE store_branding SET avatar_object_id=?,banner_object_id=?,theme_id=?,public_description=?,version=version+1 WHERE store_id=? AND version=?',input.avatar??null,input.banner??null,input.theme,input.description,storeId,input.version).changes===1,'version_conflict',409);
      return this.db.get('SELECT * FROM store_branding WHERE store_id=?',storeId);
    });
  }
  async upload(actor,storeId,data,mime) {
    await this.access(actor,storeId,'media');requireThat(this.activeUploads<2,'media_capacity',429);
    this.activeUploads++;let sanitized;try{sanitized=await safeMedia(data,mime);}finally{this.activeUploads--;}
    // Revalidate after potentially expensive decoding, before committing.
    await this.access(actor,storeId,'media'); const objectId=id();
    return this.mutate(actor,storeId,'media_upload',objectId,() => {
      const usage=this.db.get('SELECT COUNT(*) AS n,COALESCE(SUM(length(content)),0) AS bytes FROM media WHERE store_id=?',storeId);
      requireThat(usage.n<200 && usage.bytes+sanitized.length<=100*1024*1024,'media_quota',429);
      this.db.run('INSERT INTO media VALUES(?,?,?,?,\'image/png\',?)',objectId,storeId,hash(sanitized),sanitized,this.now());
      return {objectId,contentHash:hash(sanitized),contentType:'image/png'};
    });
  }
  publicMedia(mediaId) {
    const row=this.db.get("SELECT m.content,m.content_type FROM media m JOIN stores s ON s.store_id=m.store_id WHERE m.object_id=? AND s.status='published' AND (EXISTS(SELECT 1 FROM store_releases r WHERE r.store_id=s.store_id AND r.version=(SELECT MAX(version) FROM store_releases WHERE store_id=s.store_id) AND (json_extract(r.branding,'$.avatar_object_id')=m.object_id OR json_extract(r.branding,'$.banner_object_id')=m.object_id)) OR EXISTS(SELECT 1 FROM products p,json_each(p.media_manifest) j WHERE p.store_id=s.store_id AND p.publish_state='published' AND j.value=m.object_id))",objectID(mediaId));
    requireThat(row,'not_found',404);
    if(this.admission){
      const branding=this.db.get("SELECT 1 FROM store_releases r JOIN media m ON m.store_id=r.store_id WHERE m.object_id=? AND r.version=(SELECT MAX(version) FROM store_releases WHERE store_id=r.store_id) AND (json_extract(r.branding,'$.avatar_object_id')=m.object_id OR json_extract(r.branding,'$.banner_object_id')=m.object_id)",mediaId);
      if(!branding){const products=this.db.all("SELECT s.merchant_id,p.canonical_listing_id,p.metadata_hash,p.listing_revision,c.payload,c.finalized FROM media m JOIN stores s ON s.store_id=m.store_id JOIN products p ON p.store_id=m.store_id JOIN catalogue_projection c ON c.listing_id=p.canonical_listing_id WHERE m.object_id=? AND p.publish_state='published' AND EXISTS(SELECT 1 FROM json_each(p.media_manifest) j WHERE j.value=m.object_id) LIMIT 1000",mediaId);requireThat(this.projection.health().state!=='halted'&&products.some(p=>{const l=JSON.parse(p.payload);return p.finalized===1&&l.active&&l.metadataHash===p.metadata_hash&&Number(l.revision)===p.listing_revision&&this.admission.approved(p.merchant_id,p.canonical_listing_id,l);}), 'not_found',404);}
    }
    return row;
  }
  async category(actor,storeId,input) {
    keys(input,['id','version','slug','parent','globalTaxonomy','order','visibility']); await this.access(actor,storeId,'categories'); slug(input.slug); integer(input.order,0,1000); requireThat(['public','hidden'].includes(input.visibility),'invalid_visibility');
    if(input.parent) requireThat(this.db.get('SELECT 1 FROM store_categories WHERE category_id=? AND store_id=? AND parent_id IS NULL',objectID(input.parent),storeId),'category_parent');
    if(input.globalTaxonomy) requireThat(this.db.get('SELECT 1 FROM store_categories WHERE category_id=? AND store_id IS NULL',objectID(input.globalTaxonomy)),'global_taxonomy');
    const categoryId=input.id ? objectID(input.id) : id(); requireThat(categoryId!==input.parent,'category_cycle');
    return this.mutate(actor,storeId,'category',categoryId,() => {
      requireThat(this.db.get('SELECT COUNT(*) AS n FROM store_categories WHERE store_id=?',storeId).n<100 || input.id,'category_quota',429);
      if(input.id) { version(input.version); requireThat(this.db.run('UPDATE store_categories SET parent_id=?,global_taxonomy_id=?,slug=?,sort_order=?,visibility=?,version=version+1 WHERE category_id=? AND store_id=? AND version=?',input.parent??null,input.globalTaxonomy??null,input.slug,input.order,input.visibility,categoryId,storeId,input.version).changes===1,'version_conflict',409); }
      else this.db.run('INSERT INTO store_categories VALUES(?,?,?,?,?,?,?,1)',categoryId,storeId,input.parent??null,input.globalTaxonomy??null,input.slug,input.order,input.visibility);
      return this.db.get('SELECT * FROM store_categories WHERE category_id=?',categoryId);
    });
  }
  metadata(storeId,input) {
    const media=this.mediaReferences(storeId,input.media);
    const manifest={schema:'420-commerce-product-v1',sku:input.sku,description:input.description,media:media.map(m => m.content_hash)};
    return { manifest, metadataHash:keccak256(toUtf8Bytes(JSON.stringify(manifest))) };
  }
  async product(actor,storeId,input) {
    keys(input,['id','version','sku','description','media','category','listingId','revision','publishState']); text(input.sku,80); requireThat(input.sku.length>0,'empty_sku'); text(input.description,8000); requireThat(['draft','published'].includes(input.publishState),'invalid_publish_state');
    const existing=input.id?this.db.get('SELECT publish_state,version FROM products WHERE store_id=? AND product_id=?',storeId,objectID(input.id)):null;
    const {source,merchant}=await this.access(actor,storeId,input.publishState==='published'||existing?.publish_state==='published' ? 'publish':'catalogue');
    if(input.id)requireThat(existing&&existing.version===version(input.version),'version_conflict',409);
    if(input.category) requireThat(this.db.get('SELECT 1 FROM store_categories WHERE category_id=? AND store_id=?',objectID(input.category),storeId),'category_tenant',403);
    const {metadataHash,manifest}=this.metadata(storeId,input);
    if(input.listingId) bytes32(input.listingId); if(input.revision) integer(input.revision,1,2**32-1);
    if(input.publishState==='published') {
      const listing=await source.listing(bytes32(input.listingId));
      requireThat(listing && listing.active && wallet(listing.seller)===wallet(merchant.controller) && Number(listing.revision)===input.revision && listing.metadataHash===metadataHash && listing.policyActive && listing.adapterActive && (listing.expiresAt==='0' || BigInt(listing.expiresAt)>BigInt(Math.floor(this.now()/1000))),'listing_binding',409);
      await this.admit(source,this.store(storeId).merchant_id,merchant,input.listingId,listing,'PUBLISH_PRODUCT');
    }
    const productId=input.id?objectID(input.id):id();
    return this.mutate(actor,storeId,'product',productId,() => {
      requireThat(!input.listingId || !this.db.get('SELECT 1 FROM product_variants WHERE canonical_listing_id=?',input.listingId),'variant_stock_alias',409);
      requireThat(this.db.get('SELECT COUNT(*) AS n FROM products WHERE store_id=?',storeId).n<1000 || input.id,'product_quota',429);
      if(input.id) { version(input.version); requireThat(this.db.run('UPDATE products SET canonical_listing_id=?,listing_revision=?,metadata_hash=?,sku=?,description=?,media_manifest=?,category_id=?,publish_state=?,version=version+1 WHERE product_id=? AND store_id=? AND version=?',input.listingId??null,input.revision??null,metadataHash,input.sku,input.description,JSON.stringify(input.media),input.category??null,input.publishState,productId,storeId,input.version).changes===1,'version_conflict',409); }
      else this.db.run('INSERT INTO products VALUES(?,?,?,?,?,?,?,?,?,?,1)',productId,storeId,input.listingId??null,input.revision??null,metadataHash,input.sku,input.description,JSON.stringify(input.media),input.category??null,input.publishState);
      return {...this.db.get('SELECT * FROM products WHERE product_id=?',productId),metadataManifest:manifest};
    });
  }
  async variant(actor,storeId,productId,input) {
    keys(input,['id','version','options','sku','listingId']); await this.access(actor,storeId,'catalogue'); objectID(productId); text(input.sku,80); requireThat(input.sku.length>0,'empty_sku'); keys(input.options,Object.keys(input.options??{})); requireThat(Object.keys(input.options).length>0 && Object.keys(input.options).length<=8,'variant_options');
    for(const [key,value] of Object.entries(input.options)) { text(key,40); text(value,80); }
    const parent=this.db.get('SELECT * FROM products WHERE product_id=? AND store_id=?',productId,storeId);
    requireThat(parent,'product_tenant',403);
    const previous=input.id?this.db.get('SELECT canonical_listing_id,version FROM product_variants WHERE variant_id=? AND product_id=?',objectID(input.id),productId):null;
    if(input.id)requireThat(previous&&previous.version===version(input.version),'version_conflict',409);
    if(input.listingId||previous?.canonical_listing_id||parent.publish_state==='published'){
      const {source,merchant}=await this.access(actor,storeId,'publish');
      if(input.listingId){bytes32(input.listingId);const listing=await source.listing(input.listingId);requireThat(listing&&wallet(listing.seller)===wallet(merchant.controller)&&listing.active&&listing.metadataHash===parent.metadata_hash&&listing.policyActive&&listing.adapterActive&&(listing.expiresAt==='0'||BigInt(listing.expiresAt)>BigInt(Math.floor(this.now()/1000))),'variant_listing',409);await this.admit(source,this.store(storeId).merchant_id,merchant,input.listingId,listing,'PUBLISH_VARIANT');}
    }
    const variantId=input.id?objectID(input.id):id();
    return this.mutate(actor,storeId,'variant',variantId,() => {
      requireThat(this.db.get('SELECT version FROM products WHERE product_id=? AND store_id=?',productId,storeId)?.version===parent.version,'version_conflict',409);
      requireThat(!input.listingId || !this.db.get('SELECT 1 FROM products WHERE canonical_listing_id=?',input.listingId),'variant_stock_alias',409);
      requireThat(this.db.get('SELECT COUNT(*) AS n FROM product_variants WHERE product_id=?',productId).n<100 || input.id,'variant_quota',429);
      if(input.id) { version(input.version); requireThat(this.db.run('UPDATE product_variants SET option_json=?,canonical_listing_id=?,variant_sku=?,version=version+1 WHERE variant_id=? AND product_id=? AND version=?',JSON.stringify(input.options),input.listingId??null,input.sku,variantId,productId,input.version).changes===1,'version_conflict',409); }
      else this.db.run('INSERT INTO product_variants VALUES(?,?,?,?,?,1)',variantId,productId,JSON.stringify(input.options),input.listingId??null,input.sku);
      return this.db.get('SELECT * FROM product_variants WHERE variant_id=?',variantId);
    });
  }
  publicStores({query='',offset=0,limit=20}={}) {
    text(query,120); integer(offset,0,100000); integer(limit,1,100);
    const items=this.db.all("SELECT s.store_id,s.slug,b.theme_id,b.public_description,b.avatar_object_id,b.banner_object_id FROM stores s JOIN store_releases r ON r.store_id=s.store_id AND r.version=(SELECT MAX(version) FROM store_releases WHERE store_id=s.store_id) JOIN store_branding b ON b.store_id=s.store_id WHERE s.status='published' AND instr(lower(s.slug||' '||json_extract(r.branding,'$.public_description')),lower(?))>0 ORDER BY s.slug LIMIT ? OFFSET ?",query,limit+1,offset);
    for(const item of items){const release=this.db.get('SELECT branding FROM store_releases WHERE store_id=? ORDER BY version DESC LIMIT 1',item.store_id);requireThat(release,'release_unavailable',503);const b=JSON.parse(release.branding);Object.assign(item,{theme_id:b.theme_id,public_description:b.public_description,avatar_object_id:b.avatar_object_id,banner_object_id:b.banner_object_id});}
    return this.page(items,offset,limit);
  }
  page(items,offset,limit) { const provenance=this.projection.health();return {schema:'420-commerce-api-v1',authoritative:false,state:provenance.state==='ready'?(items.length?'ready':'empty'):'degraded',provenance,items:items.slice(0,limit),nextOffset:items.length>limit?offset+limit:null}; }
  publicStore(slugValue) {
    slug(slugValue);
    const row=this.db.get("SELECT s.store_id,s.slug,r.branding,r.categories FROM stores s JOIN store_releases r ON r.store_id=s.store_id AND r.version=(SELECT MAX(version) FROM store_releases WHERE store_id=s.store_id) WHERE s.slug=? AND s.status='published'",slugValue);
    requireThat(row,'not_found',404);
    const b=JSON.parse(row.branding);
    return {store_id:row.store_id,slug:row.slug,theme_id:b.theme_id,public_description:b.public_description,avatar_object_id:b.avatar_object_id,banner_object_id:b.banner_object_id,categories:JSON.parse(row.categories),authoritative:false,provenance:this.projection.health()};
  }
  globalCategories() { return {items:this.db.all("SELECT category_id,parent_id,slug,sort_order FROM store_categories WHERE store_id IS NULL AND visibility='public' ORDER BY sort_order,category_id"),authoritative:false}; }
  // Operator-approved taxonomy is presentation data; merchant routes cannot
  // modify it. Snapshot replacement is transactionally validated as a full set.
  reconcileTaxonomy(items) {
    requireThat(Array.isArray(items)&&items.length<=100,'taxonomy_size');
    const seen=new Set();for(const item of items){keys(item,['id','slug','parent','order']);objectID(item.id);slug(item.slug);integer(item.order,0,1000);requireThat(!seen.has(item.id),'taxonomy_duplicate');seen.add(item.id);}
    for(const item of items)if(item.parent)requireThat(items.some(p=>p.id===item.parent&&!p.parent)&&item.parent!==item.id,'taxonomy_parent');
    this.db.transaction(()=>{
      const old=this.db.all('SELECT category_id FROM store_categories WHERE store_id IS NULL ORDER BY parent_id IS NULL ASC');
      requireThat(old.every(row=>seen.has(row.category_id)||!this.db.get('SELECT 1 FROM store_categories WHERE global_taxonomy_id=?',row.category_id)),'taxonomy_in_use');
      for(const item of [...items.filter(x=>!x.parent),...items.filter(x=>x.parent)])this.db.run("INSERT INTO store_categories VALUES(?,NULL,?,NULL,?,?,'public',1) ON CONFLICT(category_id) DO UPDATE SET parent_id=excluded.parent_id,slug=excluded.slug,sort_order=excluded.sort_order,version=version+1 WHERE store_categories.store_id IS NULL",item.id,item.parent??null,item.slug,item.order);
      requireThat(items.every(item=>this.db.get('SELECT 1 FROM store_categories WHERE category_id=? AND store_id IS NULL',item.id)),'taxonomy_tenant');
      for(const row of old.filter(row=>!seen.has(row.category_id)))this.db.run('DELETE FROM store_categories WHERE category_id=?',row.category_id);
      this.db.audit('approved-configuration',null,'taxonomy_reconcile',hash(JSON.stringify(items)),this.now());
    });
  }
  async availability(productId,variantId=null) {
    const row=this.db.get("SELECT p.* FROM products p JOIN stores s ON s.store_id=p.store_id WHERE p.product_id=? AND p.publish_state='published' AND s.status='published'",objectID(productId));requireThat(row,'not_found',404);
    const variant=variantId?this.db.get('SELECT canonical_listing_id FROM product_variants WHERE product_id=? AND variant_id=?',row.product_id,objectID(variantId)):null;
    if(variantId)requireThat(variant?.canonical_listing_id,'not_found',404);
    const listingId=variant?.canonical_listing_id??row.canonical_listing_id;
    const source=await this.source(),merchant=await source.merchant(this.store(row.store_id).merchant_id),listing=await source.listing(listingId);
    requireThat(merchant.active&&listing&&listing.active&&wallet(listing.seller)===wallet(merchant.controller)&&(variant?Number(listing.revision)>0:Number(listing.revision)===row.listing_revision)&&listing.metadataHash===row.metadata_hash&&listing.policyActive&&listing.adapterActive&&(listing.expiresAt==='0'||BigInt(listing.expiresAt)>BigInt(Math.floor(this.now()/1000))),'listing_unavailable',409);
    await this.admit(source,this.store(row.store_id).merchant_id,merchant,listingId,listing,'AVAILABILITY');
    return {listingId,revision:Number(listing.revision),available:listing.available,inventory:listing.inventory??null,reservationRequired:true,authority:'Market.InventoryReservation420',provenance:{chainId:this.chainId,blockHash:source.blockHash,blockNumber:source.blockNumber,finalized:true}};
  }
  search({query='',storeId=null,category=null,offset=0,limit=20,productId=null,sort='default'}={}) {
    text(query,120); integer(offset,0,100000); integer(limit,1,100); if(storeId)objectID(storeId); if(category)objectID(category); if(productId)objectID(productId);
    requireThat(['default','name','name-desc'].includes(sort),'invalid_sort');
    const sortSql={default:'p.product_id',name:'p.sku COLLATE NOCASE ASC,p.product_id', 'name-desc':'p.sku COLLATE NOCASE DESC,p.product_id'}[sort];
    const rows=this.db.all("SELECT p.product_id,p.store_id,p.sku,p.description,p.media_manifest,p.canonical_listing_id,p.listing_revision,p.metadata_hash,c.payload,c.block_number,c.block_hash,c.finalized FROM products p JOIN stores s ON s.store_id=p.store_id JOIN store_releases r ON r.store_id=s.store_id AND r.version=(SELECT MAX(version) FROM store_releases WHERE store_id=s.store_id) LEFT JOIN catalogue_projection c ON c.listing_id=p.canonical_listing_id WHERE p.publish_state='published' AND s.status='published' AND (? IS NULL OR p.store_id=?) AND (? IS NULL OR EXISTS (SELECT 1 FROM json_each(r.categories) k WHERE json_extract(k.value,'$.category_id')=p.category_id AND (json_extract(k.value,'$.category_id')=? OR json_extract(k.value,'$.global_taxonomy_id')=?))) AND (? IS NULL OR p.product_id=?) AND instr(lower(p.sku||' '||p.description),lower(?))>0 ORDER BY "+sortSql+" LIMIT ? OFFSET ?",storeId,storeId,category,category,category,productId,productId,query,limit+1,offset);
    const halted=this.projection.health().state==='halted';
    const items=(this.admission?rows.slice(0,limit):rows).flatMap(row => {
      const {payload,...publicData}=row,listing=!halted&&payload?JSON.parse(payload):null;
      const merchantId=this.admission?this.store(row.store_id).merchant_id:null;
      if(this.admission&&(!row.finalized||!listing?.active||listing.metadataHash!==row.metadata_hash||Number(listing.revision)!==row.listing_revision||!this.admission.approved(merchantId,row.canonical_listing_id,listing)))return [];
      const variants=halted?[]:this.db.all('SELECT v.variant_id,v.variant_sku,v.option_json,v.canonical_listing_id,c.payload,c.finalized FROM product_variants v JOIN catalogue_projection c ON c.listing_id=v.canonical_listing_id WHERE v.product_id=? AND c.finalized=1 ORDER BY v.variant_sku LIMIT 100',row.product_id).flatMap(v=>{
        const projected=JSON.parse(v.payload);if(this.admission&&!this.admission.approved(merchantId,v.canonical_listing_id,projected))return [];return projected.active!==false&&projected.metadataHash===row.metadata_hash&&Number(projected.revision)>0?[{variant_id:v.variant_id,sku:v.variant_sku,options:JSON.parse(v.option_json),listingId:v.canonical_listing_id,revision:Number(projected.revision),listing:projected}]:[];
      });
      return {...publicData,media:JSON.parse(row.media_manifest),variants,listing:listing&&row.finalized===1&&listing.active!==false&&listing.metadataHash===row.metadata_hash&&Number(listing.revision)===row.listing_revision?listing:null,availability:'canonical_reservation_required',authoritative:false};
    });
    const page=this.page(items,offset,limit);if(this.admission)page.nextOffset=rows.length>limit?offset+limit:null;return page;
  }
  async publicSearch(filters={}) {const local=this.search(filters);const external=this.externalProjections?await this.externalProjections.search(filters.query,local.items):{status:'NOT_CONFIGURED',authority:'420Search public discovery only',authoritative:false,matchedListingIds:[]};return {...local,externalSearch:external};}
  async draft(actor,storeId) {
    const view=await this.builder(actor,storeId);
    return {...view,releases:view.permissions.includes('branding')?this.db.all('SELECT version,branding,categories,published_at FROM store_releases WHERE store_id=? ORDER BY version DESC LIMIT 50',storeId):[]};
  }
  async section(actor,storeId,section) {
    const scopes={branding:'branding',categories:'categories',products:'catalogue',media:'media'};requireThat(Object.hasOwn(scopes,section),'not_found',404);await this.access(actor,storeId,scopes[section]);
    if(section==='branding')return this.db.get('SELECT * FROM store_branding WHERE store_id=?',storeId);
    if(section==='media')return {items:this.db.all('SELECT object_id,content_hash,content_type FROM media WHERE store_id=? ORDER BY object_id',storeId)};
    const table=section==='categories'?'store_categories':'products';return {items:this.db.all(`SELECT * FROM ${table} WHERE store_id=?`,storeId)};
  }
  async privateMedia(actor,storeId,mediaId) {
    await this.access(actor,storeId,'media');const row=this.db.get('SELECT content,content_type FROM media WHERE store_id=? AND object_id=?',storeId,objectID(mediaId));requireThat(row,'not_found',404);
    return {objectId:mediaId,contentType:row.content_type,dataBase64:Buffer.from(row.content).toString('base64')};
  }
  cart(actor,input) {
    keys(input,['id','version','storeId','lines','clientId']); actor=wallet(actor); const store=this.store(input.storeId); requireThat(store.status==='published','store_unpublished');
    requireThat(Array.isArray(input.lines)&&input.lines.length>0&&input.lines.length<=20,'cart_lines');
    const seen=new Set(); for(const line of input.lines) {keys(line,['listingId','revision','quantity']); bytes32(line.listingId); integer(line.revision,1,2**32-1); quantity(line.quantity); requireThat(!seen.has(line.listingId),'duplicate_cart_line'); seen.add(line.listingId); requireThat(this.db.get("SELECT 1 FROM products WHERE store_id=? AND canonical_listing_id=? AND listing_revision=? AND publish_state='published' UNION SELECT 1 FROM product_variants v JOIN products p ON p.product_id=v.product_id WHERE p.store_id=? AND v.canonical_listing_id=? AND p.publish_state='published'",input.storeId,line.listingId,line.revision,input.storeId,line.listingId),'cart_tenant'); }
    requireThat(!(input.id&&input.clientId),'cart_identity');
    const cartId=input.id?objectID(input.id):input.clientId?hash(JSON.stringify([actor,this.chainId,objectID(input.clientId)])):id();
    return this.mutate(actor,input.storeId,'cart',cartId,() => {
      if(input.id) { version(input.version); requireThat(this.db.run('UPDATE cart_sessions SET expires_at=?,version=version+1 WHERE cart_id=? AND customer_scope=? AND store_id=? AND version=? AND expires_at>?',this.now()+1800000,cartId,actor,input.storeId,input.version,this.now()).changes===1,'cart_conflict',409); this.db.run('DELETE FROM cart_lines WHERE cart_id=?',cartId); }
      else { const prior=this.db.get('SELECT * FROM cart_sessions WHERE cart_id=?',cartId);if(prior){requireThat(prior.customer_scope===actor&&prior.store_id===input.storeId&&prior.expires_at>this.now(),'cart_conflict',409);const current=this.cartView(prior);requireThat(JSON.stringify(current.lines)===JSON.stringify(input.lines.map(({listingId,revision,quantity})=>({listingId,revision,quantity})).sort((a,b)=>a.listingId.localeCompare(b.listingId))),'cart_conflict',409);return current;} requireThat(this.db.get('SELECT COUNT(*) AS n FROM cart_sessions WHERE customer_scope=? AND expires_at>?',actor,this.now()).n<20,'cart_quota',429); this.db.run('INSERT INTO cart_sessions VALUES(?,?,?,?,1)',cartId,actor,input.storeId,this.now()+1800000); }
      for(const line of input.lines)this.db.run('INSERT INTO cart_lines VALUES(?,?,?,?)',cartId,line.listingId,line.revision,line.quantity);
      return {...this.db.get('SELECT * FROM cart_sessions WHERE cart_id=?',cartId),lines:input.lines,reserved:false};
    });
  }
  ownCart(actor,cartId) { const cart=this.db.get('SELECT * FROM cart_sessions WHERE cart_id=? AND customer_scope=? AND expires_at>?',objectID(cartId),wallet(actor),this.now()); requireThat(cart,'cart_unavailable',404); return cart; }
  cartView(cart) {const lines=this.db.all('SELECT * FROM cart_lines WHERE cart_id=? ORDER BY listing_id',cart.cart_id);const requestHash=hash(JSON.stringify({cartVersion:cart.version,lines}));const prepared=Boolean(this.db.get('SELECT 1 FROM checkout_attempts WHERE cart_id=? AND customer_scope=? AND network_id=? AND request_hash=?',cart.cart_id,cart.customer_scope,this.chainId,requestHash));return {...cart,lines:lines.map(l=>({listingId:l.listing_id,revision:l.requested_revision,quantity:l.quantity})),prepared,reserved:false};}
  customerCarts(actor) {actor=wallet(actor);return {items:this.db.all("SELECT c.* FROM cart_sessions c JOIN stores s ON s.store_id=c.store_id WHERE c.customer_scope=? AND c.expires_at>? AND s.status='published' ORDER BY c.rowid DESC LIMIT 20",actor,this.now()).map(c=>this.cartView(c)),authoritative:false};}
  customerCart(actor,cartId) {return this.cartView(this.ownCart(actor,cartId));}
  customerOrders(actor,{offset=0,limit=20}={}) {
    actor=wallet(actor);integer(offset,0,100000);integer(limit,1,50);
    const rows=this.db.all('SELECT attempt_id,order_id,expires_at,cart_id FROM checkout_attempts WHERE customer_scope=? AND network_id=? ORDER BY rowid DESC LIMIT ? OFFSET ?',actor,this.chainId,limit+1,offset);
    return {items:rows.slice(0,limit).map(r=>({attemptId:r.attempt_id,orderId:r.order_id,expiresAt:r.expires_at,cartId:r.cart_id})),nextOffset:rows.length>limit?offset+limit:null,authoritative:false};
  }
  async prepare(actor,input) {
    keys(input,['cartId','cartVersion','idempotencyKey']); actor=wallet(actor); version(input.cartVersion); requireThat(typeof input.idempotencyKey==='string'&&/^[a-zA-Z0-9_-]{16,100}$/.test(input.idempotencyKey),'idempotency_key');
    const cart=this.ownCart(actor,input.cartId),store=this.store(cart.store_id); requireThat(cart.version===input.cartVersion&&store.status==='published','cart_conflict',409);
    const source=await this.source(),merchant=await source.merchant(store.merchant_id); requireThat(merchant.active,'inactive_merchant',403);
    const lines=this.db.all('SELECT * FROM cart_lines WHERE cart_id=? ORDER BY listing_id',cart.cart_id);
    // Each Market order binds one listing. Multi-line cart orchestration is an
    // explicit list of separately authorized orders, never a synthetic order.
    const requestHash=hash(JSON.stringify({cartVersion:cart.version,lines}));
    const previous=()=>this.db.all('SELECT * FROM checkout_attempts WHERE customer_scope=? AND merchant_id=? AND network_id=? AND substr(idempotency_key,1,?)=?',actor,store.merchant_id,this.chainId,input.idempotencyKey.length+1,input.idempotencyKey+':');
    const sameCart=()=>this.db.all('SELECT * FROM checkout_attempts WHERE cart_id=? AND customer_scope=? AND network_id=? AND request_hash=? ORDER BY listing_id',cart.cart_id,actor,this.chainId,requestHash);
    const old=previous();
    if(old.length) requireThat(old.length===lines.length&&old.every(a=>a.cart_id===cart.cart_id&&a.request_hash===requestHash&&a.expires_at>this.now()),'idempotency_conflict',409);
    const attempts=[];
    for(const line of lines) {
      const listing=await source.listing(line.listing_id);
      const published=this.db.get("SELECT metadata_hash FROM products WHERE store_id=? AND canonical_listing_id=? AND listing_revision=? AND publish_state='published' UNION SELECT p.metadata_hash FROM product_variants v JOIN products p ON p.product_id=v.product_id WHERE p.store_id=? AND v.canonical_listing_id=? AND p.publish_state='published'",store.store_id,line.listing_id,line.requested_revision,store.store_id,line.listing_id);
      requireThat(published&&listing&&listing.metadataHash===published.metadata_hash&&listing.active&&Number(listing.revision)===line.requested_revision&&wallet(listing.seller)===wallet(merchant.controller)&&listing.saleMechanism===fixedPrice&&listing.policyActive&&listing.adapterActive&&listing.reporterActive&&(listing.expiresAt==='0'||BigInt(listing.expiresAt)>BigInt(Math.floor(this.now()/1000)))&&BigInt(listing.available)>=BigInt(line.quantity)&&BigInt(listing.unitPrice)>0n,'listing_unavailable',409);
      await this.admit(source,store.merchant_id,merchant,line.listing_id,listing,'PREPARE_ORDER');
      const total=BigInt(listing.unitPrice)*BigInt(line.quantity); requireThat(total<2n**256n,'amount_overflow');
      attempts.push({attempt_id:id(),cart_id:cart.cart_id,customer_scope:actor,merchant_id:store.merchant_id,network_id:this.chainId,order_id:'0x'+id(),listing_id:line.listing_id,listing_revision:line.requested_revision,quantity:line.quantity,seller:wallet(listing.seller),asset:wallet(listing.quoteAsset),total:total.toString(),payment_id:null,quote_id:null,idempotency_key:input.idempotencyKey+':'+line.listing_id,request_hash:requestHash,state:'ORDER_SIGNATURE_REQUIRED',expires_at:this.now()+120000});
    }
    const keyed=old.length?old:previous();
    if(keyed.length)requireThat(keyed.every(a=>a.cart_id===cart.cart_id&&a.request_hash===requestHash),'idempotency_conflict',409);
    const reused=keyed.length?keyed:sameCart();
    if(reused.length) { requireThat(reused.length===lines.length&&reused.every(a=>a.request_hash===requestHash&&a.expires_at>this.now()),'idempotency_conflict',409);for(const a of reused)requireThat(Number((await source.order(a.order_id)).status)===0,'checkout_already_started',409);return {attempts:reused.map(a=>this.orderPlan(source,a)),paid:false}; }
    this.mutate(actor,store.store_id,'checkout_prepare',cart.cart_id,()=>{
      requireThat(!sameCart().length,'cart_conflict',409);
      requireThat(this.db.get('SELECT version FROM cart_sessions WHERE cart_id=?',cart.cart_id).version===cart.version,'cart_conflict',409);
      for(const a of attempts) this.db.run('INSERT INTO checkout_attempts VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)',...Object.values(a));
    });
    return {attempts:attempts.map(a=>this.orderPlan(source,a)),paid:false};
  }
  orderPlan(source,a) { return {attemptId:a.attempt_id,orderId:a.order_id,buyer:a.customer_scope,state:'ORDER_SIGNATURE_REQUIRED',expiresAt:a.expires_at,paymentAllowed:false,reserved:false,intent:source.intent('createOrder',[a.order_id,a.listing_id,a.listing_revision,a.quantity,a.asset,a.total])}; }
  async resumeCustomerOrder(actor,attemptId) {
    actor=wallet(actor);const a=this.db.get('SELECT a.*,c.store_id FROM checkout_attempts a JOIN cart_sessions c ON c.cart_id=a.cart_id WHERE a.attempt_id=? AND a.customer_scope=? AND a.network_id=?',objectID(attemptId),actor,this.chainId);
    requireThat(a,'not_found',404);
    const source=await this.source(),order=await source.order(a.order_id);
    requireThat(Number(order.status)===0,'order_already_exists',409);
    const store=this.store(a.store_id),merchant=await source.merchant(a.merchant_id),listing=await source.listing(a.listing_id);
    const published=this.db.get("SELECT metadata_hash FROM products WHERE store_id=? AND canonical_listing_id=? AND listing_revision=? AND publish_state='published' UNION SELECT p.metadata_hash FROM product_variants v JOIN products p ON p.product_id=v.product_id WHERE p.store_id=? AND v.canonical_listing_id=? AND p.publish_state='published'",a.store_id,a.listing_id,a.listing_revision,a.store_id,a.listing_id);
    requireThat(store.status==='published'&&merchant.active&&published&&listing&&listing.active&&listing.metadataHash===published.metadata_hash&&Number(listing.revision)===a.listing_revision&&wallet(listing.seller)===a.seller&&wallet(merchant.controller)===a.seller&&wallet(listing.quoteAsset)===a.asset&&listing.saleMechanism===fixedPrice&&listing.policyActive&&listing.adapterActive&&listing.reporterActive&&(listing.expiresAt==='0'||BigInt(listing.expiresAt)>BigInt(Math.floor(this.now()/1000)))&&BigInt(listing.available)>=BigInt(a.quantity)&&BigInt(listing.unitPrice)*BigInt(a.quantity)===BigInt(a.total),'listing_unavailable',409);
    await this.admit(source,a.merchant_id,merchant,a.listing_id,listing,'RESUME_ORDER');
    const expiresAt=this.now()+120000;
    this.mutate(actor,a.store_id,'checkout_resume',a.attempt_id,()=>this.db.run('UPDATE checkout_attempts SET expires_at=? WHERE attempt_id=?',expiresAt,a.attempt_id));
    return this.orderPlan(source,{...a,expires_at:expiresAt});
  }
  async customerOrderAction(actor,attemptId,action) {
    actor=wallet(actor);const a=this.db.get('SELECT * FROM checkout_attempts WHERE attempt_id=? AND customer_scope=? AND network_id=?',objectID(attemptId),actor,this.chainId);
    requireThat(a,'not_found',404);
    requireThat(['cancelOrder','completeOrder'].includes(action),'invalid_order_action');
    const source=await this.source(),status=await this.status(actor,attemptId,source);
    requireThat(action==='cancelOrder'?['MERCHANT_INVOICE_PENDING','PAYMENT_SIGNATURE_REQUIRED'].includes(status.state)&&!status.paymentId:status.state==='FULFILLED'&&status.paid===true&&status.refundAuthorizedBaseUnits==='0','order_action_ineligible',409);
    return this.plan(source,'OrderRegistry420',action,[a.order_id],{attemptId,orderId:a.order_id,buyer:actor,action});
  }
  async status(actor,attemptId,pinnedSource=null) {
    actor=wallet(actor); const a=this.db.get('SELECT * FROM checkout_attempts WHERE attempt_id=?',objectID(attemptId)); requireThat(a,'not_found',404);
    const source=pinnedSource??await this.source(),merchant=await source.merchant(a.merchant_id); requireThat(actor===a.customer_scope||actor===wallet(merchant.controller)&&merchant.active,'forbidden',403);
    const order=await source.order(a.order_id);
    if(Number(order.status)===0) return {attemptId,orderId:a.order_id,buyer:a.customer_scope,seller:a.seller,asset:a.asset,total:a.total,expiresAt:a.expires_at,state:'ORDER_SIGNATURE_REQUIRED',paymentAllowed:false,paid:false,reserved:false,refundedBaseUnits:'0',refundAuthorizedBaseUnits:'0',provenance:{chainId:this.chainId,blockHash:source.blockHash,blockNumber:source.blockNumber,finalized:true}};
    requireThat(order.listingId===a.listing_id&&Number(order.listingRevision)===a.listing_revision&&wallet(order.buyer)===a.customer_scope&&wallet(order.seller)===a.seller&&order.quantity===a.quantity&&wallet(order.paymentAsset)===a.asset&&order.totalAmount===a.total,'order_correlation',503);
    let paid=false,invoiceId=null,receiptHash=null,paymentId=null,recoveryIntent=null,financial=null,refundedBaseUnits='0',refundAuthorizedBaseUnits='0',state=orderStates[Number(order.status)]; requireThat(state,'unknown_order_state',503);
    if(state==='CREATED') {
      invoiceId=await source.invoiceId(a.order_id); const invoice=await source.invoice(invoiceId);
      const guarded=await source.guardedOrder(a.order_id,invoiceId,order);
      const paidInvoice=await source.invoicePaid(invoiceId);
      const checkout=await source.checkoutPayment(invoiceId);
      const zero='0x'+'0'.repeat(64);
      const valid=guarded&&invoice.active&&invoice.merchantId===a.merchant_id&&wallet(invoice.merchant)===a.seller&&invoice.amount===a.total&&invoice.currency==='0x343230'&&Number(invoice.mode)===0&&Number(invoice.acceptance)>=1&&!invoice.partialPayments;
      if(checkout!==zero){
        const payment=await source.payment(checkout);
        requireThat(valid&&paidInvoice.amount===a.total&&paidInvoice.closed&&payment.invoiceId===invoiceId&&wallet(payment.payer)===a.customer_scope&&wallet(payment.merchant)===a.seller&&wallet(payment.settlementAsset)===a.asset&&payment.settlementAmount===a.total&&payment.receiptHash!==zero&&[5,6,7].includes(Number(payment.status)),'checkout_payment_correlation',503);
        paymentId=checkout;receiptHash=payment.receiptHash;
        refundAuthorizedBaseUnits=String(payment.refundedAmount);
        refundedBaseUnits=refundAuthorizedBaseUnits==='0'?'0':source.deliveredRefund?await source.deliveredRefund(paymentId):null;
        financial=refundAccounting(payment,refundedBaseUnits);
        state=Number(payment.status)===6?'REFUND_REPORT_PENDING':'PAYMENT_REPORT_PENDING';
        if(Number(payment.status)!==6||refundedBaseUnits===refundAuthorizedBaseUnits)recoveryIntent=source.transaction('MarketPaySettlementAdapter420','reconcilePayment',[a.order_id]);
      }else {
        requireThat(paidInvoice.amount==='0','checkout_payment_missing',503);
        const expires=valid&&BigInt(invoice.expiresAt)>BigInt(Math.floor(this.now()/1000));
        state=valid&&expires&&!paidInvoice.closed&&source.checkoutGraph?'PAYMENT_SIGNATURE_REQUIRED':'MERCHANT_INVOICE_PENDING';
      }
    } else if(['PAID','FULFILLED','COMPLETED','DISPUTED','REFUNDED'].includes(state)) {
      const payment=await source.payment(bytes32(order.paymentRef)); paymentId=order.paymentRef; receiptHash=payment.receiptHash; invoiceId=await source.invoiceId(a.order_id);
      const invoice=await source.invoice(invoiceId),paidInvoice=await source.invoicePaid(invoiceId),bound=await source.boundPayment(a.order_id),checkout=await source.checkoutPayment(invoiceId);
      requireThat(checkout===bound&&bound===order.paymentRef&&await source.guardedOrder(a.order_id,invoiceId,order)&&payment.invoiceId===invoiceId&&wallet(payment.payer)===a.customer_scope&&wallet(payment.merchant)===a.seller&&wallet(payment.settlementAsset)===a.asset&&payment.settlementAmount===a.total&&payment.receiptHash!== '0x'+'0'.repeat(64)&&invoice.active&&invoice.merchantId===a.merchant_id&&wallet(invoice.merchant)===a.seller&&invoice.amount===a.total&&invoice.currency==='0x343230'&&Number(invoice.mode)===0&&Number(invoice.acceptance)>=1&&!invoice.partialPayments&&paidInvoice.amount===a.total&&paidInvoice.closed,'payment_correlation',503);
      const status=Number(payment.status);
      requireThat(state==='REFUNDED'?status===6&&BigInt(payment.refundedAmount)===BigInt(payment.settlementAmount)+BigInt(payment.tipAmount):[5,6,7].includes(status),'payment_finality',503);
      if(status===6&&state!=='REFUNDED'&&state!=='COMPLETED')state='REFUND_REPORT_PENDING';
      refundAuthorizedBaseUnits=String(payment.refundedAmount);
      requireThat(/^[0-9]+$/.test(refundAuthorizedBaseUnits) &&
        BigInt(refundAuthorizedBaseUnits)<=BigInt(payment.settlementAmount)+BigInt(payment.tipAmount),'refund_accounting_mismatch',503);
      refundedBaseUnits=refundAuthorizedBaseUnits==='0'?'0':source.deliveredRefund?await source.deliveredRefund(paymentId):null;
        financial=refundAccounting(payment,refundedBaseUnits);
      requireThat(refundedBaseUnits===null || (/^[0-9]+$/.test(refundedBaseUnits) &&
        BigInt(refundedBaseUnits)<=BigInt(refundAuthorizedBaseUnits)), 'refund_delivery_mismatch',503);
      if(state==='REFUNDED') requireThat(refundedBaseUnits===refundAuthorizedBaseUnits &&
        source.marketRefundReported && await source.marketRefundReported(a.order_id), 'refund_delivery_unverified',503);
      if(state==='REFUND_REPORT_PENDING'&&refundedBaseUnits===refundAuthorizedBaseUnits)recoveryIntent=source.transaction('MarketPaySettlementAdapter420','reconcilePayment',[a.order_id]);
      // A delivered refund never becomes a new Market payment; partial refund keeps stock reserved.
      paid=state!=='REFUNDED'&&state!=='REFUND_REPORT_PENDING'&&status!==6;
    }
    this.db.run('UPDATE checkout_attempts SET state=?,payment_id=?,quote_id=? WHERE attempt_id=?',state,paymentId,null,attemptId);
    let paymentAllowed=state==='PAYMENT_SIGNATURE_REQUIRED',admissionStatus='NOT_REQUIRED_FOR_EXISTING_ORDER_READ';
    if(paymentAllowed&&this.admission){try{const listing=await source.listing(a.listing_id);requireThat(Number(listing?.revision)===a.listing_revision&&BigInt(listing.unitPrice)*BigInt(a.quantity)===BigInt(a.total),'listing_admission_changed',409);await this.admit(source,a.merchant_id,merchant,a.listing_id,listing,'PAYMENT_REVIEW');admissionStatus='REVIEWED_SYNTHETIC';}catch{paymentAllowed=false;admissionStatus='BLOCKED_BY_ADMISSION';}}
    return {attemptId,orderId:a.order_id,expiresAt:a.expires_at,fulfillmentHash:order.fulfillmentHash??null,merchantId:a.merchant_id,seller:a.seller,buyer:a.customer_scope,asset:a.asset,total:a.total,state,paid,reserved:['CREATED','PAYMENT_SIGNATURE_REQUIRED','MERCHANT_INVOICE_PENDING','PAYMENT_REPORT_PENDING','REFUND_REPORT_PENDING','PAID','FULFILLED','DISPUTED'].includes(state),invoiceId,paymentId,receiptHash,recoveryIntent,refundedBaseUnits,refundAuthorizedBaseUnits,...(financial??{paymentPrincipalBaseUnits:'0',tipBaseUnits:'0',grossPaidBaseUnits:'0',refundUndeliveredBaseUnits:'0',refundRemainingBaseUnits:'0',refundDeliveryState:'NONE'}),paymentAllowed,admissionStatus,provenance:{chainId:this.chainId,blockHash:source.blockHash,blockNumber:source.blockNumber,finalized:true}};
  }
  // COM-6: projections only. Canonical Pay/Market remain financial authorities.
  async merchantOperations(actor,storeId,{offset=0,limit=25,snapshot=null}={}) {
    integer(offset,0,Number.MAX_SAFE_INTEGER);integer(limit,1,100);
    const {store,source,merchant}=await this.access(actor,storeId,'publish');
    requireThat(wallet(merchant.controller)===wallet(actor),'forbidden',403);
    const expectedHash=source.blockHash,expectedNumber=source.blockNumber;
    const where='FROM checkout_attempts a JOIN cart_sessions c ON c.cart_id=a.cart_id WHERE c.store_id=? AND a.network_id=?';
    const dataset=()=>this.db.get('SELECT COUNT(*) AS count,COALESCE(MAX(a.rowid),0) AS last '+where,storeId,this.chainId);
    const {count,last}=dataset(),token=hash(JSON.stringify([this.chainId,storeId,expectedHash,expectedNumber,count,last]));
    if(snapshot!==null){objectID(snapshot);requireThat(snapshot===token,'merchant_snapshot_changed',409);}
    const rows=this.db.all('SELECT a.attempt_id,a.order_id,a.listing_id,a.listing_revision,a.quantity,a.asset,a.total,a.expires_at '+where+' ORDER BY a.attempt_id LIMIT ? OFFSET ?',storeId,this.chainId,limit,offset);
    const items=[];
    for(const row of rows){
      const status=await this.status(actor,row.attempt_id,source);
      requireThat(status.provenance.blockHash===expectedHash&&status.provenance.blockNumber===expectedNumber,'analytics_snapshot_changed',503);
      items.push({...row,...status,canonical:true,merchantId:store.merchant_id});
    }
    requireThat(source.blockHash===expectedHash&&source.blockNumber===expectedNumber,'analytics_snapshot_changed',503);
    const after=dataset();requireThat(after.count===count&&after.last===last,'merchant_snapshot_changed',409);
    return {items,offset,limit,snapshot:token,totalCount:count,nextOffset:offset+rows.length<count?offset+rows.length:null,source:'finalized_market_pay',provenance:{chainId:this.chainId,blockHash:source.blockHash,blockNumber:source.blockNumber,finalized:true}};
  }
  async merchantOrderAction(actor,storeId,attemptId,input) {
    keys(input,['action','expiresInSeconds','refundWindowSeconds','fulfillmentHash']);
    actor=wallet(actor);
    const {store,source,merchant}=await this.access(actor,storeId,'publish');
    const row=this.db.get('SELECT a.* FROM checkout_attempts a JOIN cart_sessions c ON c.cart_id=a.cart_id WHERE c.store_id=? AND a.attempt_id=? AND a.network_id=?',storeId,objectID(attemptId),this.chainId);
    requireThat(row,'not_found',404);
    requireThat(wallet(merchant.controller)===actor&&row.seller===actor,'order_seller_mismatch',403);
    const action=input.action;
    requireThat(['createMerchantInvoice','recordFulfillment','cancelOrder'].includes(action),'invalid_order_action');
    const status=await this.status(actor,attemptId,source);
    const order=await source.order(row.order_id);
    requireThat(Number(order.status)!==0&&wallet(order.seller)===actor,'order_action_ineligible',409);
    const details={attemptId,orderId:row.order_id,merchantId:store.merchant_id,seller:actor,buyer:row.customer_scope,asset:row.asset,total:row.total,action};
    if(action==='createMerchantInvoice'){
      keys(input,['action','expiresInSeconds','refundWindowSeconds']);
      integer(input.expiresInSeconds,3600,7*86400);integer(input.refundWindowSeconds,0,90*86400);
      requireThat(status.state==='MERCHANT_INVOICE_PENDING'&&Number(order.status)===1&&row.asset===zeroAddress&&source.checkoutGraph&&source.nativeAcceptedAssetsHash,'invoice_not_eligible',409);
      if(this.admission){const listing=await source.listing(row.listing_id);requireThat(Number(listing?.revision)===row.listing_revision&&BigInt(listing.unitPrice)*BigInt(row.quantity)===BigInt(row.total),'listing_admission_changed',409);await this.admit(source,store.merchant_id,merchant,row.listing_id,listing,'ISSUE_INVOICE');}
      const invoiceId=bytes32(await source.invoiceId(row.order_id)),invoice=await source.invoice(invoiceId),paid=await source.invoicePaid(invoiceId);
      requireThat(await source.guardedOrder(row.order_id,invoiceId,order)&&!invoice.active&&(!invoice.merchant||wallet(invoice.merchant)===zeroAddress)&&paid.amount==='0'&&!paid.closed&&await source.checkoutPayment(invoiceId)==='0x'+'0'.repeat(64),'invoice_not_eligible',409);
      const assetsHash=bytes32(await source.nativeAcceptedAssetsHash()),zero='0x'+'0'.repeat(64);
      const expiry=Math.max(Math.floor(this.now()/1000),source.blockTimestamp)+input.expiresInSeconds;
      const terms=[store.merchant_id,actor,zero,'0x343230',row.total,expiry,expiry+input.refundWindowSeconds,0,1,false,0,assetsHash,zero,zero,true];
      return this.plan(source,'InvoiceRegistry420',action,[invoiceId,terms],{...details,invoiceId,invoiceExpiresAt:expiry,refundUntil:expiry+input.refundWindowSeconds});
    }
    if(action==='recordFulfillment'){
      keys(input,['action','fulfillmentHash']);const commitment=bytes32(input.fulfillmentHash);
      requireThat(status.state==='PAID'&&status.paid===true&&status.refundAuthorizedBaseUnits==='0'&&Number(order.status)===2,'order_action_ineligible',409);
      return this.plan(source,'OrderRegistry420',action,[row.order_id,commitment],{...details,fulfillmentHash:commitment});
    }
    keys(input,['action']);
    requireThat(Number(order.status)===1&&['MERCHANT_INVOICE_PENDING','PAYMENT_SIGNATURE_REQUIRED'].includes(status.state)&&!status.paymentId,'order_action_ineligible',409);
    const invoiceId=bytes32(await source.invoiceId(row.order_id));
    requireThat(await source.guardedOrder(row.order_id,invoiceId,order)&&await source.checkoutPayment(invoiceId)==='0x'+'0'.repeat(64),'order_action_ineligible',409);
    return this.plan(source,'OrderRegistry420',action,[row.order_id],details);
  }
  async merchantOrderDelivery(actor,storeId,attemptId) {
    await this.access(actor,storeId,'delivery');
    const row=this.db.get('SELECT 1 FROM checkout_attempts a JOIN cart_sessions c ON c.cart_id=a.cart_id WHERE c.store_id=? AND a.attempt_id=? AND a.network_id=?',storeId,objectID(attemptId),this.chainId);
    requireThat(row,'not_found',404);
    return this.readDelivery(actor,attemptId);
  }
  async merchantAnalytics(actor,storeId,{offset=0,limit=100,snapshot=null}={}) {
    // Page-local ledger reconciled against finalized Market/Pay, with explicit
    // partial coverage. Never publish a paginated result as all-time revenue.
    integer(offset,0,Number.MAX_SAFE_INTEGER);integer(limit,1,100);
    const page=await this.merchantOperations(actor,storeId,{offset,limit,snapshot});
    const totals={orders:0,paid:0,refunded:0,awaitingPayment:0,unknownRefundDelivery:0};
    const byAsset={},assetAccounting={},paymentsSeen=new Set();
    for(const order of page.items) {
      requireThat(order.provenance.blockHash===page.provenance.blockHash&&order.provenance.blockNumber===page.provenance.blockNumber&&order.provenance.finalized,'analytics_snapshot_changed',503);
      totals.orders++;
      if(!byAsset[order.asset])byAsset[order.asset]={paidBaseUnits:'0',refundedBaseUnits:'0',netBaseUnits:'0'};
      const amounts=byAsset[order.asset];
      const accounting=assetAccounting[order.asset]??={principalBaseUnits:'0',tipBaseUnits:'0',grossBaseUnits:'0',refundAuthorizedBaseUnits:'0',refundDeliveredBaseUnits:'0',refundUndeliveredBaseUnits:'0',netDeliveredBaseUnits:'0',unknownRefundOrders:0};
      const gross=BigInt(order.grossPaidBaseUnits??'0');
      if(order.paymentId&&gross>0n){
        requireThat(!paymentsSeen.has(order.paymentId),'duplicate_payment_accounting',503);paymentsSeen.add(order.paymentId);
        const principal=BigInt(order.paymentPrincipalBaseUnits),tip=BigInt(order.tipBaseUnits),authorized=BigInt(order.refundAuthorizedBaseUnits);
        requireThat(principal>0n&&tip>=0n&&principal+tip===gross&&authorized>=0n&&authorized<=gross,'refund_accounting_mismatch',503);
        for(const [key,value] of [['principalBaseUnits',principal],['tipBaseUnits',tip],['grossBaseUnits',gross],['refundAuthorizedBaseUnits',authorized]])accounting[key]=(BigInt(accounting[key])+value).toString();
        if(order.refundedBaseUnits===null){accounting.unknownRefundOrders++;accounting.refundDeliveredBaseUnits=null;accounting.refundUndeliveredBaseUnits=null;accounting.netDeliveredBaseUnits=null;}
        else if(accounting.refundDeliveredBaseUnits!==null){const delivered=BigInt(order.refundedBaseUnits);requireThat(delivered>=0n&&delivered<=authorized,'refund_delivery_mismatch',503);accounting.refundDeliveredBaseUnits=(BigInt(accounting.refundDeliveredBaseUnits)+delivered).toString();accounting.refundUndeliveredBaseUnits=(BigInt(accounting.refundAuthorizedBaseUnits)-BigInt(accounting.refundDeliveredBaseUnits)).toString();accounting.netDeliveredBaseUnits=(BigInt(accounting.grossBaseUnits)-BigInt(accounting.refundDeliveredBaseUnits)).toString();}
        if(order.paid===true)totals.paid++;
        amounts.paidBaseUnits=(BigInt(amounts.paidBaseUnits)+gross).toString();
        if(order.refundedBaseUnits===null){
          totals.unknownRefundDelivery++;
          amounts.refundedBaseUnits=null;amounts.netBaseUnits=null;
        }else{
          const refunded=BigInt(order.refundedBaseUnits);
          requireThat(refunded>=0n&&refunded<=gross,'refund_accounting_mismatch',503);
          if(refunded>0n)totals.refunded++;
          if(amounts.refundedBaseUnits!==null){
            amounts.refundedBaseUnits=(BigInt(amounts.refundedBaseUnits)+refunded).toString();
            amounts.netBaseUnits=(BigInt(amounts.paidBaseUnits)-BigInt(amounts.refundedBaseUnits)).toString();
          }
        }
      }
      if(['CREATED','PAYMENT_SIGNATURE_REQUIRED','MERCHANT_INVOICE_PENDING','PAYMENT_REPORT_PENDING','REFUND_REPORT_PENDING'].includes(order.state))totals.awaitingPayment++;
    }
    // Count can change between pages; callers must not combine pages without
    // independently pinning/reconciling finality and local dataset generation.
    return {totals,byAsset,assetAccounting,snapshot:page.snapshot,partial:offset>0||page.nextOffset!==null,totalCount:page.totalCount,nextOffset:page.nextOffset,offset,limit,scope:'finalized_checkout_page_only',assetBreakdownRequired:true,financialAuthority:'Pay/Market',provenance:page.provenance};
  }
  async merchantRemedy(actor,storeId,attemptId,kind,request={}) {
    requireThat(['refund','dispute'].includes(kind),'invalid_remedy');
    const {store,merchant,source}=await this.access(actor,storeId,'publish');
    requireThat(wallet(merchant.controller)===wallet(actor),'forbidden',403);
    const row=this.db.get('SELECT a.* FROM checkout_attempts a JOIN cart_sessions c ON c.cart_id=a.cart_id WHERE c.store_id=? AND a.attempt_id=?',storeId,objectID(attemptId));
    requireThat(row,'not_found',404);
    // Dispute initiation is governed by Market order identity/state, not by Pay's finalized invoice reader.
    // Avoid requiring unrelated Pay settlement proof before a Market-only eligibility decision.
    const status=kind==='refund'?await this.status(actor,attemptId,source):{paymentId:null};
    let proposal=null;
    if(kind==='refund') {
      proposal=await this.prepareRefundRequest(actor,storeId,attemptId,row,source,status,request);
    }
    else {
      const order=await source.order(bytes32(row.order_id));
      requireThat(wallet(order.seller)===wallet(actor),'dispute_party_mismatch',403);
      proposal=this.prepareDispute(actor,storeId,row,order,source,request);
    }
    // Governance / Arbitration alone authorizes effects. No fabricated signed transaction.
    return {kind,orderId:row.order_id,merchantId:store.merchant_id,amount:proposal?.amount??row.total,asset:row.asset,paymentId:status.paymentId??null,proposal,status:'CANONICAL_AUTHORITY_ACTION_REQUIRED',executed:false,refunded:false,disputed:false,authority:kind==='refund'?'Pay.RefundManager420':'Market.OrderRegistry420 / 420Arbitration',provenance:{chainId:this.chainId,blockHash:source.blockHash,blockNumber:source.blockNumber,finalized:true}};
  }
  async prepareRefundRequest(actor,storeId,attemptId,row,source,status,request,governed=null) {
    let proposal;
      requireThat(status.paymentId&&status.receiptHash,'refund_not_authorized',409);
      keys(request,['amount','reasonHash']);bytes32(request.reasonHash);
      requireThat(typeof request.amount==='string'&&/^[1-9][0-9]{0,77}$/.test(request.amount)&&BigInt(request.amount)<2n**256n,'refund_amount_invalid');
      const payment=await source.payment(bytes32(status.paymentId));
      requireThat(payment.receiptHash===status.receiptHash&&payment.invoiceId===status.invoiceId,'refund_payment_correlation',503);
      const existing=this.db.get('SELECT * FROM refund_requests WHERE payment_id=? AND reason_hash=? AND amount=?',status.paymentId,request.reasonHash,request.amount);
      if(existing){
        const link=this.db.get('SELECT * FROM arbitration_refund_links WHERE request_id=?',existing.request_id);
        if(governed)requireThat(link?.case_id===governed.caseId,'arbitration_refund_conflict',409);
        else requireThat(!link,'arbitration_refund_route_required',409);
        const observation=await this.observeRefund(source,existing);
        this.persistRefund(source,existing,observation);
        proposal=await this.refundPlan(source,existing,payment,status,observation);
      }else{
        requireThat([5,7].includes(Number(payment.status)),'refund_not_authorized',409);
        const terms=canonicalRefundProposal({paymentId:status.paymentId,orderId:row.order_id,payer:row.customer_scope,asset:row.asset,payment,requestedAmount:request.amount,reasonHash:request.reasonHash});
        const prior=this.db.all('SELECT r.* FROM refund_requests r LEFT JOIN refund_reconciliations o ON o.request_id=r.request_id WHERE r.payment_id=? AND COALESCE(o.funds_returned,0)=0 ORDER BY r.created_at,r.request_id LIMIT 51',status.paymentId);
        requireThat(prior.length<50,'refund_request_capacity',409);
        const observations=await Promise.all(prior.map(async r=>[r,await this.observeRefund(source,r)]));
        const recorded=this.mutate(actor,storeId,'refund_request',row.order_id,()=>{
          for(const [r,o] of observations)this.persistRefund(source,r,o);
          const duplicate=this.db.get('SELECT * FROM refund_requests WHERE payment_id=? AND reason_hash=? AND amount=?',status.paymentId,request.reasonHash,request.amount);
          if(duplicate){
            const link=this.db.get('SELECT * FROM arbitration_refund_links WHERE request_id=?',duplicate.request_id);
            if(governed)requireThat(link?.case_id===governed.caseId,'arbitration_refund_conflict',409);
            else requireThat(!link,'arbitration_refund_route_required',409);
            return duplicate;
          }
          if(governed)requireThat(!this.db.get('SELECT case_id FROM arbitration_refund_links WHERE case_id=? OR order_id=?',governed.caseId,row.order_id),'arbitration_refund_conflict',409);
          const unresolved=this.db.all('SELECT r.amount FROM refund_requests r LEFT JOIN refund_reconciliations o ON o.request_id=r.request_id WHERE r.payment_id=? AND COALESCE(o.funds_returned,0)=0',status.paymentId);
          requireThat(unresolved.length<50,'refund_request_capacity',409);
          const pending=unresolved.reduce((sum,item)=>sum+BigInt(item.amount),0n);
          // Conservative: cumulative Pay authorization cannot be assigned to a local request.
          requireThat(BigInt(terms.amount)+pending<=BigInt(terms.refundableMaximum)-BigInt(terms.previousRefunded),'refund_pending_exceeds_available',409);
          const requestId=governed?governed.refundId.slice(2):id();
          this.db.run('INSERT INTO refund_requests VALUES(?,?,?,?,?,?,?,?,?,?,?,?)',requestId,storeId,attemptId,status.paymentId,row.order_id,terms.amount,terms.settlementAsset,terms.recipient,request.reasonHash,terms.previousRefunded,'PENDING_GOVERNANCE',this.now());
          if(governed)this.db.run('INSERT INTO arbitration_refund_links(case_id,round,order_id,request_id,ruling_hash,remedy_commitment) VALUES(?,?,?,?,?,?)',governed.caseId,governed.round,row.order_id,requestId,governed.rulingHash,governed.commitment);
          return this.db.get('SELECT * FROM refund_requests WHERE request_id=?',requestId);
        });
        proposal={...terms,...await this.refundPlan(source,recorded,payment,status,null)};
      }
    return proposal;
  }
  // Both original Market parties may use their own signed checkout route; a
  // merchant controller must also be the original seller, not merely a delegate.
  async buyerDisputeContext(actor,attemptId) {
    actor=wallet(actor);
    const attempt=this.db.get('SELECT a.*,c.store_id FROM checkout_attempts a JOIN cart_sessions c ON c.cart_id=a.cart_id WHERE a.attempt_id=?',objectID(attemptId));
    requireThat(attempt&&attempt.customer_scope===actor,'forbidden',403);
    const source=await this.source(),order=await source.order(bytes32(attempt.order_id));
    this.assertDisputeOrder(attempt,order);
    return {actor,attempt,source,order,storeId:attempt.store_id};
  }
  assertDisputeOrder(attempt,order) {
    requireThat(order&&Number(order.status)>0&&order.listingId===attempt.listing_id&&Number(order.listingRevision)===attempt.listing_revision&&wallet(order.buyer)===attempt.customer_scope&&wallet(order.seller)===attempt.seller&&order.quantity===attempt.quantity&&wallet(order.paymentAsset)===attempt.asset&&order.totalAmount===attempt.total,'order_correlation',503);
  }
  otherDisputeParty(order,actor) {
    actor=wallet(actor);
    const buyer=wallet(order.buyer),seller=wallet(order.seller);
    requireThat(buyer!==seller&&(actor===buyer||actor===seller),'dispute_party_mismatch',403);
    return actor===buyer?seller:buyer;
  }
  prepareDispute(actor,storeId,attempt,order,source,request) {
    actor=wallet(actor);
    keys(request,['disputeHash']);bytes32(request.disputeHash);
    requireThat(['2','3'].includes(String(order.status)),'dispute_not_eligible',409);
    this.assertDisputeOrder(attempt,order);this.otherDisputeParty(order,actor);
    requireThat(!order.disputeHash||order.disputeHash==='0x'+'0'.repeat(64),'dispute_already_committed',409);
    const requestId=this.mutate(actor,storeId,'dispute_request',attempt.order_id,()=>{
      const existing=this.db.get('SELECT * FROM dispute_requests WHERE order_id=?',attempt.order_id);
      if(existing){
        requireThat(existing.store_id===storeId&&existing.attempt_id===attempt.attempt_id&&existing.dispute_hash===request.disputeHash&&existing.requester===actor,'dispute_conflict',409);
        return existing.request_id;
      }
      const requestId=id();
      this.db.run('INSERT INTO dispute_requests(request_id,store_id,attempt_id,order_id,dispute_hash,requester,state,created_at) VALUES(?,?,?,?,?,?,?,?)',requestId,storeId,attempt.attempt_id,attempt.order_id,request.disputeHash,actor,'AWAITING_MARKET_WALLET_SUBMISSION',this.now());
      return requestId;
    });
    return {requestId,orderId:attempt.order_id,disputeHash:request.disputeHash,requester:actor,intent:source.intent('disputeOrder',[attempt.order_id,request.disputeHash]),state:'AWAITING_MARKET_WALLET_SUBMISSION',executed:false,arbitrationCaseOpened:false};
  }
  async buyerDisputePrepare(actor,attemptId,request) {
    const c=await this.buyerDisputeContext(actor,attemptId);
    return this.prepareDispute(c.actor,c.storeId,c.attempt,c.order,c.source,request);
  }
  async arbitrationContext(actor,storeId,attemptId,buyerRoute=false) {
    if(buyerRoute)return this.buyerDisputeContext(actor,attemptId);
    const {source,merchant}=await this.access(actor,storeId,'publish');
    actor=wallet(actor);
    requireThat(wallet(merchant.controller)===actor,'forbidden',403);
    const attempt=this.db.get('SELECT a.* FROM checkout_attempts a JOIN cart_sessions c ON c.cart_id=a.cart_id WHERE c.store_id=? AND a.attempt_id=?',storeId,objectID(attemptId));
    requireThat(attempt,'not_found',404);
    const order=await source.order(bytes32(attempt.order_id));
    requireThat(wallet(order.seller)===actor,'market_dispute_not_finalized',409);
    this.assertDisputeOrder(attempt,order);
    return {actor,source,attempt,order,storeId};
  }
  validateDisputeCase(order,dispute,record) {
    const claimant=wallet(dispute.requester),respondent=this.otherDisputeParty(order,claimant);
    requireThat(record.exists===true&&wallet(record.claimant)===claimant&&wallet(record.respondent)===respondent&&record.domainId===MARKET_ARBITRATION_DOMAIN&&record.originComponentId===MARKET_ORIGIN_COMPONENT&&record.originObjectId===dispute.order_id&&record.claimHash===dispute.dispute_hash&&record.requestedRemedyHash===dispute.arbitration_remedy_hash,'arbitration_case_mismatch',503);
    return {claimant,respondent};
  }
  async merchantArbitrationPrepare(actor,storeId,attemptId,request={},buyerRoute=false) {
    keys(request,['remedyHash']);bytes32(request.remedyHash);
    const c=await this.arbitrationContext(actor,storeId,attemptId,buyerRoute);
    ({actor,storeId}=c);const {source,attempt,order}=c;
    requireThat(source.arbitration,'arbitration_unavailable',503);
    const dispute=this.db.get('SELECT * FROM dispute_requests WHERE store_id=? AND order_id=?',storeId,attempt.order_id);
    requireThat(dispute&&dispute.requester===actor,'dispute_request_required',409);
    requireThat(String(order.status)==='6'&&order.disputeHash===dispute.dispute_hash,'market_dispute_not_finalized',409);
    const respondent=this.otherDisputeParty(order,actor);
    const policy=await source.arbitration.policy();
    requireThat(policy.exists===true&&policy.active===true&&wallet(policy.resolver)!=='0x'+'0'.repeat(40),'arbitration_policy_inactive',503);
    requireThat(source.arbitration.domainId===MARKET_ARBITRATION_DOMAIN&&source.arbitration.componentId===MARKET_ORIGIN_COMPONENT,'arbitration_domain_mismatch',503);
    this.mutate(actor,storeId,'arbitration_plan',attempt.order_id,()=>{
      const found=this.db.get('SELECT arbitration_remedy_hash,arbitration_case_id FROM dispute_requests WHERE request_id=?',dispute.request_id);
      requireThat(!found.arbitration_case_id,'arbitration_case_already_bound',409);
      requireThat(!found.arbitration_remedy_hash||found.arbitration_remedy_hash===request.remedyHash,'arbitration_remedy_conflict',409);
      this.db.run('UPDATE dispute_requests SET arbitration_remedy_hash=? WHERE request_id=?',request.remedyHash,dispute.request_id);
    });
    const args=[MARKET_ARBITRATION_DOMAIN,respondent,MARKET_ORIGIN_COMPONENT,bytes32(attempt.order_id),dispute.dispute_hash,request.remedyHash];
    return {requestId:dispute.request_id,orderId:attempt.order_id,claimant:actor,respondent,claimHash:dispute.dispute_hash,requestedRemedyHash:request.remedyHash,policy:{resolver:wallet(policy.resolver),appealResolver:policy.appealResolver,evidenceWindow:policy.evidenceWindow,appealWindow:policy.appealWindow,maxAppeals:policy.maxAppeals},intent:source.arbitration.intent('openCase',args),state:'ARBITRATION_WALLET_SUBMISSION_REQUIRED',caseOpened:false,remedyExecuted:false,provenance:this.provenance(source)};
  }
  async merchantArbitrationBind(actor,storeId,attemptId,request={},buyerRoute=false) {
    keys(request,['caseId']);bytes32(request.caseId);
    const c=await this.arbitrationContext(actor,storeId,attemptId,buyerRoute);
    ({actor,storeId}=c);const {source,attempt,order}=c;
    requireThat(source.arbitration,'arbitration_unavailable',503);
    const dispute=this.db.get('SELECT * FROM dispute_requests WHERE store_id=? AND order_id=?',storeId,attempt.order_id);
    requireThat(dispute?.arbitration_remedy_hash,'arbitration_plan_required',409);
    requireThat(String(order.status)==='6'&&order.disputeHash===dispute.dispute_hash,'market_dispute_not_finalized',409);
    const caseRecord=await source.arbitration.getCase(request.caseId);
    this.validateDisputeCase(order,dispute,caseRecord);
    requireThat([1,2,3].includes(Number(caseRecord.state)),'arbitration_state_invalid',503);
    this.mutate(actor,storeId,'arbitration_bind',attempt.order_id,()=>{
      const existing=this.db.get('SELECT arbitration_case_id FROM dispute_requests WHERE request_id=?',dispute.request_id);
      requireThat(!existing.arbitration_case_id||existing.arbitration_case_id===request.caseId,'arbitration_case_conflict',409);
      this.db.run('UPDATE dispute_requests SET arbitration_case_id=? WHERE request_id=?',request.caseId,dispute.request_id);
    });
    return {orderId:attempt.order_id,caseId:request.caseId,state:CASE_STATES[Number(caseRecord.state)],finalized:source.finalized,arbitrationCaseOpened:true,remedyExecuted:false};
  }
  async merchantArbitrationAction(actor,storeId,attemptId,action,request={},buyerRoute=false) {
    requireThat(['submitEvidence','appeal','finalizeRuling'].includes(action),'arbitration_action_invalid');
    const c=await this.arbitrationContext(actor,storeId,attemptId,buyerRoute);
    ({actor,storeId}=c);const {source,attempt,order}=c;
    requireThat(source.arbitration,'arbitration_unavailable',503);
    const dispute=this.db.get('SELECT * FROM dispute_requests WHERE store_id=? AND order_id=?',storeId,attempt.order_id);
    requireThat(dispute?.arbitration_case_id,'arbitration_case_unbound',409);
    requireThat(String(order.status)==='6'&&order.disputeHash===dispute.dispute_hash,'market_dispute_not_finalized',409);
    const record=await source.arbitration.getCase(dispute.arbitration_case_id);
    const {claimant,respondent}=this.validateDisputeCase(order,dispute,record);
    requireThat(actor===claimant||actor===respondent,'dispute_party_mismatch',403);
    let args;
    if(action==='submitEvidence'){
      keys(request,['evidenceHash']);bytes32(request.evidenceHash);
      requireThat(Number(record.state)===1&&BigInt(record.evidenceDeadline)>=BigInt(source.blockTimestamp),'arbitration_evidence_closed',409);
      args=[dispute.arbitration_case_id,request.evidenceHash];
    }else if(action==='appeal'){
      keys(request,[]);
      requireThat(Number(record.state)===2&&BigInt(record.appealDeadline)>=BigInt(source.blockTimestamp)&&Number(record.round)<Number(record.maxAppeals),'arbitration_appeal_closed',409);
      args=[dispute.arbitration_case_id];
    }else{
      keys(request,[]);
      requireThat(Number(record.state)===2&&BigInt(source.blockTimestamp)>BigInt(record.appealDeadline),'arbitration_finalization_unavailable',409);
      const ruling=await source.arbitration.getRuling(dispute.arbitration_case_id,Number(record.round));
      requireThat(ruling.exists===true&&wallet(ruling.resolver)===wallet(Number(record.round)===0?record.resolver:record.appealResolver)&&Number(ruling.outcomeCode)>0,'arbitration_ruling_invalid',503);
      bytes32(ruling.rulingHash);bytes32(ruling.remedyCommitment);
      args=[dispute.arbitration_case_id];
    }
    return {caseId:dispute.arbitration_case_id,orderId:attempt.order_id,claimant,respondent,claimHash:dispute.dispute_hash,requestedRemedyHash:dispute.arbitration_remedy_hash,round:Number(record.round),action,requester:actor,intent:source.arbitration.intent(action,args),executed:false,remedyExecuted:false,provenance:this.provenance(source)};
  }
  async arbitrationRefund(actor,storeId,attemptId,request={},buyerRoute=false) {
    keys(request,['amount']);
    requireThat(typeof request.amount==='string'&&/^[1-9][0-9]{0,77}$/.test(request.amount)&&BigInt(request.amount)<2n**256n,'refund_amount_invalid');
    const c=await this.arbitrationContext(actor,storeId,attemptId,buyerRoute);
    ({actor,storeId}=c);const {source,attempt,order}=c;
    const row=this.db.get('SELECT * FROM dispute_requests WHERE store_id=? AND order_id=?',storeId,attempt.order_id);
    requireThat(row?.arbitration_case_id&&source.arbitration,'arbitration_binding_unavailable',503);
    requireThat(['6','7'].includes(String(order.status))&&order.disputeHash===row.dispute_hash,'market_dispute_not_finalized',409);
    const record=await source.arbitration.getCase(row.arbitration_case_id);
    this.validateDisputeCase(order,row,record);
    requireThat(Number(record.state)===3&&BigInt(source.blockTimestamp)>BigInt(record.appealDeadline),'arbitration_ruling_not_final',409);
    const round=Number(record.round),ruling=await source.arbitration.getRuling(row.arbitration_case_id,round);
    requireThat(ruling.exists===true&&wallet(ruling.resolver)===wallet(round===0?record.resolver:record.appealResolver)&&Number(ruling.outcomeCode)>0,'arbitration_ruling_invalid',503);
    bytes32(ruling.rulingHash);bytes32(ruling.remedyCommitment);
    const status=await this.status(actor,attemptId,source);
    const terms={chainId:this.chainId,caseId:row.arbitration_case_id,round,orderId:attempt.order_id,paymentId:status.paymentId,recipient:attempt.customer_scope,asset:attempt.asset,amount:request.amount};
    const commitment=arbitrationRefundCommitment(terms);
    requireThat(ruling.remedyCommitment===commitment,'arbitration_remedy_commitment_mismatch',409);
    const existing=this.db.get('SELECT * FROM arbitration_refund_links WHERE case_id=? OR order_id=?',terms.caseId,terms.orderId);
    const governed={caseId:terms.caseId,round,rulingHash:ruling.rulingHash,commitment,refundId:commitment};
    requireThat(!existing||(existing.case_id===governed.caseId&&existing.round===round&&existing.ruling_hash===governed.rulingHash&&existing.remedy_commitment===commitment&&existing.request_id===commitment.slice(2)),'arbitration_refund_conflict',409);
    requireThat(String(order.status)==='6'||existing,'refund_not_authorized',409);
    const proposal=await this.prepareRefundRequest(actor,storeId,attemptId,attempt,source,status,{amount:request.amount,reasonHash:commitment},governed);
    return {caseId:terms.caseId,round,rulingHash:ruling.rulingHash,remedyCommitment:commitment,governanceAuthorityRequired:true,arbitrationRulingFinalized:true,proposal:{...proposal,merchantIntent:null,governanceAuthorityRequired:true},executed:false,provenance:this.provenance(source)};
  }
  async buyerArbitration(actor,attemptId,action,request={}) {
    if(action==='prepare')return this.merchantArbitrationPrepare(actor,null,attemptId,request,true);
    if(action==='bind')return this.merchantArbitrationBind(actor,null,attemptId,request,true);
    if(action==='refund')return this.arbitrationRefund(actor,null,attemptId,request,true);
    if(action==='finalize')return this.merchantArbitrationAction(actor,null,attemptId,'finalizeRuling',request,true);
    return this.merchantArbitrationAction(actor,null,attemptId,action==='evidence'?'submitEvidence':action,request,true);
  }
  buyerDisputeAttempts(actor) {
    actor=wallet(actor);
    const rows=this.db.all('SELECT attempt_id,order_id FROM checkout_attempts WHERE customer_scope=? ORDER BY expires_at DESC,attempt_id LIMIT 51',actor);
    return {items:rows.slice(0,50).map(r=>({attemptId:r.attempt_id,orderId:r.order_id})),partial:rows.length>50};
  }
  async buyerDisputeStatus(actor,attemptId) {
    const {source,attempt,order,storeId}=await this.buyerDisputeContext(actor,attemptId);
    const row=this.db.get('SELECT * FROM dispute_requests WHERE store_id=? AND order_id=?',storeId,attempt.order_id);
    return {orderId:attempt.order_id,eligible:['2','3'].includes(String(order.status)),dispute:row?await this.disputeSummary(source,row,order):null,provenance:this.provenance(source)};
  }
  async merchantDisputes(actor,storeId) {
    const {source,merchant}=await this.access(actor,storeId,'publish');
    requireThat(wallet(merchant.controller)===wallet(actor),'forbidden',403);
    const rows=this.db.all('SELECT * FROM dispute_requests WHERE store_id=? ORDER BY created_at,request_id LIMIT 50',storeId);
    const items=[];
    for(const row of rows){
      const order=await source.order(bytes32(row.order_id));
      requireThat(wallet(order.seller)===wallet(actor),'dispute_party_mismatch',403);
      const attempt=this.db.get('SELECT * FROM checkout_attempts WHERE attempt_id=?',row.attempt_id);
      this.assertDisputeOrder(attempt,order);
      items.push(await this.disputeSummary(source,row,order));
    }
    return {items,partial:rows.length===50,authority:source.arbitration?'420Market V1 + ProtocolRegistry-approved independent 420Arbitration':'420Market V1; 420Arbitration unverified/unavailable',provenance:this.provenance(source)};
  }
  async disputeSummary(source,row,order) {
    const marketStatus=String(order.status);
    const onChain=marketStatus==='6'||marketStatus==='7';
    const matched=onChain&&order.disputeHash===row.dispute_hash;
    requireThat(!onChain||matched,'dispute_commitment_mismatch',503);
    let caseSummary=null,arbitrationRulingFinalized=false;
    if(row.arbitration_case_id){
      requireThat(matched&&source.arbitration,'arbitration_binding_unavailable',503);
      const record=await source.arbitration.getCase(row.arbitration_case_id);
      this.validateDisputeCase(order,row,record);
      const state=CASE_STATES[Number(record.state)];
      requireThat(state&&state!=='NONE','arbitration_state_invalid',503);
      let ruling=null;
      if(['RULED','FINALIZED'].includes(state)){
        ruling=await source.arbitration.getRuling(row.arbitration_case_id,Number(record.round));
        const selected=Number(record.round)===0?record.resolver:record.appealResolver;
        requireThat(ruling.exists===true&&wallet(ruling.resolver)===wallet(selected)&&Number(ruling.outcomeCode)>0,'arbitration_ruling_invalid',503);
      bytes32(ruling.rulingHash);bytes32(ruling.remedyCommitment);
        arbitrationRulingFinalized=state==='FINALIZED';
      }
      caseSummary={caseId:row.arbitration_case_id,caseState:state,round:Number(record.round),evidenceDeadline:record.evidenceDeadline,appealDeadline:record.appealDeadline,claimant:record.claimant,respondent:record.respondent,canSubmitEvidence:state==='OPEN'&&BigInt(record.evidenceDeadline)>=BigInt(source.blockTimestamp),canAppeal:state==='RULED'&&BigInt(record.appealDeadline)>=BigInt(source.blockTimestamp)&&Number(record.round)<Number(record.maxAppeals),canFinalize:state==='RULED'&&BigInt(source.blockTimestamp)>BigInt(record.appealDeadline),ruling:ruling?{outcomeCode:Number(ruling.outcomeCode),rulingHash:ruling.rulingHash,remedyCommitment:ruling.remedyCommitment,finalized:arbitrationRulingFinalized}:null};
    }
    let remedy=null;
    const link=row.arbitration_case_id?this.db.get('SELECT * FROM arbitration_refund_links WHERE case_id=?',row.arbitration_case_id):null;
    if(link){
      requireThat(arbitrationRulingFinalized&&caseSummary.round===link.round&&caseSummary.ruling.rulingHash===link.ruling_hash&&caseSummary.ruling.remedyCommitment===link.remedy_commitment,'arbitration_remedy_binding_mismatch',503);
      const refund=this.db.get('SELECT * FROM refund_requests WHERE request_id=?',link.request_id);
      requireThat(refund&&refund.order_id===row.order_id&&refund.reason_hash===link.remedy_commitment,'arbitration_refund_conflict',503);
      const observed=await this.observeRefund(source,refund);
      this.persistRefund(source,refund,observed);
      remedy={refundId:'0x'+refund.request_id,amount:refund.amount,recipient:refund.recipient,asset:refund.asset,commitment:link.remedy_commitment,state:observed.state,executed:observed.fundsReturned===true,governanceAuthorityRequired:true};
    }
    const state=caseSummary?(arbitrationRulingFinalized?(remedy?.executed?'ARBITRATION_FINALIZED_REMEDY_EXECUTED':'ARBITRATION_FINALIZED_REMEDY_NOT_EXECUTED'):'ARBITRATION_'+caseSummary.caseState):matched?(marketStatus==='7'?'MARKET_REFUNDED_NO_ARBITRATION_CASE':'MARKET_DISPUTE_FINALIZED'):'AWAITING_MARKET_WALLET_SUBMISSION';
    return {requestId:row.request_id,attemptId:row.attempt_id,orderId:row.order_id,disputeHash:row.dispute_hash,requester:row.requester,state,marketDisputed:matched,marketStatus,arbitrationCaseOpened:!!caseSummary,arbitrationRulingFinalized,arbitrationCase:caseSummary,remedy,remedyExecuted:remedy?.executed===true};
  }
  async observeRefund(source,request) {
    const payment=await source.payment(bytes32(request.payment_id));
    requireThat(payment&&[5,6,7].includes(Number(payment.status))&&wallet(payment.payer)===wallet(request.recipient)&&wallet(payment.settlementAsset)===wallet(request.asset),'refund_payment_correlation',503);
    const market=await source.order(bytes32(request.order_id));
    requireThat(market&&[1,2,3,4,6,7].includes(Number(market.status))&&wallet(market.buyer)===wallet(request.recipient)&&wallet(market.seller)===wallet(payment.merchant)&&wallet(market.paymentAsset)===wallet(request.asset)&&market.totalAmount===payment.settlementAmount&&(Number(market.status)===1||market.paymentRef===request.payment_id),'refund_order_correlation',503);
    const invoice=await source.invoiceId(request.order_id);
    requireThat(payment.invoiceId===invoice&&await source.checkoutPayment(invoice)===request.payment_id,'refund_payment_correlation',503);
    const delivered=String(payment.refundedAmount)==='0'?'0':source.deliveredRefund?await source.deliveredRefund(request.payment_id):null;
    const proof=source.fundedRefund?await source.fundedRefund('0x'+request.request_id):null;
    const escrow=source.refundEscrow?await source.refundEscrow(request.payment_id):null;
    const recorded=source.refundRecorded?await source.refundRecorded(request.payment_id):null;
    if(escrow!==null&&recorded!==null)requireThat(/^[0-9]+$/.test(escrow)&&/^[0-9]+$/.test(recorded)&&BigInt(escrow)+BigInt(recorded)<=BigInt(payment.refundedAmount)&&(delivered===null||BigInt(delivered)<=BigInt(recorded)),'refund_escrow_mismatch',503);
    const reported=Number(market.status)===7&&source.marketRefundReported?await source.marketRefundReported(request.order_id):false;
    return refundRequestEvidence(request,payment,proof,delivered,escrow,market,reported);
  }
  persistRefund(source,request,o) {
    const old=this.db.get('SELECT * FROM refund_reconciliations WHERE request_id=?',request.request_id);
    requireThat(!old||source.blockNumber>=old.block_number&&(source.blockNumber!==old.block_number||source.blockHash===old.block_hash),'refund_snapshot_regression',503);
    requireThat(!old||!old.funds_returned||o.fundsReturned||!source.fundedRefund,'refund_finality_regression',503);
    // An unavailable authority never erases an earlier verified positive proof.
    if(old?.funds_returned&&!o.fundsReturned)return;
    requireThat(!old||BigInt(o.refundAuthorizedBaseUnits)>=BigInt(old.authorized)&&(o.refundedBaseUnits===null||old.delivered===null||BigInt(o.refundedBaseUnits)>=BigInt(old.delivered)),'refund_accounting_regression',503);
    const change=this.db.run('INSERT INTO refund_reconciliations(request_id,state,block_number,block_hash,delivered,authorized,escrow,funds_returned,observed_at) VALUES(?,?,?,?,?,?,?,?,?) ON CONFLICT(request_id) DO UPDATE SET state=excluded.state,block_number=excluded.block_number,block_hash=excluded.block_hash,delivered=excluded.delivered,authorized=excluded.authorized,escrow=excluded.escrow,funds_returned=excluded.funds_returned,observed_at=excluded.observed_at WHERE (excluded.block_number>refund_reconciliations.block_number OR (excluded.block_number=refund_reconciliations.block_number AND excluded.block_hash=refund_reconciliations.block_hash)) AND excluded.funds_returned>=refund_reconciliations.funds_returned',request.request_id,o.state,source.blockNumber,source.blockHash,o.refundedBaseUnits,o.refundAuthorizedBaseUnits,o.escrowBaseUnits,o.fundsReturned?1:0,this.now());
    requireThat(change.changes===1,'refund_snapshot_regression',503);
  }
  async refundPlan(source,request,payment,status,observation) {
    const maximum=BigInt(payment.settlementAmount)+BigInt(payment.tipAmount);
    const authorized=BigInt(payment.refundedAmount),amount=BigInt(request.amount);
    const refundId='0x'+request.request_id;
    const arbitrationLink=this.db.get('SELECT * FROM arbitration_refund_links WHERE request_id=?',request.request_id);
    const complete=authorized+amount===maximum;
    const base={requestId:request.request_id,refundId,requestState:observation?.state??'PENDING_GOVERNANCE',recorded:true,executed:false,transferExecuted:false,paymentId:request.payment_id,orderId:request.order_id,invoiceId:status.invoiceId,merchantId:status.merchantId,seller:status.seller,recipient:request.recipient,settlementAsset:request.asset,amount:request.amount,reasonHash:request.reason_hash,refundableMaximum:maximum.toString(),previousRefunded:authorized.toString(),remainingAfterProposal:(maximum-authorized>=amount?maximum-authorized-amount:0n).toString()};
    if(!source.fundedRefund||!source.refundEscrow||!source.refundRecorded||observation?.fundsReturned||observation?.requestRecordExists)return base;
    const invoice=await source.invoice(status.invoiceId);
    const escrow=await source.refundEscrow(request.payment_id);
    const delivered=status.refundedBaseUnits;
    const recorded=BigInt(await source.refundRecorded(request.payment_id));
    const held=BigInt(escrow);
    requireThat(recorded>=0n&&held>=0n&&recorded+held<=authorized&&(delivered===null||BigInt(delivered)<=recorded),'refund_escrow_mismatch',503);
    const unused=authorized-recorded;
    const intents={};
    if([5,7].includes(Number(payment.status))&&amount<=maximum-authorized&&delivered!==null&&BigInt(delivered)===authorized&&unused===0n&&held===0n){
      intents.authorize=source.transaction('PaymentRegistry420','applyRefund',[request.payment_id,request.amount,complete]);
      if(!arbitrationLink&&delivered!==null&&unused===0n&&BigInt(escrow)===0n&&BigInt(invoice.refundUntil??'0')>=BigInt(source.blockTimestamp??Math.floor(this.now()/1000))){
        intents.merchant=source.transaction('RefundManager420','payMerchantRefund',[refundId,request.payment_id,request.amount,request.reason_hash]);
        intents.merchant.value=request.asset==='0x'+'0'.repeat(40)?request.amount:'0';
      }
    }
    // Governance must independently correlate its actual approval to this request;
    // an aggregate available amount is not proof this particular request was approved.
    if(delivered!==null&&unused>=amount){
      if(held<amount){const deficit=(amount-held).toString();intents.fund=source.transaction('RefundManager420','fundAuthorizedRefund',[request.payment_id,request.asset,deficit]);intents.fund.value=request.asset==='0x'+'0'.repeat(40)?deficit:'0';}
      if(held>=amount)intents.execute=source.transaction('RefundManager420','executeFundedRefund',[refundId,request.payment_id,request.asset,request.recipient,request.amount,maximum.toString(),request.reason_hash]);
    }
    if(BigInt(escrow)>0n)intents.unwind=source.transaction('RefundManager420','cancelAuthorizedRefundFunding',[request.payment_id,request.asset,escrow]);
    for(const intent of Object.values(intents))if(intent.value===undefined)intent.value='0';
    return {...base,merchantIntent:intents.merchant??null,governanceIntents:Object.fromEntries(Object.entries(intents).filter(([k])=>k!=='merchant')),governanceAuthorityRequired:true,authorizationAttribution:'PAYMENT_AGGREGATE_ONLY',escrowBaseUnits:escrow,provenance:status.provenance};
  }
  async merchantRefunds(actor,storeId) {
    const {source,merchant}=await this.access(actor,storeId,'publish');
    requireThat(wallet(merchant.controller)===wallet(actor),'forbidden',403);
    const rows=this.db.all('SELECT * FROM refund_requests WHERE store_id=? ORDER BY created_at DESC,request_id LIMIT 51',storeId);
    const page=rows.slice(0,50);
    const items=[];
    for(const request of page) {
      const o=await this.observeRefund(source,request);
      this.persistRefund(source,request,o);
      items.push({requestId:request.request_id,refundId:'0x'+request.request_id,paymentId:request.payment_id,orderId:request.order_id,attemptId:request.attempt_id,amount:request.amount,asset:request.asset,recipient:request.recipient,reasonHash:request.reason_hash,arbitrationCaseId:this.db.get('SELECT case_id FROM arbitration_refund_links WHERE request_id=?',request.request_id)?.case_id??null,...o});
    }
    return {items,partial:rows.length>50,refundAuthority:source.fundedRefund?'FINALIZED_REFUND_MANAGER':'UNBOUND_REFUND_MANAGER',provenance:{chainId:this.chainId,blockHash:source.blockHash,blockNumber:source.blockNumber,finalized:true}};
  }
  async merchantNotificationPreferences(actor,storeId,request=null) {
    const {merchant,source,store}=await this.access(actor,storeId,'publish');
    requireThat(wallet(merchant.controller)===wallet(actor),'forbidden',403);
    const generation=String(await source.merchantGeneration(store.merchant_id));
    const route=this.sharedServices?.route(storeId,wallet(actor),generation);
    if(request!==null){
      keys(request,['enabled','externalEnabled']);
      requireThat(request.externalEnabled===undefined||typeof request.externalEnabled==='boolean','invalid_notification_consent');
      requireThat(request.externalEnabled!==true||request.enabled===true&&route,'external_delivery_not_configured',503);
      requireThat(typeof request.enabled==='boolean','invalid_notification_consent');
      this.mutate(actor,storeId,'notification_preferences',storeId,()=>{
        const prior=this.db.get('SELECT controller,generation FROM commerce_notification_preferences WHERE store_id=?',storeId);
        // A change of canonical merchant controller invalidates the old subscription.
        if(prior&&(prior.controller!==wallet(actor)||prior.generation!==generation))this.db.run('DELETE FROM commerce_notification_feed WHERE store_id=?',storeId);
        this.db.run('INSERT INTO commerce_notification_preferences(store_id,controller,enabled,updated_at,generation,external_enabled) VALUES(?,?,?,?,?,?) ON CONFLICT(store_id) DO UPDATE SET controller=excluded.controller,enabled=excluded.enabled,updated_at=excluded.updated_at,generation=excluded.generation,external_enabled=excluded.external_enabled',storeId,wallet(actor),request.enabled?1:0,this.now(),generation,request.externalEnabled===true?1:0);
        if(!request.enabled)this.db.run('DELETE FROM commerce_notification_feed WHERE store_id=?',storeId);
      });
    }
    const row=this.db.get('SELECT * FROM commerce_notification_preferences WHERE store_id=?',storeId);
    return {enabled:!!(row&&row.controller===wallet(actor)&&row.generation===generation&&row.enabled===1),externalEnabled:!!(route&&row?.controller===wallet(actor)&&row.generation===generation&&row.enabled===1&&row.external_enabled===1),channels:route?['in_app','external']:['in_app'],externalDelivery:route?(row?.external_enabled===1&&row?.generation===generation&&row?.controller===wallet(actor)&&row?.enabled===1?'OPTED_IN_MANUAL_ENQUEUE':'EXPLICIT_OPT_IN_REQUIRED'):'NOT_CONFIGURED',promotionalConsent:false,source:'420Market finalized shared Indexer events',authority:'NONCANONICAL_LOCAL_FEED'};
  }
  async merchantNotifications(actor,storeId,{limit=25,cursor=null}={}) {
    const {merchant,source}=await this.access(actor,storeId,'publish');
    requireThat(wallet(merchant.controller)===wallet(actor),'forbidden',403);
    integer(limit,1,100);
    if(cursor!==null)objectID(cursor);
    const setting=this.db.get('SELECT * FROM commerce_notification_preferences WHERE store_id=?',storeId);
    const generation=String(await source.merchantGeneration(this.store(storeId).merchant_id));
    if(!setting||setting.controller!==wallet(actor)||setting.generation!==generation||setting.enabled!==1){
      return {enabled:false,items:[],nextCursor:null,delivery:'NOT_CONFIGURED',authoritative:false,provenance:{chainId:this.chainId,blockHash:source.blockHash,finalized:true}};
    }
    // Page canonical events directly. Persist read-state only for the displayed
    // page; never materialize the complete inbox or cross a tenant/network.
    const scope="FROM event_inbox e JOIN projection_blocks b ON b.height=e.block_number AND b.hash=e.block_hash AND b.finalized=1 JOIN checkout_attempts a ON json_extract(e.payload,'$.fields.orderId')=a.order_id JOIN cart_sessions c ON c.cart_id=a.cart_id WHERE c.store_id=? AND a.network_id=? AND e.chain_id=? AND e.canonical=1 AND e.finality='finalized' AND e.block_number<=? AND e.topic IN ('420Market.OrderCreated','420Market.PaymentRecorded','420Market.FulfillmentRecorded','420Market.OrderCompleted','420Market.OrderCancelled','420Market.OrderDisputed','420Market.RefundRecorded')";
    const cursorRow=cursor?this.db.get("SELECT e.block_number,e.event_id "+scope+" AND e.event_id=(SELECT event_id FROM commerce_notification_feed WHERE store_id=? AND notification_id=?)",storeId,this.chainId,this.chainId,source.blockNumber,storeId,cursor):null;
    requireThat(cursor===null||cursorRow,'invalid_notification_cursor');
    const events=this.db.all("SELECT e.event_id,e.payload,e.block_hash,e.block_number,e.payload_hash "+scope+" AND (? IS NULL OR e.block_number<? OR (e.block_number=? AND e.event_id<?)) ORDER BY e.block_number DESC,e.event_id DESC LIMIT ?",storeId,this.chainId,this.chainId,source.blockNumber,cursorRow?.block_number??null,cursorRow?.block_number??null,cursorRow?.block_number??null,cursorRow?.event_id??null,limit+1);
    const pageRows=this.db.transaction(()=>events.map(event=>{
      requireThat(hash(event.payload)===event.payload_hash,'inbox_integrity',503);
      const decoded=JSON.parse(event.payload);
      const notificationId=hash(event.event_id);
      this.db.run('INSERT OR IGNORE INTO commerce_notification_feed(store_id,event_id,notification_id,operation,created_at) VALUES(?,?,?,?,?)',storeId,event.event_id,notificationId,decoded.eventName,this.now());
      const row=this.db.get('SELECT read_at,operation,notification_id FROM commerce_notification_feed WHERE store_id=? AND event_id=?',storeId,event.event_id);
      return {...event,...row};
    }));
    const more=pageRows.length>limit,page=pageRows.slice(0,limit);
    const items=page.map(row=>{
      const event=JSON.parse(row.payload);
      return {id:row.notification_id,orderId:event.fields.orderId,eventName:row.operation,read:row.read_at!==null,finality:'finalized',chainId:this.chainId,blockHash:row.block_hash,blockNumber:row.block_number,transactionHash:event.provenance.transactionHash,logIndex:event.provenance.logIndex,authoritative:false};
    });
    return {enabled:true,items,nextCursor:more?page.at(-1).notification_id:null,delivery:'IN_APP_PRESENTATION_ONLY',authoritative:false,provenance:{chainId:this.chainId,blockHash:source.blockHash,finalized:true}};
  }
  async merchantNotificationRead(actor,storeId,eventId,request) {
    keys(request,['read']);requireThat(typeof request.read==='boolean','invalid_read_state');
    const {merchant,source}=await this.access(actor,storeId,'publish');
    requireThat(wallet(merchant.controller)===wallet(actor),'forbidden',403);
    objectID(eventId);
    const generation=String(await source.merchantGeneration(this.store(storeId).merchant_id));
    const row=this.db.get("SELECT f.event_id FROM commerce_notification_feed f JOIN commerce_notification_preferences p ON p.store_id=f.store_id JOIN event_inbox e ON e.event_id=f.event_id WHERE f.store_id=? AND f.notification_id=? AND p.enabled=1 AND p.controller=? AND p.generation=? AND e.canonical=1 AND e.finality='finalized' AND e.chain_id=? AND e.block_number<=? AND EXISTS (SELECT 1 FROM projection_blocks b WHERE b.height=e.block_number AND b.hash=e.block_hash AND b.finalized=1) AND EXISTS (SELECT 1 FROM checkout_attempts a JOIN cart_sessions c ON c.cart_id=a.cart_id WHERE c.store_id=f.store_id AND a.network_id=? AND a.order_id=json_extract(e.payload,'$.fields.orderId'))",storeId,eventId,wallet(actor),generation,this.chainId,source.blockNumber,this.chainId);
    requireThat(row,'notification_not_found',404);
    this.mutate(actor,storeId,'notification_read',eventId,()=>this.db.run('UPDATE commerce_notification_feed SET read_at=? WHERE store_id=? AND event_id=?',request.read?this.now():null,storeId,row.event_id));
    return {id:eventId,read:request.read,authoritative:false};
  }
  async merchantNotificationDelivery(actor,storeId,eventId){
    objectID(eventId);const {merchant,source,store}=await this.access(actor,storeId,'publish');
    const controller=wallet(merchant.controller),generation=String(await source.merchantGeneration(store.merchant_id));
    requireThat(controller===wallet(actor)&&this.sharedServices?.route(storeId,controller,generation),'external_delivery_not_configured',503);
    const read=()=>this.db.get("SELECT e.event_id,e.payload,e.payload_hash,e.block_number FROM commerce_notification_feed f JOIN commerce_notification_preferences p ON p.store_id=f.store_id JOIN event_inbox e ON e.event_id=f.event_id JOIN projection_blocks b ON b.height=e.block_number AND b.hash=e.block_hash AND b.finalized=1 WHERE f.store_id=? AND f.notification_id=? AND p.enabled=1 AND p.external_enabled=1 AND p.controller=? AND p.generation=? AND e.canonical=1 AND e.finality='finalized' AND e.chain_id=? AND e.block_number<=? AND EXISTS (SELECT 1 FROM checkout_attempts a JOIN cart_sessions c ON c.cart_id=a.cart_id WHERE c.store_id=f.store_id AND a.network_id=? AND a.order_id=json_extract(e.payload,'$.fields.orderId'))",storeId,eventId,controller,generation,this.chainId,source.blockNumber,this.chainId);
    const row=read();requireThat(row&&hash(row.payload)===row.payload_hash&&hash(row.event_id)===eventId,'notification_delivery_denied',403);
    const event=JSON.parse(row.payload);requireThat(['OrderCreated','PaymentRecorded','FulfillmentRecorded','OrderCompleted','OrderCancelled','OrderDisputed','RefundRecorded'].includes(event.eventName),'notification_delivery_denied',403);
    // A fresh authority read immediately before transport; the shared service
    // independently checks ownership, consent and provenance at enqueue time.
    const latest=await this.source(),m=await latest.merchant(store.merchant_id);
    requireThat(latest.blockNumber>=row.block_number&&m.active&&wallet(m.controller)===controller&&String(await latest.merchantGeneration(store.merchant_id))===generation&&read(),'notification_delivery_denied',403);
    return this.sharedServices.enqueue(storeId,controller,generation,{id:eventId,eventName:event.eventName,chainId:this.chainId,blockNumber:row.block_number,finality:'finalized'});
  }
  async merchantIntegrations(actor,storeId) {
    const {store,merchant,source}=await this.access(actor,storeId,'publish');
    requireThat(wallet(merchant.controller)===wallet(actor),'forbidden',403);
    let display={identity:{status:'NOT_VERIFIED',authority:'420Identity',authorizesMerchantActions:false,authorizesPayout:false},names:{status:'NOT_VERIFIED',authority:'420Names',authorizesMerchantActions:false}};
    try{if(source.merchantDisplay)display=await source.merchantDisplay(merchant);}catch{display.identity.status='UNAVAILABLE';display.names.status='UNAVAILABLE';}
    const verify=this.sharedServices?await this.sharedServices.verifyCode():{status:'NOT_CONFIGURED',authorizesMerchantActions:false};
    const generation=String(await source.merchantGeneration(store.merchant_id)),route=this.sharedServices?.route(storeId,wallet(actor),generation);
    const analyticsExternal=this.externalProjections?await this.externalProjections.analytics():{status:'NOT_CONFIGURED',authoritative:false};
    return {merchantId:store.merchant_id,chainId:this.chainId,identity:display.identity,names:display.names,verify,compliance:this.admission?.status()??{status:'NOT_CONFIGURED'},optionalCapabilities:conditionalCapabilities(),notifications:{status:'LOCAL_OPT_IN_FEED_ONLY',externalDelivery:route?'EXPLICIT_OPT_IN_REQUIRED':'NOT_CONFIGURED',authority:'420Notifications',sideEffects:false},search:{status:'LOCAL_PUBLIC_CATALOGUE',authority:'420Commerce projection; 420Search public hints only',external:this.externalProjections?.status('search')??{status:'NOT_CONFIGURED'}},analytics:{status:'LOCAL_FINALIZED_PROJECTION',authority:'Pay/Market local accounting; 420Analytics public context only',external:analyticsExternal},provenance:{chainId:this.chainId,blockHash:source.blockHash,blockNumber:source.blockNumber,finalized:true}};
  }
  async putDelivery(actor,attemptId,input) {
    keys(input,['address','contact']); text(input.address,2000); text(input.contact,200); actor=wallet(actor);
    const a=this.db.get('SELECT a.*,c.store_id FROM checkout_attempts a JOIN cart_sessions c ON c.cart_id=a.cart_id WHERE attempt_id=? AND a.customer_scope=?',objectID(attemptId),actor); requireThat(a,'not_found',404);
    const status=await this.status(actor,attemptId); requireThat(status.reserved,'unreserved_delivery',409);
    const encrypted=encryptDelivery(this.deliveryKey,a.order_id,a.store_id,JSON.stringify(input));
    return this.mutate(actor,a.store_id,'delivery_write',a.order_id,() => this.db.run('INSERT INTO customer_delivery VALUES(?,?,?,?,?) ON CONFLICT(order_id) DO UPDATE SET encrypted_payload=excluded.encrypted_payload,purge_after=excluded.purge_after',a.order_id,a.store_id,encrypted,'buyer-and-canonical-controller',this.now()+30*86400000));
  }
  async readDelivery(actor,attemptId) {
    actor=wallet(actor); const a=this.db.get('SELECT a.*,c.store_id FROM checkout_attempts a JOIN cart_sessions c ON c.cart_id=a.cart_id WHERE attempt_id=?',objectID(attemptId)); requireThat(a,'not_found',404);
    if(actor!==a.customer_scope) await this.access(actor,a.store_id,'delivery');
    else await this.source();
    const row=this.db.get('SELECT * FROM customer_delivery WHERE order_id=? AND purge_after>?',a.order_id,this.now()); requireThat(row,'not_found',404);
    const result=JSON.parse(decryptDelivery(this.deliveryKey,a.order_id,a.store_id,Buffer.from(row.encrypted_payload)));
    this.db.audit(actor,a.store_id,'delivery_read',a.order_id,this.now()); return result;
  }
  purge() { return this.db.transaction(()=>{const n=this.db.run('DELETE FROM customer_delivery WHERE purge_after<=?',this.now()).changes; this.db.run('DELETE FROM auth_nonces WHERE expires_at<=?',this.now()); this.db.audit('retention',null,'delivery_purge',String(n),this.now());return n;}); }
}
