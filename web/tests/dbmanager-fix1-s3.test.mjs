import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';

// Database tool join, slice S3, fix round 1 (13 December 2026), the web side's parts. Test values only.
//
// Veritabanı aracı, S3 düzeltme turu 1: web tarafı.

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');
const serviceList = read('../src/components/ServiceList.tsx');

test('decision 2: a tool that is only partly turned on offers Turn on and Turn off on its Components entry', () => {
  // The not-installed branch of the carried entry: Turn on when the panel says can_turn_on, Turn off (the same
  // removal flow as the installed entry's) when it says can_turn_off; nothing when it says neither.
  const branch = serviceList.slice(serviceList.indexOf(") : s.installed_evidence === 'carried' ? ("), serviceList.indexOf(") : s.category === 'email' && mailSetupParts.has(s.id) ? ("));
  assert.ok(branch.length > 0);
  assert.match(branch, /s\.dbmanager\?\.can_turn_on === true \|\| s\.dbmanager\?\.can_turn_off === true \? \(/);
  assert.match(branch, /s\.dbmanager\?\.can_turn_on === true && \([\s\S]*?startInstall\([\s\S]*?services\.carried\.turnOn/);
  assert.match(branch, /s\.dbmanager\?\.can_turn_off === true && \([\s\S]*?onClick=\{\(\) => openRemovalFlow\(s\)\}[\s\S]*?services\.carried\.turnOff/);
  assert.match(branch, /\) : null\s*$/);
});
