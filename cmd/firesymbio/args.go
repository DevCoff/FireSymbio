// SPDX-License-Identifier: MPL-2.0
package main

import (
	"fmt"
	"strings"
)

type parsedArgs struct {
	cmd         string
	positionals []string
	strings     map[string]string
	bools       map[string]bool
	refs        []string
	pending     []string
}

var stringFlags = map[string]bool{
	"why": true, "tags": true, "tag": true, "ids": true, "ref": true, "replaces": true,
	"max-chars": true, "format": true, "lang": true, "pending": true,
	"projeto": true, "objetivo": true, "limites": true,
	"criterios": true, "historico": true, "modo": true,
}

var boolFlags = map[string]bool{
	"help": true, "compact": true, "no-paths": true, "no-aliases": true,
	"all": true, "superseded": true,
}

var allowedPocFlags = map[string]map[string]bool{
	"init":    {"lang": true},
	"decide":  {"why": true, "tags": true, "ref": true, "replaces": true, "lang": true},
	"context": {"max-chars": true, "compact": true, "no-aliases": true, "ids": true, "tag": true, "format": true, "lang": true},
	"handoff": {"compact": true, "no-paths": true, "max-chars": true, "pending": true, "no-aliases": true, "ids": true, "tag": true, "lang": true},
	"alias":   {"lang": true},
	"check":   {"format": true, "lang": true},
	"list":    {"all": true, "superseded": true, "tag": true, "format": true, "lang": true},
	"show":    {"format": true, "lang": true},
}

func isKnownFlagToken(tok string) bool {
	if tok == "-h" || tok == "--help" {
		return true
	}
	if !strings.HasPrefix(tok, "--") {
		return false
	}
	name, _, _ := strings.Cut(strings.TrimPrefix(tok, "--"), "=")
	return stringFlags[name] || boolFlags[name]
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
		if i+1 >= len(args) || isKnownFlagToken(args[i+1]) {
			return i, fmt.Errorf("Option --%s requires a value.", name)
		}
		i++
		val = args[i]
	}
	switch name {
	case "ref":
		out.refs = append(out.refs, val)
	case "pending":
		out.pending = append(out.pending, val)
	default:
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
	if len(p.pending) > 0 && !allowed["pending"] {
		return fmt.Errorf("Option --pending is not valid for %q.", p.cmd)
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
