// SPDX-License-Identifier: MPL-2.0
import assert from 'node:assert/strict';
import { existsSync, mkdirSync, mkdtempSync, realpathSync, rmSync, symlinkSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';
import { renderContextResult, runeLength } from '../src/format-context.mjs';
import { resolveConfinedPath, validateProtocol } from './protocol-guard.mjs';
import { runProtocolEvaluation } from './run-evaluation-protocol.mjs';

function makeValidProtocol(overrides = {}) {
  return {
    protocolVersion: '1.0.0',
    domains: {
      demo: {
        id: 'demo-app',
        readme: '# Demo 🚀\nAção café e\u0301 Кириллица 日本語\n',
        agents: '# AGENTS 🔒\nOffline only.\n',
        files: ['src/app.js'],
        deleteAfterSeed: [],
        aliases: { cache: ['кэш'] },
        decisions: [{
          summary: 'Manter cache 🚀 com ação e\u0301 Кириллица 日本語',
          why: 'Consistência Unicode 🔥',
          tags: 'cache,unicode',
          ref: 'src/app.js',
        }],
      },
    },
    tasks: [{
      id: 'T01', split: 'public', domain: 'demo', category: 'unicode',
      prompt: 'Verificar cache 🚀', expected: ['DEC-001'], expectBrokenRef: false,
    }],
    ...overrides,
  };
}

test('rejects malicious traversal, reserved IDs, duplicates and undeclared deletes without side effects', () => {
  const scratch = mkdtempSync(join(tmpdir(), 'fs-proto-sec-'));
  const sentinel = join(scratch, 'sentinel.txt');
  writeFileSync(sentinel, 'do-not-delete');
  const writeProto = (name, obj) => {
    const p = join(scratch, name);
    writeFileSync(p, JSON.stringify(obj));
    return p;
  };
  try {
    const badCases = [
      ['bad-id.json', makeValidProtocol({ domains: { d: { ...makeValidProtocol().domains.demo, id: '../escape' } } })],
      ['store-id.json', makeValidProtocol({ domains: { d: { ...makeValidProtocol().domains.demo, id: 'store' } } })],
      ['dup-id.json', makeValidProtocol({
        domains: {
          a: { ...makeValidProtocol().domains.demo, id: 'same-id' },
          b: { ...makeValidProtocol().domains.demo, id: 'SAME-ID' },
        },
      })],
      ['file-traversal.json', makeValidProtocol({ domains: { demo: { ...makeValidProtocol().domains.demo, files: ['../../evil.txt'] } } })],
      ['envrc-file.json', makeValidProtocol({ domains: { demo: { ...makeValidProtocol().domains.demo, files: ['.envrc'] } } })],
      ['delete-traversal.json', makeValidProtocol({ domains: { demo: { ...makeValidProtocol().domains.demo, deleteAfterSeed: ['../../sentinel.txt'] } } })],
      ['delete-undeclared.json', makeValidProtocol({ domains: { demo: { ...makeValidProtocol().domains.demo, deleteAfterSeed: ['src/other.js'] } } })],
      ['dup-task.json', makeValidProtocol({ tasks: [makeValidProtocol().tasks[0], makeValidProtocol().tasks[0]] })],
      ['bad-maxchars-low.json', makeValidProtocol({ tasks: [{ ...makeValidProtocol().tasks[0], maxChars: 50 }] })],
      ['bad-maxchars-str.json', makeValidProtocol({ tasks: [{ ...makeValidProtocol().tasks[0], maxChars: '200' }] })],
      ['bad-schema.json', { protocolVersion: 123, domains: {}, tasks: [] }],
    ];
    for (const [name, payload] of badCases) {
      const p = writeProto(name, payload);
      assert.throws(() => runProtocolEvaluation(p, false), `Expected rejection for ${name}`);
    }
    assert.equal(existsSync(sentinel), true, 'sentinel file outside temp must remain untouched');
  } finally {
    rmSync(scratch, { recursive: true, force: true });
  }
});

test('blocks symlink or junction escapes inside evaluation domain root', () => {
  const scratch = mkdtempSync(join(tmpdir(), 'fs-proto-link-'));
  const domainDir = join(scratch, 'domain');
  const outsideDir = join(scratch, 'outside');
  mkdirSync(domainDir, { recursive: true });
  mkdirSync(outsideDir, { recursive: true });
  const linkPath = join(domainDir, 'linked');
  try {
    symlinkSync(outsideDir, linkPath, process.platform === 'win32' ? 'junction' : 'dir');
    assert.throws(
      () => resolveConfinedPath(realpathSync(domainDir), 'linked/target.txt'),
      /symlink|junction|outside/i,
    );
  } finally {
    rmSync(scratch, { recursive: true, force: true });
  }
});

test('measures Unicode code points uniformly across baselines and FireSymbio output', () => {
  const scratch = mkdtempSync(join(tmpdir(), 'fs-proto-uni-'));
  const protoPath = join(scratch, 'unicode-protocol.json');
  const proto = makeValidProtocol();
  validateProtocol(proto);
  writeFileSync(protoPath, JSON.stringify(proto));
  try {
    const out = runProtocolEvaluation(protoPath, false);
    const row = out.tasks[0];
    assert.equal(out.charMetric, 'unicode-code-points');
    const dom = proto.domains.demo;
    const expectedReadmeAgents = runeLength(`${dom.readme}\n${dom.agents}`);
    assert.equal(row.baselineChars.readmeAgents, expectedReadmeAgents);
    assert.ok(row.baselineChars.readmeAgents < `${dom.readme}\n${dom.agents}`.length, 'emojis must count as 1 code point, not 2 UTF-16 units');
    assert.ok(row.baselineChars.fullHistory > 0);
    assert.ok(row.baselineChars.manualMd > 0);
    assert.deepEqual(row.firesymbio.selectedIds, ['DEC-001']);
    assert.equal(row.maxChars, 1500);
    assert.equal(row.firesymbio.status, 'complete');

    // Per-task tight budget (maxChars: 200) is honored and bounded.
    const budgetedPath = join(scratch, 'budgeted-protocol.json');
    const budgeted = makeValidProtocol({ tasks: [{ ...proto.tasks[0], maxChars: 200 }] });
    writeFileSync(budgetedPath, JSON.stringify(budgeted));
    const budOut = runProtocolEvaluation(budgetedPath, false);
    assert.equal(budOut.tasks[0].maxChars, 200);
    assert.ok(budOut.tasks[0].firesymbio.chars <= 200);
    assert.deepEqual(budOut.tasks[0].firesymbio.selectedIds, ['DEC-001']);

    // Verify JS formatter never cuts emoji surrogate pairs in headers.
    const rendered = renderContextResult({
      id: 'demo-app', task: '🚀'.repeat(90), activeCount: 0, supersededCount: 0, candidates: [],
    }, 140, false);
    assert.ok(runeLength(rendered.text) <= 140);
    assert.equal(rendered.text.includes('\uFFFD'), false);
  } finally {
    rmSync(scratch, { recursive: true, force: true });
  }
});
