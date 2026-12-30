#!/usr/bin/env node
// SPDX-License-Identifier: MPL-2.0
import { setProjectAlias } from './src/aliases.mjs';
import { HELP_TEXT, parseCliArgs, validatePocOptions } from './src/args.mjs';
import { addDecision, checkProject, formatCheckReport, initProject } from './src/decisions.mjs';
import { parseMaxChars, renderContextResult, runeLength } from './src/format-context.mjs';
import { LEGACY_COMMANDS, runLegacyCommand } from './src/legacy.mjs';
import { selectContext } from './src/selector.mjs';

async function runInit(positionals) {
  const [, id, folder] = positionals;
  if (positionals.length !== 3 || !id || !folder) {
    throw new Error('Usage: node firesymbio.mjs init <id> <dir>');
  }
  const record = await initProject(id, folder);
  const signals = record.signals.length ? record.signals.join(', ') : 'none';
  const guides = record.guides.length ? record.guides.join(', ') : 'none';
  console.log(`Initialized project "${record.id}" -> ${record.rootPath}`);
  console.log(`Root signals: ${signals} | Guides: ${guides}`);
}

async function runDecide(positionals, values) {
  const [, id, summary] = positionals;
  if (positionals.length !== 3 || !id || !summary) {
    throw new Error('Usage: node firesymbio.mjs decide <id> "<decision>" --why "<reason>"');
  }
  const { entry, missingRefs } = await addDecision(id, summary, {
    why: values.why,
    tags: values.tags,
    refs: values.ref || [],
    replaces: values.replaces,
  });
  const replacedNote = entry.replaces ? ` (replaces ${entry.replaces})` : '';
  console.log(`Recorded ${entry.id}${replacedNote} in "${id}".`);
  if (missingRefs.length) {
    console.log(`Warning: referenced path(s) currently missing: ${missingRefs.join(', ')}`);
  }
}

async function runContext(positionals, values) {
  const [, id, task] = positionals;
  if (positionals.length !== 3 || !id || !task) {
    throw new Error('Usage: node firesymbio.mjs context <id> "<task>" [--max-chars 1500]');
  }
  const maxChars = parseMaxChars(values['max-chars'], 1500);
  const compact = Boolean(values.compact);
  const useAliases = !values['no-aliases'];
  const result = await selectContext(id, task, { useAliases });
  const rendered = renderContextResult(result, maxChars, { compact });
  if (values.format === 'json') {
    const status = result.legacyV1Only ? 'legacy_v1_only'
      : !result.candidates.length ? 'no_match'
      : !rendered.selected.length && rendered.omitted.length ? 'omitted_by_budget'
      : rendered.omitted.length ? 'partial' : 'complete';
    console.log(JSON.stringify({
      id: result.id,
      task: result.task,
      status,
      maxChars,
      compact,
      requestedCompact: compact,
      adaptedCompact: false,
      legacyV1Only: result.legacyV1Only,
      selectedIds: rendered.selected.map((c) => c.decision.id),
      omittedIds: rendered.omitted.map((c) => c.decision.id),
      brokenRefIds: rendered.selected.filter((c) => c.brokenRefs.length).map((c) => c.decision.id),
      charCount: runeLength(rendered.text),
      output: rendered.text,
    }, null, 2));
    return;
  }
  console.log(rendered.text);
}

async function runAlias(positionals) {
  const [, id, term, targets] = positionals;
  if (positionals.length !== 4 || !id || !term || !targets) {
    throw new Error('Usage: node firesymbio.mjs alias <id> <term> "<alias1,alias2>"');
  }
  const saved = await setProjectAlias(id, term, targets);
  console.log(`Saved alias "${saved.term}" -> [${saved.targets.join(', ')}] in "${id}".`);
}

async function runCheck(positionals, values) {
  const [, id] = positionals;
  if (positionals.length !== 2 || !id) {
    throw new Error('Usage: node firesymbio.mjs check <id>');
  }
  const report = await checkProject(id);
  if (values.format === 'json') {
    console.log(JSON.stringify(report, null, 2));
  } else {
    console.log(formatCheckReport(report));
  }
  process.exitCode = report.exitCode;
}

async function main() {
  const { cmd, positionals, values } = parseCliArgs();
  if (!cmd || values.help || cmd === 'ajuda' || cmd === 'help') {
    return console.log(HELP_TEXT);
  }
  if (LEGACY_COMMANDS.has(cmd)) {
    return runLegacyCommand(cmd, positionals, values);
  }
  validatePocOptions(cmd, values);
  if (cmd === 'init') return runInit(positionals);
  if (cmd === 'decide') return runDecide(positionals, values);
  if (cmd === 'context') return runContext(positionals, values);
  if (cmd === 'alias') return runAlias(positionals);
  if (cmd === 'check') return runCheck(positionals, values);
  throw new Error('Command not implemented yet.');
}

main().catch((err) => {
  console.error(`FireSymbio: ${err.message}`);
  process.exitCode = 1;
});
