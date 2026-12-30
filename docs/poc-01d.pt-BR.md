# FireSymbio · Etapa 01D: Auditoria, UX da CLI e Orçamento Adaptativo

[English](poc-01d.md) | [Guia Go](go-guide.pt-BR.md) | [Proposta para Próximas Etapas](roadmap-next-stages.pt-BR.md)

## Evoluções Intencionais no Núcleo Go (Etapa 01D)

O protótipo Node.js (`firesymbio.mjs`) foi preservado intacto como linha de base. O núcleo Go incorpora:

1. **Orçamento textual adaptativo (`context --max-chars`):**
   - Usa formato detalhado quando todas as decisões relevantes cabem.
   - Adapta automaticamente para formato compacto quando o detalhado omitiria decisões e o compacto entrega mais decisões (ex.: 3/3 decisões em `--max-chars 300`, onde o modo detalhado entregava 0/3).
   - Nunca corta decisões pela metade, nunca ultrapassa `--max-chars` e preserva IDs, ordem determinística, aviso de segurança, `--compact` explícito e o contrato JSON.
2. **Ajuda por comando e suporte a idioma (`--help`, `<cmd> --help`, `--lang en|pt-BR`):**
   - `--help` principal separa comandos principais dos comandos legados v0.2.0 com exemplos reais.
   - Ajuda individual disponível para `init`, `decide`, `context`, `alias` e `check`.
   - Mensagens traduzíveis centralizadas em `internal/i18n/`; nomes de comandos, IDs, caminhos, conteúdo das decisões e contratos JSON não são traduzidos.
3. **Correções da auditoria de confiabilidade:**
   - Limite de 10 MiB (`MaxStoreFileBytes`) aplicado também na **escrita** (não apenas na leitura).
   - Validação reforçada para rejeitar decisões corrompidas sem `decision`/`why` (lacuna específica do `json.Unmarshal` em Go), `rootPath` com caracteres de controle ou decisão ativa com `supersededBy`.
   - Sanitização de separadores de linha Unicode (`\u2028`, `\u2029`) e BOM embutido (`\uFEFF`) em texto inline.
4. **Métricas corrigidas pelo SO e startup frio vs. aquecido (`tests/benchmark-os-metrics.ps1`):**
   - Usa exatamente os mesmos contadores externos do kernel Windows (`psapi.dll!GetProcessMemoryInfo`: `PeakWorkingSetSize` e `PeakPagefileUsage`) para Node.js e Go, separando a 1ª execução fria das execuções aquecidas.
