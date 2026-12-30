// SPDX-License-Identifier: MPL-2.0
import { parseArgs } from 'node:util';

export const HELP_TEXT = `FireSymbio PoC (01A) | node firesymbio.mjs <command>

Decision proof-of-concept commands:
  init <id> <dir>                  Register project ID for an explicit folder (read-only)
  decide <id> "<text>" --why "<r>" Record an active decision (optional: --tags, --ref, --replaces)
  context <id> "<task>"            Select active decisions for a task (--max-chars, --compact, --no-aliases, --format)
  alias <id> <term> "<a,b>"        Configure project-local synonym aliases (offline, no global dictionary)
  check <id>                       Verify references without modifying files (optional: --format)

Legacy v0.2.0 commands (v1 JSON compatibility, read/write isolated):
  analisar [dir]                   Inspect root signals without writing
  iniciar <id> [dir]               Create legacy v1 context
  importar <id> <file.json>        Import legacy v1 JSON context
  atualizar <id>                   Update legacy v1 fields
  registrar <id> "<note>"          Append line to legacy v1 history
  contexto <id>                    Print legacy v1 JSON
  gerar <id> [--modo revisar]      Generate legacy v1 prompt (default: planejar)

Check exit codes: 0 = valid references, 2 = broken/invalid references, 1 = command/storage error.`;

const CLI_OPTIONS = {
  help: { type: 'boolean', short: 'h' },
  why: { type: 'string' },
  tags: { type: 'string' },
  ref: { type: 'string', multiple: true },
  replaces: { type: 'string' },
  'max-chars': { type: 'string' },
  compact: { type: 'boolean' },
  'no-aliases': { type: 'boolean' },
  format: { type: 'string' },
  projeto: { type: 'string' },
  objetivo: { type: 'string' },
  limites: { type: 'string' },
  criterios: { type: 'string' },
  historico: { type: 'string' },
  modo: { type: 'string' },
};

const ALLOWED_POC_OPTIONS = new Map([
  ['init', new Set([])],
  ['decide', new Set(['why', 'tags', 'ref', 'replaces'])],
  ['context', new Set(['max-chars', 'compact', 'no-aliases', 'format'])],
  ['alias', new Set([])],
  ['check', new Set(['format'])],
]);

export function parseCliArgs(argv = process.argv.slice(2)) {
  const { positionals, values } = parseArgs({
    args: argv,
    options: CLI_OPTIONS,
    allowPositionals: true,
  });
  return { cmd: positionals[0], positionals, values };
}

export function validatePocOptions(cmd, values) {
  const allowed = ALLOWED_POC_OPTIONS.get(cmd);
  if (!allowed) throw new Error(`Unknown command: ${cmd}. Use --help.`);
  for (const key of Object.keys(values)) {
    if (key === 'help') continue;
    if (!allowed.has(key)) {
      throw new Error(`Option --${key} is not valid for "${cmd}".`);
    }
  }
  if (values.format && values.format !== 'text' && values.format !== 'json') {
    throw new Error('Format must be "text" or "json".');
  }
}
