// SPDX-License-Identifier: MPL-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, mkdirSync, writeFileSync, readFileSync, readdirSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('../', import.meta.url));

function setup(t) {
  const dir = mkdtempSync(join(tmpdir(), 'fs-legacy-'));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const pasta = join(dir, 'Ação e testes');
  mkdirSync(pasta);
  writeFileSync(join(pasta, 'package.json'), '{}');
  writeFileSync(join(pasta, '.env'), 'segredo-ficticio');
  const v1Sample = join(dir, 'primeira-rodada.json');
  writeFileSync(v1Sample, JSON.stringify({
    version: 1,
    project: 'Projeto Sintético v1',
    goal: 'Avaliar retomada sem histórico da conversa.',
    limits: 'Somente leitura em pasta temporária isolada.',
    criteria: 'Simular dois projetos fictícios e verificar isolamento.',
    history: 'A interface principal deve ser o terminal.',
  }, null, 2));
  const run = (...args) => spawnSync(process.execPath, [join(root, 'firesymbio.mjs'), ...args], {
    cwd: pasta,
    encoding: 'utf8',
    env: { ...process.env, FIRESYMBIO_HOME: join(dir, 'dados') },
  });
  const ok = (...args) => {
    const r = run(...args);
    assert.equal(r.status, 0, r.stderr);
    return r.stdout;
  };
  return { ok, run, pasta, v1Sample };
}

test('raiz com espaços e acentos, sem escrita ou exposição de .env', (t) => {
  const { ok, pasta } = setup(t);
  const info = JSON.parse(ok('analisar', pasta));
  assert.deepEqual(info, { nome: 'Ação e testes', indicios: ['Node.js'], guias: [] });
  ok('iniciar', 'a', pasta);
  assert.deepEqual(readdirSync(pasta).sort(), ['.env', 'package.json']);
  assert.equal(readFileSync(join(pasta, '.env'), 'utf8'), 'segredo-ficticio');
});

test('contextos separados e histórico preservado', (t) => {
  const { ok } = setup(t);
  for (const id of ['loja-leg', 'rpg-leg']) {
    ok('iniciar', id, '--projeto', id, '--objetivo', 'Conferir', '--criterios', 'Explicar o fluxo');
  }
  ok('registrar', 'rpg-leg', 'Confirmar regra de turnos');
  ok('atualizar', 'rpg-leg', '--objetivo', 'Planejar');
  assert.match(ok('gerar', 'rpg-leg'), /turnos/);
  assert.doesNotMatch(ok('gerar', 'loja-leg'), /turnos/);
});

test('importação v1, troca de modo e retorno à leitura', (t) => {
  const { ok, v1Sample } = setup(t);
  ok('importar', 'base', v1Sample);
  assert.match(ok('gerar', 'base', '--modo', 'revisar'), /\| revisar/);
  assert.match(ok('gerar', 'base'), /\| planejar/);
  assert.equal(JSON.parse(ok('contexto', 'base')).version, 1);
});

test('impede sobrescrita, caminhos indevidos, contexto incompleto e argumentos inválidos', (t) => {
  const { ok, run } = setup(t);
  ok('iniciar', 'base');
  const invalidCalls = [
    ['iniciar', 'base'],
    ['iniciar', '../fora'],
    ['gerar', 'base'],
    ['gerar', 'base', '--modo', 'x'],
    ['importar', 'novo', 'package.json'],
    ['atualizar', 'base', '--modo', 'revisar'],
  ];
  for (const args of invalidCalls) {
    assert.equal(run(...args).status, 1, `Expected failure for: ${args.join(' ')}`);
  }
});
