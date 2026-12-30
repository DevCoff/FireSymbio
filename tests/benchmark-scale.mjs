import { spawnSync } from 'node:child_process';
import { mkdtempSync, mkdirSync, writeFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { performance } from 'node:perf_hooks';
import { fileURLToPath } from 'node:url';
import { renderContextResult } from '../src/format-context.mjs';
import { selectContext } from '../src/selector.mjs';

const ROOT = fileURLToPath(new URL('../', import.meta.url));
const SCALES = [10, 50, 100, 500, 1000];
const TASK = 'Corrigir confirmação do carrinho';
const EXPECTED = ['DEC-002', 'DEC-003'];
const DOMAINS = [
  ['frete', 'Calcular frete somente no fechamento do pedido', 'src/frete.js'],
  ['rodape', 'Manter rodapé estático sem scripts externos', 'src/rodape.js'],
  ['cupom', 'Aplicar cupom promocional apenas no servidor', 'src/cupom.js'],
  ['catalogo', 'Paginar listagem de catálogo com limite fixo', 'src/catalogo.js'],
  ['busca', 'Indexar busca textual com normalização offline', 'src/busca.js'],
  ['relatorio', 'Gerar relatório financeiro em lote assíncrono', 'src/relatorio.js'],
  ['notificacao', 'Agrupar envio de notificação por janela', 'src/notificacao.js'],
  ['perfil', 'Restringir edição de perfil ao próprio titular', 'src/perfil.js'],
  ['pagamento', 'Registrar recibo de pagamento com hash único', 'src/pagamento.js'],
  ['auditoria', 'Persistir trilha de auditoria sem dados sensíveis', 'src/auditoria.js'],
  ['cache', 'Invalidar cache de vitrine ao publicar preço', 'src/cache.js'],
  ['webhook', 'Verificar assinatura HMAC em webhook externo', 'src/webhook.js'],
];

function percentile(values, p) {
  const sorted = [...values].sort((a, b) => a - b);
  const idx = Math.min(sorted.length - 1, Math.ceil((p / 100) * sorted.length) - 1);
  return Number(sorted[Math.max(0, idx)].toFixed(2));
}

function buildDecisions(total) {
  const now = '2026-12-29T00:00:00.000Z';
  const list = [
    {
      id: 'DEC-001', decision: 'Descontar estoque ao adicionar item no carrinho',
      why: 'Regra inicial substituída', tags: ['carrinho', 'estoque'], refs: ['src/carrinho.js'],
      status: 'superseded', replaces: null, supersededBy: 'DEC-002', createdAt: now,
    },
    {
      id: 'DEC-002', decision: 'Descontar só itens confirmados no carrinho',
      why: 'Preservar adições posteriores antes do pagamento', tags: ['carrinho', 'checkout'],
      refs: ['src/carrinho.js'], status: 'active', replaces: 'DEC-001', supersededBy: null, createdAt: now,
    },
    {
      id: 'DEC-003', decision: 'Processar cada confirmação de carrinho apenas uma vez com chave idempotente',
      why: 'Evitar cobrança ou baixa duplicada em reenvio', tags: ['carrinho', 'confirmacao'],
      refs: ['src/confirmacao.js'], status: 'active', replaces: null, supersededBy: null, createdAt: now,
    },
  ];
  for (let i = 4; i <= total; i += 1) {
    const [tag, text, ref] = DOMAINS[(i - 4) % DOMAINS.length];
    const id = `DEC-${String(i).padStart(3, '0')}`;
    const isSuperseded = i % 10 === 0 && i < total;
    list.push({
      id, decision: `${text} (cenário ${i})`, why: `Motivo operacional do módulo ${tag} #${i}`,
      tags: [tag, `mod-${(i % 12) + 1}`], refs: [ref],
      status: isSuperseded ? 'superseded' : 'active',
      replaces: null, supersededBy: isSuperseded ? `DEC-${String(i + 1).padStart(3, '0')}` : null,
      createdAt: now,
    });
  }
  return list;
}

function buildBaselines(decisions) {
  const fullHistory = [
    'FireSymbio 0.2.0 | planejar',
    'Projeto: loja | Objetivo: Executar tarefa | Critérios: Seguir decisões',
    ...decisions.map((d) => `[${d.id}] (${d.status}) ${d.decision} — ${d.why}`),
  ].join('\n');
  const active = decisions.filter((d) => d.status === 'active');
  const manualGeneral = [
    '# Decisões — loja',
    ...active.map((d) => `- [${d.id}] ${d.decision} (${d.refs.join(', ')})`),
  ].join('\n');
  const manualTask = [
    '# Decisões — tarefa carrinho',
    ...active.filter((d) => EXPECTED.includes(d.id))
      .map((d) => `- [${d.id}] ${d.decision} (${d.refs.join(', ')})`),
  ].join('\n');
  return { fullHistory, manualGeneral, manualTask };
}

function scoreOutput(output, allIds) {
  const present = allIds.filter((id) => output.includes(id));
  const recovered = EXPECTED.filter((id) => present.includes(id)).length;
  const irrelevant = present.filter((id) => !EXPECTED.includes(id)).length;
  const omitted = EXPECTED.length - recovered;
  const precision = present.length ? Number((recovered / present.length).toFixed(3)) : 1;
  const recall = Number((recovered / EXPECTED.length).toFixed(3));
  return { chars: output.length, recovered, expected: EXPECTED.length, irrelevant, omitted, precision, recall };
}

async function measureInProcess(id, compact, rounds = 15) {
  for (let w = 0; w < 2; w += 1) renderContextResult(await selectContext(id, TASK), 1500, { compact });
  const times = [];
  let lastOutput = '';
  let maxHeapMb = 0;
  let maxRssMb = 0;
  for (let r = 0; r < rounds; r += 1) {
    const t0 = performance.now();
    const res = await selectContext(id, TASK);
    const out = renderContextResult(res, 1500, { compact });
    times.push(performance.now() - t0);
    lastOutput = out.text;
    const mem = process.memoryUsage();
    maxHeapMb = Math.max(maxHeapMb, mem.heapUsed / 1048576);
    maxRssMb = Math.max(maxRssMb, mem.rss / 1048576);
  }
  return {
    output: lastOutput,
    medianMs: percentile(times, 50),
    p95Ms: percentile(times, 95),
    heapMb: Number(maxHeapMb.toFixed(1)),
    rssMb: Number(maxRssMb.toFixed(1)),
  };
}

function measureCli(args, env, rounds = 9) {
  const times = [];
  for (let r = 0; r < rounds; r += 1) {
    const t0 = performance.now();
    const res = spawnSync(process.execPath, [join(ROOT, 'firesymbio.mjs'), ...args], {
      encoding: 'utf8', env,
    });
    times.push(performance.now() - t0);
    if (res.status !== 0) throw new Error(res.stderr || res.stdout);
  }
  return { medianMs: percentile(times, 50), p95Ms: percentile(times, 95) };
}

async function main() {
  const base = mkdtempSync(join(tmpdir(), 'fs-scale-'));
  const home = join(base, 'store');
  const proj = join(base, 'loja');
  mkdirSync(join(proj, 'src'), { recursive: true });
  mkdirSync(join(home, 'projects'), { recursive: true });
  writeFileSync(join(proj, 'src', 'carrinho.js'), '// carrinho');
  writeFileSync(join(proj, 'src', 'confirmacao.js'), '// confirmacao');
  for (const [, , ref] of DOMAINS) writeFileSync(join(proj, ref), `// ${ref}`);

  const env = { ...process.env, FIRESYMBIO_HOME: home };
  process.env.FIRESYMBIO_HOME = home;
  try {
    const startup = measureCli(['--help'], env, 11);
    const results = [];
    for (const scale of SCALES) {
      const id = `loja-${scale}`;
      const decisions = buildDecisions(scale);
      const record = {
        version: 2, id, name: 'loja', rootPath: proj,
        createdAt: '2026-12-29T00:00:00.000Z', signals: ['Node.js'], guides: [], decisions,
      };
      writeFileSync(join(home, 'projects', `${id}.json`), JSON.stringify(record));
      const allIds = decisions.map((d) => d.id);
      const baseOuts = buildBaselines(decisions);
      const detProc = await measureInProcess(id, false);
      const cmpProc = await measureInProcess(id, true);
      const detCli = measureCli(['context', id, TASK, '--max-chars', '1500'], env, 9);
      const cmpCli = measureCli(['context', id, TASK, '--max-chars', '1500', '--compact'], env, 9);
      const { output: detOut, ...detMetrics } = detProc;
      const { output: cmpOut, ...cmpMetrics } = cmpProc;
      results.push({
        scale,
        fullHistory: scoreOutput(baseOuts.fullHistory, allIds),
        manualGeneral: scoreOutput(baseOuts.manualGeneral, allIds),
        manualTask: scoreOutput(baseOuts.manualTask, allIds),
        fireDetailed: { ...scoreOutput(detOut, allIds), proc: detMetrics, cli: detCli },
        fireCompact: { ...scoreOutput(cmpOut, allIds), proc: cmpMetrics, cli: cmpCli },
      });
    }
    console.log(JSON.stringify({ startupCliBaseline: startup, scales: results }, null, 2));
  } finally {
    rmSync(base, { recursive: true, force: true });
  }
}

main();
