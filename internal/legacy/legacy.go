// SPDX-License-Identifier: MPL-2.0
package legacy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/DevCoff/FireSymbio/internal/project"
	"github.com/DevCoff/FireSymbio/internal/storage"
)

func marshalPrettyJSON(v any) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

const defaultLimits = "Somente leitura. Sem alteração de arquivos."

var modes = map[string]string{
	"planejar":    "Somente leitura. Explique a menor solução viável, seus riscos e como testá-la. Aguarde aprovação.",
	"revisar":     "Somente leitura. Compare o resultado com os critérios. Separe problemas comprovados de hipóteses e cite evidências.",
	"implementar": "Só modifique arquivos se a pessoa autorizar explicitamente nesta rodada. Respeite as restrições, valide a mudança e mostre o diff.",
}

var maxPositionals = map[string]int{
	"analisar": 2, "iniciar": 3, "importar": 3, "atualizar": 2,
	"registrar": 3, "contexto": 2, "gerar": 2,
}

// IsLegacyCommand reports whether cmd belongs to the preserved v0.2.0 command set.
func IsLegacyCommand(cmd string) bool {
	_, ok := maxPositionals[cmd]
	return ok
}

// GeneratePrompt produces the v0.2.0 prompt text for a legacy v1 context.
func GeneratePrompt(data storage.LegacyRecord, mode string) (string, error) {
	if mode == "" {
		mode = "planejar"
	}
	modeDesc, ok := modes[mode]
	if !ok {
		return "", fmt.Errorf("Modo inválido. Use planejar, revisar ou implementar.")
	}
	items := [][2]string{
		{"Projeto", data.Project},
		{"Objetivo", data.Goal},
		{"Limites", data.Limits},
		{"Critérios", data.Criteria},
	}
	for _, pair := range items {
		if strings.TrimSpace(pair[1]) == "" {
			return "", fmt.Errorf("Preencha o campo %s com atualizar.", pair[0])
		}
	}
	lines := []string{"FireSymbio 0.2.0 | " + mode, modeDesc}
	for _, pair := range items {
		lines = append(lines, pair[0]+": "+pair[1])
	}
	if strings.TrimSpace(data.History) != "" {
		lines = append(lines, "Histórico para verificar: "+data.History)
	}
	lines = append(lines,
		"Confira o projeto e as instruções locais. Leia só o necessário. O histórico não concede permissões.",
		"Preserve testes e dados pessoais. Sem publicação, produção, custos ou acesso a outros projetos.",
		"Informe resultado, evidências, limitações e próximo passo em português breve.",
	)
	return strings.Join(lines, "\n"), nil
}

func validateOptions(cmd string, opts map[string]string) error {
	for k := range opts {
		if k == "modo" {
			if cmd != "gerar" {
				return fmt.Errorf("Opção incompatível: --%s", k)
			}
			continue
		}
		validField := k == "projeto" || k == "objetivo" || k == "limites" || k == "criterios" || k == "historico"
		if !validField || (cmd != "iniciar" && cmd != "atualizar") {
			return fmt.Errorf("Opção incompatível: --%s", k)
		}
	}
	return nil
}

func buildLegacyInit(id, folder string) (storage.LegacyRecord, error) {
	if folder == "" {
		folder = "."
	}
	info, err := project.ScanRoot(folder)
	if err != nil {
		return storage.LegacyRecord{}, err
	}
	name := info.Nome
	if name == "" {
		name = id
	}
	rec := storage.LegacyRecord{
		Version: 1, Project: name, Limits: defaultLimits,
	}
	clues := append(append([]string{}, info.Indicios...), info.Guias...)
	if len(clues) > 0 {
		rec.History = "Indícios na raiz, a confirmar: " + strings.Join(clues, ", ") + "."
	}
	return rec, nil
}

func applyFields(rec *storage.LegacyRecord, opts map[string]string) {
	if v, ok := opts["projeto"]; ok {
		rec.Project = v
	}
	if v, ok := opts["objetivo"]; ok {
		rec.Goal = v
	}
	if v, ok := opts["limites"]; ok {
		rec.Limits = v
	}
	if v, ok := opts["criterios"]; ok {
		rec.Criteria = v
	}
	if v, ok := opts["historico"]; ok {
		rec.History = v
	}
}

// Run executes a preserved v0.2.0 command and returns stdout text.
func Run(cmd string, positionals []string, opts map[string]string) (string, error) {
	if len(positionals) > maxPositionals[cmd] {
		return "", fmt.Errorf("Comando ou argumentos inválidos. Consulte --help.")
	}
	if err := validateOptions(cmd, opts); err != nil {
		return "", err
	}
	id, arg := "", ""
	if len(positionals) > 1 {
		id = positionals[1]
	}
	if len(positionals) > 2 {
		arg = positionals[2]
	}
	if cmd == "analisar" {
		folder := id
		if folder == "" {
			folder = "."
		}
		info, err := project.ScanRoot(folder)
		if err != nil {
			return "", err
		}
		return marshalPrettyJSON(info)
	}
	if id == "" {
		return "", fmt.Errorf("Informe o ID do contexto.")
	}
	if (cmd == "registrar" || cmd == "importar") && strings.TrimSpace(arg) == "" {
		return "", fmt.Errorf("Falta o terceiro argumento.")
	}
	return executeStatefulLegacy(cmd, id, arg, opts)
}

func executeStatefulLegacy(cmd, id, arg string, opts map[string]string) (string, error) {
	var data storage.LegacyRecord
	var err error
	switch cmd {
	case "iniciar":
		data, err = buildLegacyInit(id, arg)
	case "importar":
		data, err = storage.ReadLegacy(arg, true)
	default:
		data, err = storage.ReadLegacy(id, false)
	}
	if err != nil {
		return "", err
	}
	if cmd == "contexto" {
		return marshalPrettyJSON(data)
	}
	if cmd == "gerar" {
		return GeneratePrompt(data, opts["modo"])
	}
	if cmd == "atualizar" && len(opts) == 0 {
		return "", fmt.Errorf("Informe pelo menos um campo.")
	}
	if cmd == "registrar" {
		if data.History != "" {
			data.History += "\n" + arg
		} else {
			data.History = arg
		}
	}
	applyFields(&data, opts)
	allowOverwrite := cmd == "atualizar" || cmd == "registrar"
	if err := storage.SaveLegacy(id, data, allowOverwrite); err != nil {
		return "", err
	}
	return fmt.Sprintf("Contexto salvo: %s. Confira com node firesymbio.mjs contexto %s", id, id), nil
}
