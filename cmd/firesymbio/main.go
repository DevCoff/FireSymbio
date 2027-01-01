// SPDX-License-Identifier: MPL-2.0
package main

import (
	"fmt"
	"os"

	"github.com/DevCoff/FireSymbio/internal/i18n"
	"github.com/DevCoff/FireSymbio/internal/legacy"
)

func resolveHelp(parsed parsedArgs, lang string) (string, bool) {
	if parsed.bools["help"] {
		if h := i18n.CommandHelp(lang, parsed.cmd); h != "" {
			return h, true
		}
		return i18n.MainHelp(lang), true
	}
	if parsed.cmd == "" || parsed.cmd == "help" || parsed.cmd == "ajuda" {
		if len(parsed.positionals) >= 2 {
			if h := i18n.CommandHelp(lang, parsed.positionals[1]); h != "" {
				return h, true
			}
		}
		return i18n.MainHelp(lang), true
	}
	return "", false
}

func dispatchPrimary(parsed parsedArgs, cat i18n.Catalog) (string, int, error) {
	switch parsed.cmd {
	case "init":
		return runInit(parsed, cat)
	case "decide":
		return runDecide(parsed, cat)
	case "context":
		return runContext(parsed, cat)
	case "handoff":
		return runHandoff(parsed, cat)
	case "alias":
		return runAlias(parsed, cat)
	case "check":
		return runCheck(parsed, cat)
	case "list":
		return runList(parsed)
	case "show":
		return runShow(parsed)
	default:
		return "", 1, fmt.Errorf("Unknown command: %s. Use --help.", parsed.cmd)
	}
}

func dispatch(args []string) (string, int, error) {
	parsed, err := parseCLIArgs(args)
	if err != nil {
		return "", 1, err
	}
	lang, err := i18n.ResolveLang(parsed.strings["lang"])
	if err != nil {
		return "", 1, err
	}
	if helpOut, ok := resolveHelp(parsed, lang); ok {
		return helpOut, 0, nil
	}
	if legacy.IsLegacyCommand(parsed.cmd) {
		if len(parsed.refs) > 0 || len(parsed.pending) > 0 || len(parsed.bools) > 0 {
			return "", 1, fmt.Errorf("Opção incompatível para comando legado.")
		}
		out, err := legacy.Run(parsed.cmd, parsed.positionals, parsed.strings)
		if err != nil {
			return "", 1, err
		}
		return out, 0, nil
	}
	if err := validatePocFlags(parsed); err != nil {
		return "", 1, err
	}
	return dispatchPrimary(parsed, i18n.Get(lang))
}

func main() {
	out, code, err := dispatch(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "FireSymbio: %s\n", err.Error())
		os.Exit(1)
	}
	if out != "" {
		fmt.Println(out)
	}
	os.Exit(code)
}
