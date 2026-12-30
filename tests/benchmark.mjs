// SPDX-License-Identifier: MPL-2.0
import { spawnSync } from 'node:child_process';
import { mkdtempSync, mkdirSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = fileURLToPath(new URL('../', import.meta.url));

const MANUAL_NOTES = {
  loja: [
    '# Decisões — loja',
    '- [DEC-002] Carrinho: descontar só itens confirmados (preserva adições posteriores). Ref: src/carrinho.js',
    '- [DEC-003] Carrinho: processar cada confirmação uma vez com chave idempotente. Ref: src/confirmacao.js',
    '- [DEC-004] Checkout: calcular frete somente no fechamento. Ref: src/frete.js',
    '- [DEC-005] Rodapé: manter estático sem scripts de terceiros. Ref: src/rodape.js',
    '- [DEC-006] Checkout: validar cupom promocional no servidor. Ref: src/cupom.js',
  ].join('\n'),
  rpg: [
    '# Decisões — rpg',
    '- [DEC-001] Turnos: resolver em ordem fixa de iniciativa sem efeitos retroativos. Ref: src/turnos.js',
    '- [DEC-002] Mapa: salvar estado em JSON local offline. Ref: src/mapa.js',
  ].join('\n'),
};

const TASKS = [
  {
    name: 'Carrinho (loja)',
    project: 'loja',
    prompt: 'Corrigir confirmação do carrinho',
    expected: ['DEC-002', 'DEC-003'],
    allInProject: ['DEC-001', 'DEC-002', 'DEC-003', 'DEC-004', 'DEC-005', 'DEC-006'],
  },
  {
    name: 'Rodapé (loja)',
    project: 'loja',
    prompt: 'Ajustar rodapé da página',
    expected: ['DEC-005'],
    allInProject: ['DEC-001', 'DEC-002', 'DEC-003', 'DEC-004', 'DEC-005', 'DEC-006'],
  },
  {
    name: 'Turnos (rpg)',
    project: 'rpg',
    prompt: 'Revisar regra de turnos',
    expected: ['DEC-001'],
    allInProject: ['DEC-001', 'DEC-002'],
  },
  {
    name: 'Sem correspondência (loja)',
    project: 'loja',
    prompt: 'Configurar exportação de áudio em WAV',
    expected: [],
    allInProject: ['DEC-001', 'DEC-002', 'DEC-003', 'DEC-004', 'DEC-005', 'DEC-006'],
  },
];

function setupFixtures(base, run) {
  const loja = join(base, 'loja');
  const rpg = join(base, 'rpg');
  mkdirSync(join(loja, 'src'), { recursive: true });
  mkdirSync(join(rpg, 'src'), { recursive: true });
  for (const f of ['carrinho.js', 'confirmacao.js', 'frete.js', 'rodape.js', 'cupom.js']) {
    writeFileSync(join(loja, 'src', f), `// ${f}\n`);
  }
  for (const f of ['turnos.js', 'mapa.js']) writeFileSync(join(rpg, 'src', f), `// ${f}\n`);

  run('init', 'loja', loja);
  run('decide', 'loja', 'Descontar estoque ao adicionar item no carrinho',
    '--why', 'Evitar venda sem estoque', '--tags', 'carrinho,estoque', '--ref', 'src/carrinho.js');
  run('decide', 'loja', 'Descontar só itens confirmados no carrinho',
    '--why', 'Preservar adições posteriores antes do pagamento', '--tags', 'carrinho,checkout,estoque',
    '--ref', 'src/carrinho.js', '--replaces', 'DEC-001');
  run('decide', 'loja', 'Processar cada confirmação de carrinho apenas uma vez com chave idempotente',
    '--why', 'Evitar cobrança ou baixa duplicada em reenvio', '--tags', 'carrinho,checkout,idempotencia',
    '--ref', 'src/confirmacao.js');
  run('decide', 'loja', 'Calcular frete somente no fechamento do checkout',
    '--why', 'Evitar chamadas lentas durante navegação', '--tags', 'checkout,frete', '--ref', 'src/frete.js');
  run('decide', 'loja', 'Manter rodapé estático sem scripts de terceiros ou rastreamento',
    '--why', 'Preservar privacidade e desempenho no layout', '--tags', 'rodape,layout,ui', '--ref', 'src/rodape.js');
  run('decide', 'loja', 'Validar cupom promocional no servidor antes de fechar pedido',
    '--why', 'Impedir alteração de desconto no cliente', '--tags', 'checkout,cupom,seguranca', '--ref', 'src/cupom.js');

  run('init', 'rpg', rpg);
  run('decide', 'rpg', 'Resolver turnos em ordem fixa de iniciativa sem efeitos retroativos',
    '--why', 'Garantir previsibilidade das regras de combate', '--tags', 'turnos,combate,regras', '--ref', 'src/turnos.js');
  run('decide', 'rpg', 'Salvar estado do mapa em JSON local sem dependência de nuvem',
    '--why', 'Permitir jogo offline', '--tags', 'mapa,salvamento,offline', '--ref', 'src/mapa.js');

  seedLegacyHistory(run);
}

function seedLegacyHistory(run) {
  run('iniciar', 'loja-v1', '--projeto', 'loja', '--objetivo', 'Executar tarefa', '--criterios', 'Seguir decisões');
  const lojaLines = [
    '[DEC-001] (antiga) Descontar estoque ao adicionar item no carrinho.',
    '[DEC-002] Descontar só itens confirmados no carrinho (preservar adições posteriores).',
    '[DEC-003] Processar cada confirmação de carrinho apenas uma vez com chave idempotente.',
    '[DEC-004] Calcular frete somente no fechamento do checkout.',
    '[DEC-005] Manter rodapé estático sem scripts de terceiros ou rastreamento.',
    '[DEC-006] Validar cupom promocional no servidor antes de fechar pedido.',
  ];
  for (const line of lojaLines) run('registrar', 'loja-v1', line);

  run('iniciar', 'rpg-v1', '--projeto', 'rpg', '--objetivo', 'Executar tarefa', '--criterios', 'Seguir decisões');
  run('registrar', 'rpg-v1', '[DEC-001] Resolver turnos em ordem fixa de iniciativa sem efeitos retroativos.');
  run('registrar', 'rpg-v1', '[DEC-002] Salvar estado do mapa em JSON local sem dependência de nuvem.');
}

function measure(output, task) {
  const present = task.allInProject.filter((id) => output.includes(id));
  const recovered = task.expected.filter((id) => present.includes(id)).length;
  const omitted = task.expected.length - recovered;
  const irrelevant = present.filter((id) => !task.expected.includes(id)).length;
  return { chars: output.length, recovered, expected: task.expected.length, irrelevant, omitted };
}

function runBenchmark() {
  const base = mkdtempSync(join(tmpdir(), 'fs-bench-'));
  const home = join(base, 'store');
  const run = (...args) => {
    const res = spawnSync(process.execPath, [join(ROOT, 'firesymbio.mjs'), ...args], {
      cwd: base, encoding: 'utf8', env: { ...process.env, FIRESYMBIO_HOME: home },
    });
    if (res.status !== 0) throw new Error(res.stderr || res.stdout);
    return res.stdout.trimEnd();
  };
  try {
    setupFixtures(base, run);
    const rows = [];
    for (const task of TASKS) {
      const legacyOut = run('gerar', `${task.project}-v1`);
      const manualOut = MANUAL_NOTES[task.project];
      const autoOut = run('context', task.project, task.prompt, '--max-chars', '1500');
      rows.push({
        task: task.name,
        legacy: measure(legacyOut, task),
        manual: measure(manualOut, task),
        auto: measure(autoOut, task),
      });
    }
    console.log(JSON.stringify(rows, null, 2));
  } finally {
    rmSync(base, { recursive: true, force: true });
  }
}

runBenchmark();
