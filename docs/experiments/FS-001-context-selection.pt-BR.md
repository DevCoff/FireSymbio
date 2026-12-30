# Experimento FS-001 — Seleção e Redução de Contexto

[English](FS-001-context-selection.md)

- **ID do experimento:** `FS-001`
- **Referência base:** Branch `feature/initial-go-cli` (núcleo experimental Go + protótipo de referência Node.js, commit `581414f`)
- **Estado de validação independente:** **Pendente de replicação independente** (executado apenas na estação Windows x64 do proprietário)

## 1. Problema

Ao transferir uma tarefa para um assistente de IA, colar o histórico completo ou um documento geral de decisões cresce linearmente com o projeto e inclui decisões irrelevantes ou já substituídas.

## 2. Hipótese

Uma seleção determinística e offline baseada em termos normalizados, tags, aliases opcionais por projeto (1 salto) e orçamento adaptativo de caracteres (`--max-chars`) consegue manter a saída enxuta e excluir decisões irrelevantes ou substituídas entre 10 e 1.000 registros, sem APIs ou modelos externos.

## 3. Metodologia e Dados Sintéticos

- Bases sintéticas determinísticas (`loja-10`, `loja-50`, `loja-100`, `loja-500`, `loja-1000`) criadas em pasta temporária isolada (`FIRESYMBIO_HOME`), contendo 2 decisões vigentes esperadas de carrinho (`DEC-002` substituindo `DEC-001`, mais `DEC-003`) e demais decisões distribuídas em 12 domínios distintos (~10% substituídas).
- Conjunto de relevância (`tests/benchmark-relevance.mjs`): 12 tarefas determinísticas cobrindo PT-BR direto, inglês cross-language, sinônimos, ambiguidade, termos semelhantes sem relação, decisão substituída e ausência de correspondência, comparando `--no-aliases` vs. 4 aliases locais ao projeto.
- Comparação de recursos pelo SO (`tests/benchmark-os-metrics.ps1`): contadores externos idênticos do kernel Windows (`psapi.dll!GetProcessMemoryInfo`: `PeakWorkingSetSize` e `PeakPagefileUsage`) para `node.exe` e `firesymbio.exe`, separando a 1ª execução fria de 11–15 execuções aquecidas (mediana e p95).

## 4. Ambiente

- **SO / Arquitetura:** Windows x64 (`windows/amd64`)
- **Go:** `go1.27.5 windows/amd64` (`CGO_ENABLED=0`, zero dependências externas)
- **Referência Node.js:** `v24.22.3` (zero dependências externas)

## 5. Comandos de Reprodução

```powershell
# Compilar binário Go localmente (não versionado no Git)
go build -o dist/firesymbio.exe ./cmd/firesymbio

# 1) Eficiência em escala (10 a 1.000 decisões)
node tests/benchmark-scale.mjs

# 2) Relevância com e sem aliases por projeto
node tests/benchmark-relevance.mjs

# 3) Execução e equivalência Node.js vs. Go
node tests/benchmark-node-vs-go.mjs

# 4) Memória externa do SO (Peak Working Set / Commit) e startup frio vs. aquecido (Windows)
powershell -NoProfile -ExecutionPolicy Bypass -File tests/benchmark-os-metrics.ps1
```

## 6. Resultados Medidos

> **Ressalvas obrigatórias:** Caracteres **não** equivalem a tokens de LLMs. Testes sintéticos **não** comprovam ganho de produtividade ou qualidade de resposta em projetos reais.

### 6.1 Escala e Tamanho de Saída (Tarefa: `"Corrigir confirmação do carrinho"`, 2 decisões esperadas)

| Escala | Histórico completo (chars / prec / irrel) | Markdown geral (chars / prec / irrel) | Markdown p/ tarefa (chars / prec / irrel) | FireSymbio detalhado (chars / prec / irrel) | FireSymbio `--compact` (chars / prec / irrel) |
| ---: | --- | --- | --- | --- | --- |
| 10 | 1.280 / 0,200 / 8 | 801 / 0,222 / 7 | **210** / 1,000 / 0 | 601 / 1,000 / 0 | 293 / 1,000 / 0 |
| 50 | 6.125 / 0,040 / 48 | 3.965 / 0,044 / 43 | **210** / 1,000 / 0 | 601 / 1,000 / 0 | 293 / 1,000 / 0 |
| 100 | 12.175 / 0,020 / 98 | 7.912 / 0,022 / 88 | **210** / 1,000 / 0 | 602 / 1,000 / 0 | 294 / 1,000 / 0 |
| 500 | 61.363 / 0,004 / 498 | 39.839 / 0,004 / 448 | **210** / 1,000 / 0 | 602 / 1,000 / 0 | 294 / 1,000 / 0 |
| 1.000 | 122.863 / 0,002 / 998 | 79.764 / 0,002 / 899 | **210** / 1,000 / 0 | 603 / 1,000 / 0 | 295 / 1,000 / 0 |

*(Recall foi 1,000 e omissões foram 0 em todas as linhas acima. O Markdown manual filtrado especificamente para a tarefa continuou menor em caracteres puros porque o FireSymbio preserva o aviso obrigatório de dados não confiáveis.)*

### 6.2 Relevância com e sem Aliases por Projeto (12 tarefas sintéticas)

| Modo | Recuperadas | Irrelevantes | Omissões | Precisão | Recall |
| --- | :---: | ---: | ---: | ---: | ---: |
| Sem aliases (`--no-aliases`) | 7 / 12 | 0 | 5 | 1,000 | 0,583 |
| Com 4 aliases locais ao projeto | 12 / 12 | 0 | 0 | 1,000 | 1,000 |

### 6.3 Métricas Externas do SO: Node.js vs. Go (`psapi.dll!GetProcessMemoryInfo`)

| Cenário | Runtime | Frio (run #1) | Aquecido med / p95 | Peak Working Set (SO) | Peak Commit (SO) |
| --- | --- | ---: | ---: | ---: | ---: |
| Startup (`--help`, 15 runs) | Node.js | 96,60 ms | 89,25 / 96,06 ms | 40,99 MB | 23,99 MB |
| | Go | 207,71 ms | 23,77 / 24,35 ms | 6,78 MB | 44,47 MB |
| 10 decisões (`context --compact`) | Node.js | 99,73 ms | 96,90 / 106,56 ms | 41,62 MB | 56,15 MB |
| | Go | 221,15 ms | 25,50 / 26,36 ms | 7,33 MB | 44,66 MB |
| 1.000 decisões (`context --compact`) | Node.js | 105,86 ms | 105,60 / 128,75 ms | 44,87 MB | 58,40 MB |
| | Go | 47,69 ms | 37,04 / 37,88 ms | 11,85 MB | 49,26 MB |

## 7. Limitações

- Dados sintéticos são mais organizados do que repositórios reais; o recall prático depende de disciplina ao registrar tags e aliases.
- Correspondência puramente lexical não identifica sinônimos não mapeados nem intenção implícita.
- A verificação de referências comprova apenas existência e confinamento do caminho, não se a decisão continua tecnicamente válida.
- Ainda falta replicação independente em Linux, macOS e projetos reais.
