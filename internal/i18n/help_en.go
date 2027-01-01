// SPDX-License-Identifier: MPL-2.0
package i18n

const mainHelpEN = `FireSymbio CLI (experimental Go core) | firesymbio <command> [options]

Primary commands:
  init <id> <dir>                  Register project ID for an explicit folder (read-only)
  decide [id] "<text>" --why "<r>" Record an active decision (--tags, --ref, --replaces)
  context [id] "<task>"            Select active decisions (--ids, --tag, --max-chars, --compact, --no-aliases)
  handoff [id] "<task>"            Prepare an offline summary to review and copy (--pending, --ids, --tag, --no-paths, --compact)
  list [id]                        List decisions (--all, --superseded, --tag, --format)
  show [id] <DEC-ID>               Show decision details and replacement history (--format)
  alias [id] <term> "<a,b>"        Configure project-local synonym aliases (offline)
  check [id]                       Verify references without modifying files (--format)
  (Omit [id] when running inside a registered project folder or subdirectory.)

Global options:
  -h, --help                       Show main help or per-command help (e.g. firesymbio context --help)
  --lang en|pt-BR                  Display CLI help and status messages in English or Brazilian Portuguese

Quick example:
  firesymbio init loja ./exemplo
  firesymbio decide loja "Descontar só itens confirmados" --why "Preservar adições" --tags "carrinho" --ref "src/carrinho.js"
  firesymbio context loja "Corrigir carrinho" --max-chars 600
  firesymbio check loja

Legacy v0.2.0 commands (v1 JSON compatibility, isolated from v2 stores):
  analisar [dir] | iniciar <id> [dir] | importar <id> <file.json>
  atualizar <id> | registrar <id> "<note>" | contexto <id> | gerar <id> [--modo revisar]

Check exit codes: 0 = valid references, 2 = broken/invalid references, 1 = command/storage error.`

var commandHelpEN = map[string]string{
	"handoff": `Usage: firesymbio handoff [id] "<task>" [options]

Print a Markdown-friendly summary of active decisions and checked paths for manual review.
Omit [id] inside a registered project. The task selects decisions unless --ids or --tag is set.

Options:
  --pending "<item>"   Add an open item for this summary only (repeatable)
  --ids <DEC-ID,...>   Include only these active decisions, in order
  --tag <tag>          Include only active decisions with this tag (incompatible with --ids)
  --no-paths           Omit verified reference paths and keep rationale
  --compact            Omit rationale and verified paths, keep warnings
  --no-aliases         Disable aliases during automatic selection
  --max-chars <N>      Unicode budget excluding final newline (default 1500, minimum 120)
  --lang en|pt-BR      Language of summary labels

Review free text for secrets. Path checks confirm existence only. Referenced file contents are never read.
Increase the budget if decisions are omitted or the task and open items do not fit.

Example:
  firesymbio handoff shop "Resume checkout" --tag cart --pending "Test an empty cart"`,

	"init": `Usage: firesymbio init <id> <dir> [--lang en|pt-BR]

Bind a lowercase project ID to an explicit folder in read-only mode.
Inspects root names and types plus public/index.php metadata when applicable.
Stores data outside the analyzed folder and never reads file contents.

Example:
  firesymbio init loja ./meu-projeto`,

	"decide": `Usage: firesymbio decide <id> "<decision>" --why "<reason>" [options]

Record an active project decision with a stable ID (DEC-001, ...).

Options:
  --why "<reason>"     Required rationale for the decision
  --tags "a,b"         Comma-separated tags for deterministic selection
  --ref "<path>"       Relative path inside project root (repeatable; blocks secrets/traversal)
  --replaces <DEC-ID>  Supersede an active decision in the same project while preserving history
  --lang en|pt-BR      CLI message language

Example:
  firesymbio decide loja "Descontar só itens confirmados" --why "Preservar adições" --tags "carrinho,checkout" --ref "src/carrinho.js"`,

	"context": `Usage: firesymbio context [id] "<task>" [options]

Select active decisions matching the task automatically, or select explicitly with --ids or --tag.
Automatically adapts to compact output when --max-chars is tight, without cutting decisions mid-way.
If nothing matches (no_match), review your terms or tag.
If no matching decision fits (omitted_by_budget), increase --max-chars.

Options:
  --ids <DEC-ID,...>   Select exclusively the listed active decision IDs in order (cannot combine with --tag)
  --tag <tag>          Select exclusively active decisions matching a normalized tag (cannot combine with --ids)
  --max-chars <N>      Maximum Unicode code points of output payload, excluding trailing stdout newline (default: 1500, minimum: 120)
  --compact            Force compact output format
  --no-aliases         Disable project-local alias expansion (automatic selection only)
  --format text|json   Output format (default: text; JSON schema stays English-keyed)
  --lang en|pt-BR      CLI message language

Examples:
  firesymbio context loja "Corrigir confirmação do carrinho" --max-chars 300
  firesymbio context "Review architecture" --ids DEC-001,DEC-004 --compact
  firesymbio context "Audit security" --tag security --compact`,

	"alias": `Usage: firesymbio alias <id> <term> "<alias1,alias2>" [--lang en|pt-BR]

Add project-local synonym aliases (1-hop, offline, no global dictionary).
Quote phrases. Their words must occur together in order.

Example:
  firesymbio alias loja carrinho "cesta,cart"`,

	"check": `Usage: firesymbio check <id> [--format text|json] [--lang en|pt-BR]

Verify that the project root and all active decision references exist safely inside the root.
Strictly read-only: never modifies project files or stored JSON.

Exit codes:
  0  All active references exist inside project root (does not prove semantic validity)
  2  Missing root, missing file, blocked reference or escaping symlink/junction
  1  Command usage, validation or corrupted store error

Example:
  firesymbio check loja
  firesymbio check`,

	"list": `Usage: firesymbio list [id] [--all|--superseded] [--tag <tag>] [--format text|json] [--lang en|pt-BR]

List recorded project decisions in deterministic order. Defaults to active decisions only.
Omit [id] when running inside a registered project directory or subdirectory.

Options:
  --all                Include both active and superseded decisions
  --superseded         Show superseded decisions only
  --tag <tag>          Filter by tag (case- and accent-insensitive)
  --format text|json   Output format (default: text)
  --lang en|pt-BR      CLI message language

Examples:
  firesymbio list
  firesymbio list --all --tag security --format json`,

	"show": `Usage: firesymbio show [id] <DEC-ID> [--format text|json] [--lang en|pt-BR]

Show full decision details, rationale, tags, references, status, and replacement chain.
Omit [id] when running inside a registered project directory or subdirectory.

Examples:
  firesymbio show DEC-001
  firesymbio show loja DEC-002 --format json`,
}
