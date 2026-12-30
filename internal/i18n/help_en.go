// SPDX-License-Identifier: MPL-2.0
package i18n

const mainHelpEN = `FireSymbio CLI (experimental Go core) | firesymbio <command> [options]

Primary commands:
  init <id> <dir>                  Register project ID for an explicit folder (read-only)
  decide <id> "<text>" --why "<r>" Record an active decision (--tags, --ref, --replaces)
  context <id> "<task>"            Select active decisions for a task (--max-chars, --compact, --no-aliases)
  alias <id> <term> "<a,b>"        Configure project-local synonym aliases (offline)
  check <id>                       Verify references without modifying files (--format)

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
	"init": `Usage: firesymbio init <id> <dir> [--lang en|pt-BR]

Bind a lowercase project ID to an explicit folder in read-only mode.
Inspects only root entry names and stores metadata outside the analyzed folder.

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

	"context": `Usage: firesymbio context <id> "<task>" [options]

Select active decisions matching the task by normalized terms, tags and project aliases.
Automatically adapts to compact output when --max-chars is tight, without cutting decisions mid-way.

Options:
  --max-chars <N>      Maximum Unicode code points of output payload, excluding trailing stdout newline (default: 1500, minimum: 120)
  --compact            Force compact output format
  --no-aliases         Disable project-local alias expansion
  --format text|json   Output format (default: text; JSON schema stays English-keyed)
  --lang en|pt-BR      CLI message language

Example:
  firesymbio context loja "Corrigir confirmação do carrinho" --max-chars 300`,

	"alias": `Usage: firesymbio alias <id> <term> "<alias1,alias2>" [--lang en|pt-BR]

Add project-local synonym aliases (1-hop, offline, no global dictionary).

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
  firesymbio check loja`,
}
