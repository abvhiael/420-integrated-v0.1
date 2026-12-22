import test from 'node:test';
import assert from 'node:assert/strict';
import {
  CLOSEOUT_DRILLS,
  buildMessagingMetric,
  qualifyDrill,
  buildLoadQualification,
  evaluateCloseoutReadiness
} from '../src/productionCloseout.js';

test('metrics keep only allowlisted fields and values', () => {
  const marker = 'synthetic private message';
  const metric = buildMessagingMetric({
    operation: 'send', outcome: 'failure', reason: 'transport-unavailable', latencyMs: 42, retries: 1,
    labels: { conversationClass: 'direct', sessionSecret: marker, nested: { body: marker } },
    body: marker
  });
  assert.deepEqual(metric, {
    subsystem: 'bong-goggles-messaging', operation: 'send', outcome: 'failure',
    reason: 'transport-unavailable', latencyMs: 42, retries: 1, labels: { conversationClass: 'direct' }
  });
  const input = { operation: 'send', outcome: 'failure', latencyMs: 42 };
  assert.throws(() => buildMessagingMetric({ ...input, reason: marker }), /^Error: invalid metric reason code$/);
  assert.throws(() => buildMessagingMetric({ ...input, operation: marker }), /^Error: invalid metric operation$/);
  assert.throws(() => buildMessagingMetric({ ...input, outcome: marker }), /^Error: invalid metric outcome$/);
  assert.deepEqual(buildMessagingMetric({ ...input, labels: { conversationClass: marker } }).labels, {});
});

test('duplicate drill records cannot override failures or count as qualified', () => {
  const drills = CLOSEOUT_DRILLS.map((name) => ({ name, passed: true }));
  for (const passed of [false, true]) {
    const result = evaluateCloseoutReadiness({
      drills: [{ name: drills[0].name, passed }, ...drills],
      load: { passed: true }, telemetryRedactionVerified: true, runbookPresent: true
    });
    assert.equal(result.ready, false);
    assert.deepEqual(result.failedDrills, [drills[0].name]);
  }
});

test('all required failure drills can be qualified deterministically', () => {
  const drills = CLOSEOUT_DRILLS.map((name) => qualifyDrill({ name, expected: 'fail-closed', observed: 'fail-closed' }));
  assert.equal(drills.length, 6);
  assert.ok(drills.every((d) => d.passed));
});

test('failed drill prevents production readiness', () => {
  const drills = CLOSEOUT_DRILLS.map((name) => qualifyDrill({
    name,
    expected: 'fail-closed',
    observed: name === 'blocked-peer' ? 'allowed' : 'fail-closed'
  }));
  const readiness = evaluateCloseoutReadiness({
    drills,
    load: { passed: true },
    telemetryRedactionVerified: true,
    runbookPresent: true
  });
  assert.equal(readiness.ready, false);
  assert.deepEqual(readiness.failedDrills, ['blocked-peer']);
});

test('bounded load profile rejects runaway qualification input', () => {
  assert.deepEqual(buildLoadQualification(), {
    inboxConversations: 500,
    sends: 1000,
    receipts: 2000,
    attachments: 250,
    concurrency: 20
  });
  assert.throws(() => buildLoadQualification({ sends: 10001 }), /invalid sends/);
  assert.throws(() => buildLoadQualification({ concurrency: 101 }), /invalid concurrency/);
});

test('complete green closeout evidence is ready', () => {
  const drills = CLOSEOUT_DRILLS.map((name) => qualifyDrill({ name, expected: 'contained', observed: 'contained' }));
  const readiness = evaluateCloseoutReadiness({
    drills,
    load: { passed: true, profile: buildLoadQualification() },
    telemetryRedactionVerified: true,
    runbookPresent: true
  });
  assert.deepEqual(readiness, {
    ready: true,
    missingDrills: [],
    failedDrills: [],
    loadQualified: true,
    telemetryRedactionVerified: true,
    runbookPresent: true
  });
});
