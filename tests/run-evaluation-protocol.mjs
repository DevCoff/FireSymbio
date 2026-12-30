// SPDX-License-Identifier: MPL-2.0
import { spawnSync } from 'node:child_process';
import { mkdtempSync, mkdirSync, readFileSync, unlinkSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = fileURLToPath(new URL('../', import.meta.url));
const DEFAULT_PROTOCOL_PATH = join(ROOT, 'docs', 'evidence', 'independent-protocol.json');

function resolveProtocolPath() {
  const idx = process.argv.indexOf('--protocol');
  if (idx !== -1 && process.argv[idx + 1]) return process.argv[idx + 1];
  return DEFAULT_PROTOCOL_PATH;
}

function resolveBinary() {
  if (process.env.FIRESYMBIO_BIN) return { bin: process.env.FIRESYMBIO_BIN, prefix: [] };
  const ext = process.platform === 'win32' ? '.exe' : '';
  return { bin: join(ROOT, 'dist', `firesymbio${ext}`), prefix: [] };
}

function runCmd(runner, home, cwd, args) {
  const res = spawnSync(runner.bin, [...runner.prefix, ...args], {
    cwd, encoding: 'utf8', env: { ...process.env, FIRESYMBIO_HOME: home },
  });
  return { status: res.status, stdout: (res.stdout || '').trimEnd(), stderr: (res.stderr || '').trimEnd() };
}

function seedDomain(base, home, runner, domain) {
  const dir = join(base, domain.id);
  mkdirSync(dir, { recursive: true });
  writeFileSync(join(dir, 'README.md'), domain.readme);
  writeFileSync(join(dir, 'AGENTS.md'), domain.agents);
  for (const rel of domain.files) {
    const full = join(dir, rel);
    mkdirSync(join(full, '..'), { recursive: true });
    writeFileSync(full, `// synthetic ${rel}\n`);
  }
  const mustOk = (args) => {
    const r = runCmd(runner, home, base, args);
    if (r.status !== 0) throw new Error(`Setup failed (${args.join(' ')}): ${r.stderr}`);
  };
  mustOk(['init', domain.id, dir]);
  for (const d of domain.decisions) {
    const args = ['decide', domain.id, d.summary, '--why', d.why, '--tags', d.tags, '--ref', d.ref];
    if (d.replaces) args.push('--replaces', d.replaces);
    mustOk(args);
  }
  for (const [term, list] of Object.entries(domain.aliases || {})) {
    mustOk(['alias', domain.id, term, list.join(',')]);
  }
  for (const delRel of domain.deleteAfterSeed || []) unlinkSync(join(dir, delRel));
  return JSON.parse(readFileSync(join(home, 'projects', `${domain.id}.json`), 'utf8'));
}

function buildBaselines(domain, stored) {
  const readmeAgents = `${domain.readme}\n${domain.agents}`;
  const fullHistory = stored.decisions
    .map((d) => `[${d.id}] (${d.status}) ${d.decision} — ${d.why} (${d.refs.join(', ')})`)
    .join('\n');
  const manualMd = [
    `# Decisions — ${domain.id}`,
    ...stored.decisions
      .filter((d) => d.status === 'active')
      .map((d) => `- [${d.id}] ${d.decision} (${d.refs.join(', ')})`),
  ].join('\n');
  return { noContext: '', readmeAgents, fullHistory, manualMd };
}

function scoreSelected(selectedIds, expected) {
  const recovered = expected.filter((id) => selectedIds.includes(id)).length;
  const irrelevant = selectedIds.filter((id) => !expected.includes(id)).length;
  const omitted = expected.length - recovered;
  return { recovered, expected: expected.length, irrelevant, omitted };
}

function summarizeSplit(rows) {
  const acc = rows.reduce((s, r) => {
    s.recovered += r.firesymbio.recovered;
    s.expected += r.firesymbio.expected;
    s.irrelevant += r.firesymbio.irrelevant;
    s.omitted += r.firesymbio.omitted;
    s.brokenExpected += r.expectBrokenRef ? 1 : 0;
    s.brokenFlagged += r.expectBrokenRef && r.firesymbio.brokenRefFlagged ? 1 : 0;
    s.chars.readmeAgents += r.baselineChars.readmeAgents;
    s.chars.fullHistory += r.baselineChars.fullHistory;
    s.chars.manualMd += r.baselineChars.manualMd;
    s.chars.firesymbio += r.firesymbio.chars;
    return s;
  }, {
    tasks: rows.length, recovered: 0, expected: 0, irrelevant: 0, omitted: 0,
    brokenExpected: 0, brokenFlagged: 0,
    chars: { readmeAgents: 0, fullHistory: 0, manualMd: 0, firesymbio: 0 },
  });
  const returned = acc.recovered + acc.irrelevant;
  acc.precision = returned ? Number((acc.recovered / returned).toFixed(3)) : 1;
  acc.recall = acc.expected ? Number((acc.recovered / acc.expected).toFixed(3)) : 1;
  return acc;
}

function main() {
  const includeBlind = process.argv.includes('--include-blind');
  const protocolPath = resolveProtocolPath();
  const protocol = JSON.parse(readFileSync(protocolPath, 'utf8'));
  const runner = resolveBinary();
  const base = mkdtempSync(join(tmpdir(), 'fs-eval-'));
  const home = join(base, 'store');
  try {
    const stores = {};
    const baselines = {};
    for (const [key, domain] of Object.entries(protocol.domains)) {
      stores[key] = seedDomain(base, home, runner, domain);
      baselines[key] = buildBaselines(domain, stores[key]);
    }
    const tasks = protocol.tasks.filter((t) => includeBlind || t.split === 'public');
    const rows = tasks.map((task) => {
      const dom = protocol.domains[task.domain];
      const baseText = baselines[task.domain];
      const res = runCmd(runner, home, base, ['context', dom.id, task.prompt, '--max-chars', '1500', '--format', 'json']);
      if (res.status !== 0) throw new Error(`Context failed on ${task.id}: ${res.stderr}`);
      const parsed = JSON.parse(res.stdout);
      const metrics = scoreSelected(parsed.selectedIds, task.expected);
      return {
        id: task.id, split: task.split, domain: task.domain, category: task.category,
        prompt: task.prompt, expectBrokenRef: task.expectBrokenRef,
        baselineChars: {
          noContext: baseText.noContext.length,
          readmeAgents: baseText.readmeAgents.length,
          fullHistory: baseText.fullHistory.length,
          manualMd: baseText.manualMd.length,
        },
        firesymbio: {
          ...metrics,
          selectedIds: parsed.selectedIds,
          brokenRefFlagged: parsed.brokenRefIds.length > 0,
          chars: parsed.charCount,
        },
      };
    });
    const publicRows = rows.filter((r) => r.split === 'public');
    const blindRows = rows.filter((r) => r.split === 'blind');
    console.log(JSON.stringify({
      protocolVersion: protocol.protocolVersion,
      includeBlind,
      summary: {
        public: summarizeSplit(publicRows),
        ...(includeBlind ? { blind: summarizeSplit(blindRows) } : {}),
      },
      tasks: rows,
    }, null, 2));
  } finally {
    rmSync(base, { recursive: true, force: true });
  }
}

main();
