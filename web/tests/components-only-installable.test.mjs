// D-055: the Panel leaves out of Components what cannot be installed on this
// server and is not installed (cmd/panel components_listed.go). A removal of
// such a program (Exim once removed) is therefore confirmed by a fresh answer
// in which its row is gone, as it is by one in which it reads not installed.
// Kaldırılan ve burada kurulamayan programın satırı yanıtta yoktur; bu da
// kaldırmayı doğrular.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import ts from 'typescript';

const source = readFileSync(new URL('../src/components/ComponentOperation.tsx', import.meta.url), 'utf8');
const start = source.indexOf('function snapshotConfirmsTerminalOperation(');
const end = source.indexOf('interface VerifiedMailProfileResult');
assert.ok(start > 0 && end > start, 'the confirmation is where this test reads it');
const module = 'const decodeVerifiedMailProfileResult = () => null;\n'
  + ts.transpileModule(source.slice(start, end), { compilerOptions: { module: ts.ModuleKind.ES2022, target: ts.ScriptTarget.ES2020 } }).outputText
  + '\nexport { snapshotConfirmsTerminalOperation };';
const { snapshotConfirmsTerminalOperation: confirms } = await import('data:text/javascript;base64,' + Buffer.from(module).toString('base64'));

const finished = '2026-12-19T10:00:00Z';
const snapshot = (services) => ({ services, profiles: [], dns_identity_ready: true, scanned_at: '2026-12-19T10:00:05Z' });
const removal = { kind: 'service_remove_together', service_id: 'exim', status: 'succeeded', started_at: '2026-12-19T09:59:00Z', finished_at: finished };

test('a removal is confirmed when the removed row reads not installed or is no longer listed', () => {
  assert.equal(confirms(snapshot([{ id: 'exim', is_installed: false }]), removal), true);
  assert.equal(confirms(snapshot([{ id: 'postfix', is_installed: false }]), removal), true, 'Exim is gone from the list');
  assert.equal(confirms(snapshot([{ id: 'exim', is_installed: true }]), removal), false, 'still installed');
  assert.equal(confirms(snapshot([{ id: 'exim', is_installed: null }]), removal), false, 'not looked at');
});

test('an install is still confirmed only by its own installed row', () => {
  const install = { ...removal, kind: 'service_install', service_id: 'nginx' };
  assert.equal(confirms(snapshot([]), install), false);
  assert.equal(confirms(snapshot([{ id: 'nginx', is_installed: true }]), install), true);
});
