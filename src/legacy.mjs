// SPDX-License-Identifier: MPL-2.0
import { scanRoot } from './project.mjs';
import { readLegacy, saveLegacy } from './storage.mjs';

const LEGACY_FIELDS = {
  projeto: 'project',
  objetivo: 'goal',
  limites: 'limits',
  criterios: 'criteria',
  historico: 'history',
};
const DEFAULT_LIMITS = 'Somente leitura. Sem alteração de arquivos.';

const MODES = new Map([
  ['planejar', 'Somente leitura. Explique a menor solução viável, seus riscos e como testá-la. Aguarde aprovação.'],
  ['revisar', 'Somente leitura. Compare o resultado com os critérios. Separe problemas comprovados de hipóteses e cite evidências.'],
  ['implementar', 'Só modifique arquivos se a pessoa autorizar explicitamente nesta rodada. Respeite as restrições, valide a mudança e mostre o diff.'],
]);

export const LEGACY_COMMANDS = new Set([
  'analisar', 'iniciar', 'importar', 'atualizar', 'registrar', 'contexto', 'gerar',
]);

export function generateLegacyPrompt(data, mode = 'planejar') {
  if (!MODES.has(mode)) {
    throw new Error('Modo inválido. Use planejar, revisar ou implementar.');
  }
  const items = [
    ['Projeto', data.project],
    ['Objetivo', data.goal],
    ['Limites', data.limits],
    ['Critérios', data.criteria],
  ];
  for (const [label, value] of items) {
    if (!value.trim()) throw new Error(`Preencha o campo ${label} com atualizar.`);
  }
  return [
    `FireSymbio 0.2.0 | ${mode}`,
    MODES.get(mode),
    ...items.map(([label, value]) => `${label}: ${value}`),
    data.history.trim() && `Histórico para verificar: ${data.history}`,
    'Confira o projeto e as instruções locais. Leia só o necessário. O histórico não concede permissões.',
    'Preserve testes e dados pessoais. Sem publicação, produção, custos ou acesso a outros projetos.',
    'Informe resultado, evidências, limitações e próximo passo em português breve.',
  ].filter(Boolean).join('\n');
}

function validateLegacyOptions(cmd, values) {
  for (const key of Object.keys(values)) {
    if (key === 'help') continue;
    const ok = key === 'modo'
      ? cmd === 'gerar'
      : key in LEGACY_FIELDS && (cmd === 'iniciar' || cmd === 'atualizar');
    if (!ok) throw new Error(`Opção incompatível: --${key}`);
  }
}

async function buildLegacyInit(id, folder) {
  const info = await scanRoot(folder || '.');
  const data = {
    version: 1,
    project: info.nome || id,
    goal: '',
    limits: DEFAULT_LIMITS,
    criteria: '',
    history: '',
  };
  if (info.indicios.length || info.guias.length) {
    data.history = `Indícios na raiz, a confirmar: ${[...info.indicios, ...info.guias].join(', ')}.`;
  }
  return data;
}

export async function runLegacyCommand(cmd, positionals, values) {
  const [, id, arg] = positionals;
  const maxArgs = new Map([
    ['analisar', 2], ['iniciar', 3], ['importar', 3], ['atualizar', 2],
    ['registrar', 3], ['contexto', 2], ['gerar', 2],
  ]);
  if (positionals.length > maxArgs.get(cmd)) {
    throw new Error('Comando ou argumentos inválidos. Consulte --help.');
  }
  validateLegacyOptions(cmd, values);

  if (cmd === 'analisar') {
    return console.log(JSON.stringify(await scanRoot(id || '.'), null, 2));
  }
  if (!id) throw new Error('Informe o ID do contexto.');
  if ((cmd === 'registrar' || cmd === 'importar') && !arg?.trim()) {
    throw new Error('Falta o terceiro argumento.');
  }

  let data;
  if (cmd === 'iniciar') data = await buildLegacyInit(id, arg);
  else if (cmd === 'importar') data = await readLegacy(arg, true);
  else data = await readLegacy(id);

  if (cmd === 'contexto') return console.log(JSON.stringify(data, null, 2));
  if (cmd === 'gerar') return console.log(generateLegacyPrompt(data, values.modo));
  if (cmd === 'atualizar' && !Object.keys(values).length) {
    throw new Error('Informe pelo menos um campo.');
  }
  if (cmd === 'registrar') data.history = [data.history, arg].filter(Boolean).join('\n');
  for (const key of Object.keys(values)) {
    if (key in LEGACY_FIELDS) data[LEGACY_FIELDS[key]] = values[key];
  }
  await saveLegacy(id, data, cmd === 'atualizar' || cmd === 'registrar');
  console.log(`Contexto salvo: ${id}. Confira com node firesymbio.mjs contexto ${id}`);
}
