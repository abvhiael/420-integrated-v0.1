const METRIC_OPERATIONS = new Set(['send', 'receive', 'receipt', 'attachment', 'recovery']);
const METRIC_OUTCOMES = new Set(['success', 'failure', 'denied']);
const METRIC_REASONS = new Set([
  'transport-unavailable', 'unauthorized', 'blocked-peer', 'stale-epoch',
  'duplicate-replay', 'device-unavailable', 'attachment-unavailable', 'internal-error'
]);
const CONVERSATION_CLASSES = new Set(['direct', 'group']);

export const CLOSEOUT_DRILLS = Object.freeze([
  'transport-loss',
  'duplicate-replay',
  'stale-epoch',
  'device-loss',
  'blocked-peer',
  'attachment-failure'
]);

function required(value, field) {
  if (value === undefined || value === null || value === '') throw new Error(`missing ${field}`);
  return value;
}

function boundedInteger(value, field, min, max) {
  const n = Number(required(value, field));
  if (!Number.isSafeInteger(n) || n < min || n > max) throw new Error(`invalid ${field}`);
  return n;
}

export function buildMessagingMetric({ operation, outcome, latencyMs, retries = 0, reason = null, labels = {} }) {
  if (!METRIC_OPERATIONS.has(operation)) throw new Error('invalid metric operation');
  if (!METRIC_OUTCOMES.has(outcome)) throw new Error('invalid metric outcome');
  if (reason !== null && !METRIC_REASONS.has(reason)) throw new Error('invalid metric reason code');
  if (!Number.isSafeInteger(latencyMs) || !Number.isSafeInteger(retries)) {
    throw new Error('invalid metric measurements');
  }
  const safeLabels = {};
  if (labels && Object.hasOwn(labels, 'conversationClass') && CONVERSATION_CLASSES.has(labels.conversationClass)) {
    safeLabels.conversationClass = labels.conversationClass;
  }
  return {
    subsystem: 'bong-goggles-messaging',
    operation,
    outcome,
    latencyMs: boundedInteger(latencyMs, 'latencyMs', 0, 300000),
    retries: boundedInteger(retries, 'retries', 0, 100),
    reason,
    labels: safeLabels
  };
}

export function qualifyDrill({ name, expected, observed }) {
  if (!CLOSEOUT_DRILLS.includes(name)) throw new Error('unknown closeout drill');
  const exp = String(required(expected, 'expected')).trim();
  const obs = String(required(observed, 'observed')).trim();
  return { name, expected: exp, observed: obs, passed: exp === obs };
}

export function buildLoadQualification(input = {}) {
  return {
    inboxConversations: boundedInteger(input.inboxConversations ?? 500, 'inboxConversations', 1, 5000),
    sends: boundedInteger(input.sends ?? 1000, 'sends', 1, 10000),
    receipts: boundedInteger(input.receipts ?? 2000, 'receipts', 1, 20000),
    attachments: boundedInteger(input.attachments ?? 250, 'attachments', 1, 2000),
    concurrency: boundedInteger(input.concurrency ?? 20, 'concurrency', 1, 100)
  };
}

export function evaluateCloseoutReadiness({ drills, load, telemetryRedactionVerified, runbookPresent }) {
  const normalizedDrills = Array.isArray(drills) ? drills : [];
  const byName = new Map();
  const duplicates = new Set();
  for (const drill of normalizedDrills) {
    if (!drill || !CLOSEOUT_DRILLS.includes(drill.name)) {
      throw new Error('invalid closeout drill record');
    }
    if (byName.has(drill.name)) duplicates.add(drill.name);
    byName.set(drill.name, drill);
  }
  const missingDrills = CLOSEOUT_DRILLS.filter((name) => !byName.has(name));
  const failedDrills = CLOSEOUT_DRILLS.filter((name) => byName.has(name) && (duplicates.has(name) || byName.get(name).passed !== true));
  const loadQualified = Boolean(load && load.passed === true);
  const ready = missingDrills.length === 0 && failedDrills.length === 0 && loadQualified && telemetryRedactionVerified === true && runbookPresent === true;
  return {
    ready,
    missingDrills,
    failedDrills,
    loadQualified,
    telemetryRedactionVerified: telemetryRedactionVerified === true,
    runbookPresent: runbookPresent === true
  };
}
