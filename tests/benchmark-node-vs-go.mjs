// SPDX-License-Identifier: MPL-2.0
import { spawnSync } from 'node:child_process';
import { mkdtempSync, mkdirSync, statSync, writeFileSync, rmSync } from 'node:fs';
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

function pct(values, p) {
  const s = [...values].sort((a, b) => a - b);
  const idx = Math.min(s.length - 1, Math.max(0, Math.ceil((p / 100) * s.length) - 1));
  return Number(s[idx].toFixed(2));
}

function buildDecisions(total) {
  const now = '2026-12-29T00:00:00.000Z';
  const list = [
    { id: 'DEC-001', decision: 'Descontar estoque ao adicionar item no carrinho', why: 'Regra inicial substituída', tags: ['carrinho', 'estoque'], refs: ['src/carrinho.js'], status: 'superseded', replaces: null, supersededBy: 'DEC-002', createdAt: now },
    { id: 'DEC-002', decision: 'Descontar só itens confirmados no carrinho', why: 'Preservar adições posteriores antes do pagamento', tags: ['carrinho', 'checkout'], refs: ['src/carrinho.js'], status: 'active', replaces: 'DEC-001', supersededBy: null, createdAt: now },
    { id: 'DEC-003', decision: 'Processar cada confirmação de carrinho apenas uma vez com chave idempotente', why: 'Evitar cobrança ou baixa duplicada em reenvio', tags: ['carrinho', 'confirmacao'], refs: ['src/confirmacao.js'], status: 'active', replaces: null, supersededBy: null, createdAt: now },
  ];
  for (let i = 4; i <= total; i += 1) {
    const [tag, text, ref] = DOMAINS[(i - 4) % DOMAINS.length];
    const sup = i % 10 === 0 && i < total;
    list.push({
      id: `DEC-${String(i).padStart(3, '0')}`, decision: `${text} (cenário ${i})`,
      why: `Motivo operacional do módulo ${tag} #${i}`, tags: [tag, `mod-${(i % 12) + 1}`], refs: [ref],
      status: sup ? 'superseded' : 'active', replaces: null,
      supersededBy: sup ? `DEC-${String(i + 1).padStart(3, '0')}` : null, createdAt: now,
    });
  }
  return list;
}

function measureSpawn(bin, args, env, rounds = 11) {
  const times = [];
  let lastStdout = '';
  for (let i = 0; i < rounds; i += 1) {
    const t0 = performance.now();
    const res = spawnSync(bin, args, { encoding: 'utf8', env });
    times.push(performance.now() - t0);
    if (res.status !== 0) throw new Error(res.stderr || res.stdout);
    lastStdout = res.stdout.trimEnd();
  }
  return { medianMs: pct(times, 50), p95Ms: pct(times, 95), output: lastStdout };
}

async function measureNodeInProc(id, compact, rounds = 15) {
  for (let w = 0; w < 2; w += 1) renderContextResult(await selectContext(id, TASK), 1500, { compact });
  const times = [];
  let maxHeap = 0;
  let maxRss = 0;
  for (let r = 0; r < rounds; r += 1) {
    const t0 = performance.now();
    renderContextResult(await selectContext(id, TASK), 1500, { compact });
    times.push(performance.now() - t0);
    const mem = process.memoryUsage();
    maxHeap = Math.max(maxHeap, mem.heapUsed / 1048576);
    maxRss = Math.max(maxRss, mem.rss / 1048576);
  }
  return { medianMs: pct(times, 50), p95Ms: pct(times, 95), heapMb: Number(maxHeap.toFixed(1)), rssMb: Number(maxRss.toFixed(1)) };
}

function measureGoInProc(goExe) {
  const res = spawnSync(goExe, ['test', '-v', '-run', 'TestGoInProcessScaleTimings', './tests/equivalence'], {
    cwd: ROOT, encoding: 'utf8', env: { ...process.env, FIRESYMBIO_PRINT_BENCH: '1' },
  });
  if (res.status !== 0) throw new Error(res.stderr || res.stdout);
  const line = res.stdout.split(/\r?\n/).find((l) => l.startsWith('GO_INPROC_BENCH='));
  return JSON.parse(line.slice('GO_INPROC_BENCH='.length));
}

function checkMetrics(out, allIds) {
  const present = allIds.filter((id) => out.includes(id));
  const rec = EXPECTED.filter((id) => present.includes(id)).length;
  const irrel = present.filter((id) => !EXPECTED.includes(id)).length;
  return {
    chars: out.length,
    precision: present.length ? Number((rec / present.length).toFixed(3)) : 1,
    recall: Number((rec / EXPECTED.length).toFixed(3)),
    irrelevant: irrel,
  };
}

async function main() {
  const goBin = join(ROOT, 'dist', process.platform === 'win32' ? 'firesymbio.exe' : 'firesymbio');
  const goExe = process.env.GO_BIN || 'go';
  const base = mkdtempSync(join(tmpdir(), 'fs-cmp-'));
  const home = join(base, 'store');
  const proj = join(base, 'loja');
  mkdirSync(join(proj, 'src'), { recursive: true });
  mkdirSync(join(home, 'projects'), { recursive: true });
  writeFileSync(join(proj, 'src', 'carrinho.js'), '// c');
  writeFileSync(join(proj, 'src', 'confirmacao.js'), '// c');
  for (const [, , ref] of DOMAINS) writeFileSync(join(proj, ref), `// ${ref}`);

  const env = { ...process.env, FIRESYMBIO_HOME: home };
  process.env.FIRESYMBIO_HOME = home;
  try {
    const goBinaryBytes = statSync(goBin).size;
    const nodeStartup = measureSpawn(process.execPath, [join(ROOT, 'firesymbio.mjs'), '--help'], env, 15);
    const goStartup = measureSpawn(goBin, ['--help'], env, 15);
    const goInProcRows = measureGoInProc(goExe);
    const rows = [];
    for (const scale of SCALES) {
      const id = `loja-${scale}`;
      const decisions = buildDecisions(scale);
      const allIds = decisions.map((d) => d.id);
      writeFileSync(join(home, 'projects', `${id}.json`), JSON.stringify({
        version: 2, id, name: 'loja', rootPath: proj,
        createdAt: '2026-12-29T00:00:00.000Z', signals: ['Node.js'], guides: [], decisions,
      }));
      const nodeProcDet = await measureNodeInProc(id, false);
      const nodeProcCmp = await measureNodeInProc(id, true);
      const nodeCliDet = measureSpawn(process.execPath, [join(ROOT, 'firesymbio.mjs'), 'context', id, TASK, '--max-chars', '1500'], env, 11);
      const nodeCliCmp = measureSpawn(process.execPath, [join(ROOT, 'firesymbio.mjs'), 'context', id, TASK, '--max-chars', '1500', '--compact'], env, 11);
      const goCliDet = measureSpawn(goBin, ['context', id, TASK, '--max-chars', '1500'], env, 11);
      const goCliCmp = measureSpawn(goBin, ['context', id, TASK, '--max-chars', '1500', '--compact'], env, 11);
      const goIn = goInProcRows.find((r) => r.scale === scale);
      rows.push({
        scale,
        exactOutputMatchDet: nodeCliDet.output === goCliDet.output,
        exactOutputMatchCmp: nodeCliCmp.output === goCliCmp.output,
        node: {
          detQuality: checkMetrics(nodeCliDet.output, allIds),
          cmpQuality: checkMetrics(nodeCliCmp.output, allIds),
          procDet: nodeProcDet, procCmp: nodeProcCmp,
          cliDet: { medianMs: nodeCliDet.medianMs, p95Ms: nodeCliDet.p95Ms },
          cliCmp: { medianMs: nodeCliCmp.medianMs, p95Ms: nodeCliCmp.p95Ms },
        },
        go: {
          detQuality: checkMetrics(goCliDet.output, allIds),
          cmpQuality: checkMetrics(goCliCmp.output, allIds),
          procDet: { medianMs: Number(goIn.detMedianMs.toFixed(2)), p95Ms: Number(goIn.detP95Ms.toFixed(2)) },
          procCmp: { medianMs: Number(goIn.cmpMedianMs.toFixed(2)), p95Ms: Number(goIn.cmpP95Ms.toFixed(2)) },
          mem: { heapAllocMb: Number(goIn.heapAllocMb.toFixed(2)), sysMb: Number(goIn.sysMemMb.toFixed(2)) },
          cliDet: { medianMs: goCliDet.medianMs, p95Ms: goCliDet.p95Ms },
          cliCmp: { medianMs: goCliCmp.medianMs, p95Ms: goCliCmp.p95Ms },
        },
      });
    }
    console.log(JSON.stringify({
      goBinaryBytes,
      goBinaryMb: Number((goBinaryBytes / 1048576).toFixed(2)),
      startup: {
        node: { medianMs: nodeStartup.medianMs, p95Ms: nodeStartup.p95Ms },
        go: { medianMs: goStartup.medianMs, p95Ms: goStartup.p95Ms },
      },
      scales: rows,
    }, null, 2));
  } finally {
    rmSync(base, { recursive: true, force: true });
  }
}

main();
