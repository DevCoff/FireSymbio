// SPDX-License-Identifier: MPL-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import {
  mkdtempSync, mkdirSync, writeFileSync, readFileSync,
  readdirSync, rmSync, unlinkSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = fileURLToPath(new URL('../', import.meta.url));

function snapshotDir(dir) {
  const entries = readdirSync(dir, { withFileTypes: true }).sort((a, b) => a.name.localeCompare(b.name));
  return entries.map((e) => {
    const full = join(dir, e.name);
    if (e.isDirectory()) return { name: e.name, children: snapshotDir(full) };
    return { name: e.name, content: readFileSync(full, 'utf8') };
  });
}

function createHarness(t) {
  const base = mkdtempSync(join(tmpdir(), 'fs-poc-'));
  t.after(() => rmSync(base, { recursive: true, force: true }));
  const home = join(base, 'store');
  const loja = join(base, 'Loja Ação e Café');
  const rpg = join(base, 'RPG Sintético');
  mkdirSync(join(loja, 'src'), { recursive: true });
  mkdirSync(join(rpg, 'src'), { recursive: true });
  writeFileSync(join(loja, 'package.json'), '{}');
  writeFileSync(join(loja, 'src', 'carrinho.js'), '// carrinho');
  writeFileSync(join(loja, 'src', 'confirmação.js'), '// confirmacao');
  writeFileSync(join(loja, 'src', 'rodapé página.js'), '// rodape');
  writeFileSync(join(rpg, 'go.mod'), 'module synthetic/rpg\n');
  writeFileSync(join(rpg, 'src', 'turnos.go'), '// turnos');

  const run = (...args) => spawnSync(process.execPath, [join(ROOT, 'firesymbio.mjs'), ...args], {
    cwd: base,
    encoding: 'utf8',
    env: { ...process.env, FIRESYMBIO_HOME: home },
  });
  const ok = (...args) => {
    const res = run(...args);
    assert.equal(res.status, 0, res.stderr || res.stdout);
    return res.stdout;
  };
  return { base, home, loja, rpg, run, ok };
}

test('isolates loja and rpg without Git and never mutates analyzed folders', (t) => {
  const { loja, rpg, ok, run } = createHarness(t);
  const lojaBefore = snapshotDir(loja);
  const rpgBefore = snapshotDir(rpg);

  ok('init', 'loja', loja);
  ok('init', 'rpg', rpg);
  assert.equal(run('init', 'loja', loja).status, 1);

  ok('decide', 'loja', 'Descontar só itens confirmados', '--why', 'Preservar adições posteriores',
    '--tags', 'carrinho,checkout', '--ref', 'src/carrinho.js');
  ok('decide', 'loja', 'Manter rodapé sem scripts de checkout', '--why', 'Preservar desempenho',
    '--tags', 'rodapé,layout', '--ref', 'src/rodapé página.js');
  ok('decide', 'rpg', 'Resolver turnos por iniciativa fixa', '--why', 'Garantir previsibilidade',
    '--tags', 'turnos,combate', '--ref', 'src/turnos.go');

  const rpgCtx = ok('context', 'rpg', 'Revisar regra de turnos');
  assert.match(rpgCtx, /DEC-001/);
  assert.doesNotMatch(rpgCtx, /carrinho|rodapé/i);

  const lojaFooter = ok('context', 'loja', 'Ajustar rodape da pagina');
  assert.match(lojaFooter, /DEC-002/);
  assert.doesNotMatch(lojaFooter, /DEC-001/);

  assert.deepEqual(snapshotDir(loja), lojaBefore);
  assert.deepEqual(snapshotDir(rpg), rpgBefore);
});

test('replaces decision in same project, preserves history, excludes superseded', (t) => {
  const { home, loja, rpg, ok, run } = createHarness(t);
  ok('init', 'loja', loja);
  ok('init', 'rpg', rpg);
  ok('decide', 'loja', 'Descontar estoque ao adicionar item', '--why', 'Regra inicial',
    '--tags', 'carrinho', '--ref', 'src/carrinho.js');
  ok('decide', 'loja', 'Descontar só itens confirmados', '--why', 'Preservar adições posteriores',
    '--tags', 'carrinho', '--ref', 'src/carrinho.js', '--replaces', 'DEC-001');

  assert.equal(run('decide', 'loja', 'Duplicada', '--why', 'Teste', '--replaces', 'DEC-001').status, 1);
  assert.equal(run('decide', 'rpg', 'Cruzar projeto', '--why', 'Inválido', '--replaces', 'DEC-001').status, 1);

  const stored = JSON.parse(readFileSync(join(home, 'projects', 'loja.json'), 'utf8'));
  assert.equal(stored.decisions.length, 2);
  assert.equal(stored.decisions[0].status, 'superseded');
  assert.equal(stored.decisions[0].supersededBy, 'DEC-002');

  const out = ok('context', 'loja', 'Corrigir carrinho');
  assert.match(out, /DEC-002/);
  assert.doesNotMatch(out, /DEC-001/);
});

test('detects broken refs in check (exit 2) and flags them in context without mutating store', (t) => {
  const { home, loja, ok, run } = createHarness(t);
  ok('init', 'loja', loja);
  ok('decide', 'loja', 'Processar confirmação uma vez', '--why', 'Idempotência',
    '--tags', 'carrinho,confirmação', '--ref', 'src/confirmação.js');

  const okCheck = run('check', 'loja');
  assert.equal(okCheck.status, 0);
  assert.match(okCheck.stdout, /does not prove/i);

  unlinkSync(join(loja, 'src', 'confirmação.js'));
  const storeBefore = readFileSync(join(home, 'projects', 'loja.json'), 'utf8');

  const failCheck = run('check', 'loja');
  assert.equal(failCheck.status, 2);
  assert.match(failCheck.stdout, /missing/);
  assert.equal(readFileSync(join(home, 'projects', 'loja.json'), 'utf8'), storeBefore);

  const ctx = ok('context', 'loja', 'Corrigir confirmacao');
  assert.match(ctx, /UNVERIFIED: BROKEN REF/);
  assert.match(ctx, /do not treat as valid/);
});

test('enforces --max-chars without mid-decision cuts and reports no-match and v1 isolation', (t) => {
  const { base, home, loja, ok } = createHarness(t);
  ok('init', 'loja', loja);
  for (let i = 1; i <= 4; i += 1) {
    ok('decide', 'loja', `Regra de carrinho número ${i} para validar limite de saída`,
      '--why', `Motivo detalhado número ${i} para garantir bloco completo`,
      '--tags', 'carrinho', '--ref', 'src/carrinho.js');
  }

  const capped = ok('context', 'loja', 'Corrigir carrinho', '--max-chars', '420');
  assert.ok(capped.trimEnd().length <= 420, `Exceeded cap: ${capped.length}`);
  assert.match(capped, /DEC-001 \[ACTIVE\]/);
  assert.match(capped, /Matched: tags=carrinho/);
  assert.match(capped, /Omitted \(budget\): 3 \[DEC-002, DEC-003, DEC-004\]/);
  assert.doesNotMatch(capped, /DEC-002 \[ACTIVE\]|DEC-003 \[ACTIVE\]/);

  const noMatch = ok('context', 'loja', 'Exportar trilha sonora em WAV');
  assert.match(noMatch, /No matching active decisions/);

  const v1File = join(base, 'old-v1.json');
  writeFileSync(v1File, JSON.stringify({
    version: 1, project: 'Legado', goal: 'G', limits: 'L', criteria: 'C',
    history: 'SEGREDO_HISTORICO_V1_NAO_DESPEJAR',
  }));
  ok('importar', 'legado', v1File);
  const v1Before = readFileSync(join(home, 'legado.json'), 'utf8');
  const v1Ctx = ok('context', 'legado', 'Qualquer tarefa');
  assert.doesNotMatch(v1Ctx, /SEGREDO_HISTORICO_V1_NAO_DESPEJAR/);
  assert.match(v1Ctx, /Legacy v1 exists/);
  assert.equal(readFileSync(join(home, 'legado.json'), 'utf8'), v1Before);
});
