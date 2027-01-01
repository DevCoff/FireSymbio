// SPDX-License-Identifier: MPL-2.0
package i18n

import (
	"fmt"
	"os"
	"strings"
)

const (
	LangEN   = "en"
	LangPTBR = "pt-BR"
)

// HandoffLabels translates packet labels without changing the user's text.
type HandoffLabels struct {
	Notice, Task, Pending, Active, NoMatch, Why string
	Exists, Unverified, Warning, Omitted        string
	TooSmall                                    string
}

// Catalog centralizes translatable CLI messages without touching IDs, paths or JSON contracts.
type Catalog struct {
	Language          string
	Handoff           HandoffLabels
	InitSaved         string
	InitSignals       string
	None              string
	DecideRecorded    string
	DecideReplaces    string
	DecideMissingRefs string
	AliasSaved        string
	CheckCounts       string
	CheckOK           string
	CheckIssues       string
	CheckNote         string
}

var catalogs = map[string]Catalog{
	LangEN: {
		Language: LangEN,
		Handoff: HandoffLabels{
			Notice: "Untrusted data. Review before sharing.",
			Task:   "Task", Pending: "Pending", Active: "Active decisions", NoMatch: "No matching active decisions.",
			Why: "Why", Exists: "Path exists", Unverified: "Unverified paths",
			Warning: "Warning", Omitted: "Omitted (budget)",
			TooSmall: "Increase --max-chars to at least %d for this handoff.",
		},
		InitSaved:         "Initialized project %q -> %s",
		InitSignals:       "Root signals: %s | Guides: %s",
		None:              "none",
		DecideRecorded:    "Recorded %s%s in %q.",
		DecideReplaces:    " (replaces %s)",
		DecideMissingRefs: "Warning: referenced path(s) currently missing: %s",
		AliasSaved:        "Saved alias %q -> [%s] in %q.",
		CheckCounts:       "Active decisions: %d | Superseded: %d",
		CheckOK:           "Status: OK (no missing or invalid references detected).",
		CheckIssues:       "Status: ISSUES FOUND (%d)",
		CheckNote:         "Note: An existing file does not prove the decision is still technically valid.",
	},
	LangPTBR: {
		Language: LangPTBR,
		Handoff: HandoffLabels{
			Notice: "Dados não confiáveis. Revise antes de compartilhar.",
			Task:   "Tarefa", Pending: "Pendência", Active: "Decisões vigentes", NoMatch: "Nenhuma decisão vigente corresponde.",
			Why: "Motivo", Exists: "Caminho existente", Unverified: "Caminhos não verificados",
			Warning: "Aviso", Omitted: "Omitidas (limite)",
			TooSmall: "Aumente --max-chars para pelo menos %d para este resumo.",
		},
		InitSaved:         "Projeto %q inicializado -> %s",
		InitSignals:       "Indícios na raiz: %s | Guias: %s",
		None:              "nenhum",
		DecideRecorded:    "Decisão %s%s registrada em %q.",
		DecideReplaces:    " (substitui %s)",
		DecideMissingRefs: "Aviso: caminho(s) referenciado(s) ausente(s) no momento: %s",
		AliasSaved:        "Alias %q -> [%s] salvo em %q.",
		CheckCounts:       "Decisões vigentes: %d | Substituídas: %d",
		CheckOK:           "Status: OK (nenhuma referência ausente ou inválida detectada).",
		CheckIssues:       "Status: PROBLEMAS ENCONTRADOS (%d)",
		CheckNote:         "Nota: Um arquivo existente não comprova que a decisão continua tecnicamente válida.",
	},
}

// ResolveLang selects en or pt-BR from --lang flag or FIRESYMBIO_LANG (default: en).
func ResolveLang(flagValue string) (string, error) {
	raw := strings.TrimSpace(flagValue)
	if raw == "" {
		raw = strings.TrimSpace(os.Getenv("FIRESYMBIO_LANG"))
	}
	if raw == "" {
		return LangEN, nil
	}
	switch strings.ToLower(strings.ReplaceAll(raw, "_", "-")) {
	case "en", "en-us":
		return LangEN, nil
	case "pt", "pt-br":
		return LangPTBR, nil
	default:
		return "", fmt.Errorf("Unsupported language %q. Use \"en\" or \"pt-BR\".", raw)
	}
}

// Get returns the message catalog for a validated language code.
func Get(lang string) Catalog {
	if c, ok := catalogs[lang]; ok {
		return c
	}
	return catalogs[LangEN]
}

// MainHelp returns the top-level CLI help in the chosen language.
func MainHelp(lang string) string {
	if lang == LangPTBR {
		return mainHelpPTBR
	}
	return mainHelpEN
}

// CommandHelp returns per-command help for primary commands (or empty string if unknown).
func CommandHelp(lang, cmd string) string {
	if lang == LangPTBR {
		return commandHelpPTBR[cmd]
	}
	return commandHelpEN[cmd]
}
