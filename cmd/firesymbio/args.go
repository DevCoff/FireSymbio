package main

import (
	"fmt"
	"strings"
)

const helpText = `FireSymbio PoC (01C/Go) | firesymbio <command>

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

Check exit codes: 0 = valid references, 2 = broken/invalid references, 1 = command/storage error.`

type parsedArgs struct {
	cmd         string
	positionals []string
	strings     map[string]string
	bools       map[string]bool
	refs        []string
}

var stringFlags = map[string]bool{
	"why": true, "tags": true, "ref": true, "replaces": true,
	"max-chars": true, "format": true, "projeto": true, "objetivo": true,
	"limites": true, "criterios": true, "historico": true, "modo": true,
}

var boolFlags = map[string]bool{
	"help": true, "compact": true, "no-aliases": true,
}

var allowedPocFlags = map[string]map[string]bool{
	"init":    {},
	"decide":  {"why": true, "tags": true, "ref": true, "replaces": true},
	"context": {"max-chars": true, "compact": true, "no-aliases": true, "format": true},
	"alias":   {},
	"check":   {"format": true},
}

func parseFlagToken(args []string, i int, out *parsedArgs) (int, error) {
	tok := args[i]
	if tok == "-h" || tok == "--help" {
		out.bools["help"] = true
		return i, nil
	}
	name, inlineVal, hasEq := strings.Cut(strings.TrimPrefix(tok, "--"), "=")
	if boolFlags[name] {
		if hasEq {
			return i, fmt.Errorf("Boolean flag --%s does not accept a value.", name)
		}
		out.bools[name] = true
		return i, nil
	}
	if !stringFlags[name] {
		return i, fmt.Errorf("Unknown option: --%s", name)
	}
	val := inlineVal
	if !hasEq {
		if i+1 >= len(args) {
			return i, fmt.Errorf("Option --%s requires a value.", name)
		}
		i++
		val = args[i]
	}
	if name == "ref" {
		out.refs = append(out.refs, val)
	} else {
		out.strings[name] = val
	}
	return i, nil
}

// parseCLIArgs supports interspersed flags and positionals matching Node parseArgs.
func parseCLIArgs(args []string) (parsedArgs, error) {
	out := parsedArgs{strings: map[string]string{}, bools: map[string]bool{}}
	endOfFlags := false
	for i := 0; i < len(args); i++ {
		tok := args[i]
		if !endOfFlags && tok == "--" {
			endOfFlags = true
			continue
		}
		if !endOfFlags && (tok == "-h" || strings.HasPrefix(tok, "--")) {
			nextIdx, err := parseFlagToken(args, i, &out)
			if err != nil {
				return parsedArgs{}, err
			}
			i = nextIdx
			continue
		}
		out.positionals = append(out.positionals, tok)
	}
	if len(out.positionals) > 0 {
		out.cmd = out.positionals[0]
	}
	return out, nil
}

func validatePocFlags(p parsedArgs) error {
	allowed, ok := allowedPocFlags[p.cmd]
	if !ok {
		return fmt.Errorf("Unknown command: %s. Use --help.", p.cmd)
	}
	for k := range p.strings {
		if !allowed[k] {
			return fmt.Errorf("Option --%s is not valid for %q.", k, p.cmd)
		}
	}
	if len(p.refs) > 0 && !allowed["ref"] {
		return fmt.Errorf("Option --ref is not valid for %q.", p.cmd)
	}
	for k := range p.bools {
		if k != "help" && !allowed[k] {
			return fmt.Errorf("Option --%s is not valid for %q.", k, p.cmd)
		}
	}
	if f := p.strings["format"]; f != "" && f != "text" && f != "json" {
		return fmt.Errorf("Format must be \"text\" or \"json\".")
	}
	return nil
}
