import assert from 'node:assert/strict';
import {test} from 'node:test';
import {CRAZY_EIGHTS_LAUNCH_RULES} from '../core/crazy-eights-rules.js';
import {renderClassicGamePage} from '../core/games-ui.js';

test('Crazy Eights publishes the canonical launch rules only on its game page', () => {
  const html = renderClassicGamePage('crazy-eights');
  assert.match(html, /<summary>How to play Crazy Eights<\/summary>/);
  assert.match(html, /Planned/);
  for (const rule of CRAZY_EIGHTS_LAUNCH_RULES) {
    assert.ok(html.includes('<li>' + rule + '</li>'), rule);
  }
  assert.doesNotMatch(renderClassicGamePage('euchre'), /How to play Crazy Eights/);
});
