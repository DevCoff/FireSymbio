// SPDX-License-Identifier: MPL-2.0
import { spawnSync } from 'node:child_process';
import { mkdtempSync, mkdirSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = fileURLToPath(new URL('../', import.meta.url));

const CASES = [
  { category: 'pt-direto', task: 'Corrigir confirmação do carrinho', expected: ['DEC-002', 'DEC-003'] },
  { category: 'pt-direto', task: 'Ajustar rodapé da página', expected: ['DEC-005'] },
  { category: 'en-cross', task: 'Fix cart confirmation', expected: ['DEC-002', 'DEC-003'] },
  { category: 'en-cross', task: 'Adjust footer layout', expected: ['DEC-005'] },
  { category: 'en-cross', task: 'Update shipping calculation', expected: ['DEC-004'] },
  { category: 'sinonimo', task: 'Ajustar cesta de compras', expected: ['DEC-002', 'DEC-003'] },
  { category: 'sinonimo', task: 'Alterar entrega do pedido', expected: ['DEC-004'] },
  { category: 'ambiguidade', task: 'Revisar regra de desconto', expected: ['DEC-002', 'DEC-006'] },
  { category: 'termo-semelhante', task: 'Validar conta bancária', expected: [] },
  { category: 'termo-semelhante', task: 'Rodar testes automatizados', expected: [] },
  { category: 'substituida', task: 'Atualizar estoque inicial', expected: [] },
  { category: 'sem-match', task: 'Exportar trilha sonora em WAV', expected: [] },
];

function seedProject(base, run) {
  const loja = join(base, 'loja');
  mkdirSync(join(loja, 'src'), { recursive: true });
  for (const f of ['carrinho.js', 'confirmacao.js', 'frete.js', 'rodape.js', 'cupom.js']) {
    writeFileSync(join(loja, 'src', f), `// ${f}`);
  }
  run('init', 'loja', loja);
  run('decide', 'loja', 'Descontar estoque ao adicionar no carrinho',
    '--why', 'Regra antiga', '--tags', 'carrinho,estoque', '--ref', 'src/carrinho.js');
  run('decide', 'loja', 'Descontar só itens confirmados no carrinho',
    '--why', 'Preservar adições posteriores', '--tags', 'carrinho,desconto',
    '--ref', 'src/carrinho.js', '--replaces', 'DEC-001');
  run('decide', 'loja', 'Processar cada confirmação de carrinho apenas uma vez',
    '--why', 'Evitar duplicidade', '--tags', 'carrinho,confirmacao', '--ref', 'src/confirmacao.js');
  run('decide', 'loja', 'Calcular frete somente no fechamento do pedido',
    '--why', 'Evitar lentidão na navegação', '--tags', 'frete,checkout', '--ref', 'src/frete.js');
  run('decide', 'loja', 'Manter rodapé estático sem scripts externos',
    '--why', 'Preservar privacidade e desempenho', '--tags', 'rodape,layout', '--ref', 'src/rodape.js');
  run('decide', 'loja', 'Validar desconto de cupom promocional no servidor',
    '--why', 'Impedir fraude no cliente', '--tags', 'cupom,desconto,seguranca', '--ref', 'src/cupom.js');

  run('alias', 'loja', 'carrinho', 'cesta,cart');
  run('alias', 'loja', 'rodape', 'footer');
  run('alias', 'loja', 'frete', 'entrega,shipping');
  run('alias', 'loja', 'confirmacao', 'confirmation');
}

function evalSelection(selectedIds, expected) {
  const recovered = expected.filter((id) => selectedIds.includes(id)).length;
  const irrelevant = selectedIds.filter((id) => !expected.includes(id)).length;
  const omitted = expected.length - recovered;
  return { selectedIds, recovered, expected: expected.length, irrelevant, omitted };
}

function summarize(rows, key) {
  const totals = rows.reduce((acc, r) => {
    acc.recovered += r[key].recovered;
    acc.expected += r[key].expected;
    acc.irrelevant += r[key].irrelevant;
    acc.omitted += r[key].omitted;
    return acc;
  }, { recovered: 0, expected: 0, irrelevant: 0, omitted: 0 });
  const returned = totals.recovered + totals.irrelevant;
  totals.precision = returned ? Number((totals.recovered / returned).toFixed(3)) : 1;
  totals.recall = totals.expected ? Number((totals.recovered / totals.expected).toFixed(3)) : 1;
  return totals;
}

function main() {
  const base = mkdtempSync(join(tmpdir(), 'fs-relbench-'));
  const home = join(base, 'store');
  const run = (...args) => {
    const res = spawnSync(process.execPath, [join(ROOT, 'firesymbio.mjs'), ...args], {
      cwd: base, encoding: 'utf8', env: { ...process.env, FIRESYMBIO_HOME: home },
    });
    if (res.status !== 0) throw new Error(res.stderr || res.stdout);
    return res.stdout;
  };
  try {
    seedProject(base, run);
    const rows = CASES.map((c) => {
      const noAlias = JSON.parse(run('context', 'loja', c.task, '--no-aliases', '--format', 'json'));
      const withAlias = JSON.parse(run('context', 'loja', c.task, '--format', 'json'));
      return {
        category: c.category,
        task: c.task,
        withoutAliases: evalSelection(noAlias.selectedIds, c.expected),
        withAliases: evalSelection(withAlias.selectedIds, c.expected),
      };
    });
    console.log(JSON.stringify({
      summary: {
        withoutAliases: summarize(rows, 'withoutAliases'),
        withAliases: summarize(rows, 'withAliases'),
      },
      cases: rows,
    }, null, 2));
  } finally {
    rmSync(base, { recursive: true, force: true });
  }
}

main();
