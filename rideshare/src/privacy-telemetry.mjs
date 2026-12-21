import {privacyOperationalEvent} from './privacy-operations-controls.mjs';
const events=new Set(['LIFTD_DISPATCH_EXPIRY_INCOMPLETE','LIFTD_PRIVACY_RETENTION_INCOMPLETE','LIFTD_RUNTIME_FAILURE','LIFTD_STARTUP_DENIED']);
export function writeOperationalCode(code,sink=process.stderr.write.bind(process.stderr)){if(!events.has(code))throw Error('TELEMETRY_REJECTED');sink(code+'\n')}
export function emitPrivacyMetric(event,sink=process.stdout.write.bind(process.stdout)){const safe=privacyOperationalEvent(event);sink(JSON.stringify(safe)+'\n')}
