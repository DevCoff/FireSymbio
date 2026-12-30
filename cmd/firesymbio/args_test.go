// SPDX-License-Identifier: MPL-2.0
package main

import "testing"

func TestParseCLIArgsRejectsMissingFlagValueBeforeNextFlag(t *testing.T) {
	if _, err := parseCLIArgs([]string{"decide", "p", "Summary", "--why", "--tags"}); err == nil {
		t.Fatalf("expected error when --why is immediately followed by --tags")
	}
	parsed, err := parseCLIArgs([]string{"decide", "p", "Summary", "--why=--tags"})
	if err != nil || parsed.strings["why"] != "--tags" {
		t.Fatalf("expected explicit --why=--tags to succeed, got err=%v val=%q", err, parsed.strings["why"])
	}
}
