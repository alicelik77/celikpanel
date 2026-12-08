// alpha.159: the PostgreSQL clusters card with a running cluster that has no
// database besides the system's. The Agent's answer reaches the Panel in gob,
// which carries no empty list, so an older Panel writes "databases":null (and
// null for an empty offers or moves list, or a port preview without
// sessions). Missing or null is read as an empty list; a value that is not a
// list is still refused, so the card never shows a made-up answer.
// Boş liste null ya da eksik gelirse boş sayılır; liste olmayan değer reddedilir.
import assert from 'node:assert/strict';
import test from 'node:test';
import { decodePGClusters, decodePGPortPreview } from '../src/lib/pgClusters.ts';

const cluster = (databases) => ({
  version: '16', name: 'lab2', port: 5433, configured_port: 5433, status: 'online', online: true,
  data_directory: '/var/lib/postgresql/16/lab2', config_path: '/etc/postgresql/16/lab2/postgresql.conf',
  ...(databases === 'missing' ? {} : { databases }), databases_known: true,
});
const answer = (fields) => ({ state: 'read', supported: true, next_port: 5434, used_ports: [5432, 5433], creates_cluster: true, repository_on: false, clusters: [cluster(['shop'])], offers: [], records: {}, unplaced: [], mismatches: [], moves: [], ...fields });

test('a cluster whose databases come as null or not at all is read with an empty list', () => {
  for (const databases of [null, 'missing', []]) {
    const decoded = decodePGClusters(answer({ clusters: [cluster(['shop']), cluster(databases)] }));
    assert.equal(decoded.clusters.length, 2, String(databases));
    assert.deepEqual(decoded.clusters[1].databases, [], String(databases));
    assert.deepEqual(decoded.clusters[0].databases, ['shop']);
  }
});

test('empty clusters, offers and moves lists that come as null or not at all are empty', () => {
  for (const missing of [null, undefined]) {
    const decoded = decodePGClusters(answer({ clusters: missing, offers: missing, moves: missing }));
    assert.deepEqual([decoded.clusters, decoded.offers, decoded.moves], [[], [], []]);
  }
});

test('a value that is not a list is still refused', () => {
  assert.throws(() => decodePGClusters(answer({ clusters: [cluster('shop')] })), /shape/);
  assert.throws(() => decodePGClusters(answer({ offers: {} })), /shape/);
  assert.throws(() => decodePGClusters(answer({ moves: 'none' })), /shape/);
  assert.throws(() => decodePGClusters({ ...answer({}), state: 'unknown' }), /shape/);
});

test('a port preview of a cluster without sessions is read', () => {
  const preview = { config_path: '/etc/postgresql/16/lab2/postgresql.conf', config_sha256: 'a'.repeat(64), line_before: 'port = 5433', line_after: 'port = 5440', from: 5433, to: 5440, sessions_known: true };
  for (const sessions of [null, undefined]) {
    assert.deepEqual(decodePGPortPreview({ state: 'read', preview: { ...preview, sessions }, records: [] }).preview.sessions, []);
  }
  assert.throws(() => decodePGPortPreview({ state: 'read', preview: { ...preview, sessions: 'none' }, records: [] }), /shape/);
});
