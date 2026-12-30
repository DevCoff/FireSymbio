package main

import (
	"fmt"
	"os"

	"github.com/DevCoff/FireSymbio/internal/legacy"
)

func dispatch(args []string) (string, int, error) {
	parsed, err := parseCLIArgs(args)
	if err != nil {
		return "", 1, err
	}
	if parsed.cmd == "" || parsed.bools["help"] || parsed.cmd == "ajuda" || parsed.cmd == "help" {
		return helpText, 0, nil
	}
	if legacy.IsLegacyCommand(parsed.cmd) {
		if len(parsed.refs) > 0 || len(parsed.bools) > 0 {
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
	switch parsed.cmd {
	case "init":
		return runInit(parsed)
	case "decide":
		return runDecide(parsed)
	case "context":
		return runContext(parsed)
	case "alias":
		return runAlias(parsed)
	case "check":
		return runCheck(parsed)
	default:
		return "", 1, fmt.Errorf("Unknown command: %s. Use --help.", parsed.cmd)
	}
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
