// SPDX-License-Identifier: MPL-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, mkdirSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = fileURLToPath(new URL('../', import.meta.url));

function setupRelevanceProject(t) {
  const base = mkdtempSync(join(tmpdir(), 'fs-relv-'));
  t.after(() => rmSync(base, { recursive: true, force: true }));
  const home = join(base, 'store');
  const loja = join(base, 'loja');
  mkdirSync(join(loja, 'src'), { recursive: true });
  for (const f of ['carrinho.js', 'confirmacao.js', 'frete.js', 'rodape.js', 'cupom.js']) {
    writeFileSync(join(loja, 'src', f), `// ${f}`);
  }
  const ok = (...args) => {
    const res = spawnSync(process.execPath, [join(ROOT, 'firesymbio.mjs'), ...args], {
      cwd: base, encoding: 'utf8', env: { ...process.env, FIRESYMBIO_HOME: home },
    });
    assert.equal(res.status, 0, res.stderr || res.stdout);
    return res.stdout;
  };
  ok('init', 'loja', loja);
  ok('decide', 'loja', 'Descontar estoque ao adicionar no carrinho',
    '--why', 'Regra antiga', '--tags', 'carrinho,estoque', '--ref', 'src/carrinho.js');
  ok('decide', 'loja', 'Descontar só itens confirmados no carrinho',
    '--why', 'Preservar adições posteriores', '--tags', 'carrinho,desconto',
    '--ref', 'src/carrinho.js', '--replaces', 'DEC-001');
  ok('decide', 'loja', 'Processar cada confirmação de carrinho apenas uma vez',
    '--why', 'Evitar duplicidade', '--tags', 'carrinho,confirmacao', '--ref', 'src/confirmacao.js');
  ok('decide', 'loja', 'Calcular frete somente no fechamento do pedido',
    '--why', 'Evitar lentidão na navegação', '--tags', 'frete,checkout', '--ref', 'src/frete.js');
  ok('decide', 'loja', 'Manter rodapé estático sem scripts externos',
    '--why', 'Preservar privacidade e desempenho', '--tags', 'rodape,layout', '--ref', 'src/rodape.js');
  ok('decide', 'loja', 'Validar desconto de cupom promocional no servidor',
    '--why', 'Impedir fraude no cliente', '--tags', 'cupom,desconto,seguranca', '--ref', 'src/cupom.js');

  ok('alias', 'loja', 'carrinho', 'cesta,cart');
  ok('alias', 'loja', 'rodape', 'footer');
  ok('alias', 'loja', 'frete', 'entrega,shipping');
  ok('alias', 'loja', 'confirmacao', 'confirmation');
  return { ok };
}

test('project aliases recover PT/EN synonyms while --no-aliases isolates baseline', (t) => {
  const { ok } = setupRelevanceProject(t);

  const withoutAlias = JSON.parse(ok('context', 'loja', 'Fix cart confirmation', '--no-aliases', '--format', 'json'));
  assert.deepEqual(withoutAlias.selectedIds, []);

  const withAlias = JSON.parse(ok('context', 'loja', 'Fix cart confirmation', '--format', 'json'));
  assert.deepEqual(withAlias.selectedIds.sort(), ['DEC-002', 'DEC-003']);
  assert.match(withAlias.output, /aliases=/);

  const synPt = JSON.parse(ok('context', 'loja', 'Ajustar cesta de compras', '--format', 'json'));
  assert.deepEqual(synPt.selectedIds.sort(), ['DEC-002', 'DEC-003']);

  const footerEn = JSON.parse(ok('context', 'loja', 'Adjust footer layout', '--format', 'json'));
  assert.deepEqual(footerEn.selectedIds, ['DEC-005']);

  const shippingEn = JSON.parse(ok('context', 'loja', 'Update shipping calculation', '--format', 'json'));
  assert.deepEqual(shippingEn.selectedIds, ['DEC-004']);
});

test('handles ambiguity deterministically and rejects false-positive near-terms and superseded rules', (t) => {
  const { ok } = setupRelevanceProject(t);

  const ambiguous = JSON.parse(ok('context', 'loja', 'Revisar regra de desconto', '--format', 'json'));
  assert.deepEqual(ambiguous.selectedIds.sort(), ['DEC-002', 'DEC-006']);
  assert.ok(!ambiguous.selectedIds.includes('DEC-001'));

  const nearTerm1 = JSON.parse(ok('context', 'loja', 'Rodar testes automatizados', '--format', 'json'));
  assert.deepEqual(nearTerm1.selectedIds, []);

  const nearTerm2 = JSON.parse(ok('context', 'loja', 'Validar conta bancária', '--format', 'json'));
  assert.deepEqual(nearTerm2.selectedIds, []);

  const supersededOnly = JSON.parse(ok('context', 'loja', 'Atualizar estoque inicial', '--format', 'json'));
  assert.deepEqual(supersededOnly.selectedIds, []);

  const noMatch = JSON.parse(ok('context', 'loja', 'Exportar trilha sonora em WAV', '--format', 'json'));
  assert.deepEqual(noMatch.selectedIds, []);
});
