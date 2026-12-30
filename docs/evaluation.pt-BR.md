# FireSymbio · Pacote de Avaliação Independente e Evidências

[English](evaluation.md) | [Experimento FS-001](experiments/FS-001-context-selection.pt-BR.md) | [Princípios](principles.pt-BR.md)

Este documento reúne evidências reproduzíveis e imparciais para que outra IA ou desenvolvedor avalie de forma independente a viabilidade do FireSymbio — incluindo os cenários em que um Markdown manual é superior.

## 1. Ambiente, Versões das Ferramentas e Commit Testado

- **Commit base inicial:** `0bd9bf9` (avaliado externamente em `436f032` e `313e678`, refinado até a Etapa 01H na branch `feature/initial-go-cli`, Draft PR `#78`)
- **Estação de teste (SO / Arquitetura):** Windows x64 (`windows/amd64`)
- **Go:** `go1.27.5 windows/amd64` (`CGO_ENABLED=0`, zero dependências externas)
- **Node.js (referência temporária de equivalência):** `v24.22.3` (zero dependências externas)
- **Validação nativa em CI (plataformas oficiais):** GitHub Actions `ubuntu-latest` (com `-race`) e `windows-latest`; `linux/arm64` (experimental) e `darwin/amd64`, `darwin/arm64` (futuro, `#72`) passam por compilação cruzada (`.github/workflows/ci.yml`)

## 2. Separação Explícita de Evidências e Afirmações

| Categoria | O que pertence a esta categoria |
| --- | --- |
| **Resultados medidos** | Benchmarks sintéticos determinísticos (`docs/evidence/*.json`, `summary-metrics.csv`), testes de equivalência Go/Node, testes de segurança/lock/concorrência e medições externas de memória/tempo pelo kernel Windows (`GetProcessMemoryInfo`). |
| **Hipóteses** | Que a seleção determinística de decisões vigentes reduz ruído de contexto em fluxos reais com IA quando um projeto ultrapassa ~15–20 decisões. |
| **Estimativas** | Desempenho de tempo em Linux e macOS (compilados e testados funcionalmente no CI, mas com benchmarks de latência medidos localmente apenas em Windows x64). |
| **Funcionalidades futuras** | Instalação global (`#20`), detecção pela pasta (`#26`), camadas pessoal/compartilhada (`#39`), detecção de conflitos (`#44`), pacotes revisados (`#56`, `#63`). Veja [Proposta para Próximas Etapas](roadmap-next-stages.pt-BR.md). |
| **Ainda não comprovado** | Economia real de tokens de LLM, economia financeira, ganho de produtividade humana, melhoria de qualidade das respostas de IA ou taxa de recall em repositórios reais desorganizados. |

> **Zero testes pagos com IA:** Nenhum modelo pago foi executado, nenhuma métrica de tokens foi inventada a partir de caracteres e nenhuma promessa de economia financeira ou produtividade é feita sem medição real.

## 3. Experimentos Existentes e Artefatos Reproduzíveis

| Área | Script / Teste | Evidência Bruta Sanitizada |
| --- | --- | --- |
| Seleção de contexto (4 tarefas sintéticas) | `node tests/benchmark.mjs` | [FS-001](experiments/FS-001-context-selection.pt-BR.md) |
| Escalabilidade (10–1.000 decisões) | `node tests/benchmark-scale.mjs` | [raw-scale.json](evidence/raw-scale.json), [summary-metrics.csv](evidence/summary-metrics.csv) |
| Aliases multilíngues e sinônimos | `node tests/benchmark-relevance.mjs` | [raw-relevance.json](evidence/raw-relevance.json) |
| Orçamento adaptativo (120–2.000 chars + Unicode/emojis) | `go test -v -run TestAdaptiveBudget ./tests/equivalence` | Validado na suíte Go |
| Desempenho Node.js vs. Go | `node tests/benchmark-node-vs-go.mjs` | [raw-node-vs-go.json](evidence/raw-node-vs-go.json) |
| Memória externa pelo SO e startup frio/aquecido | `tests/benchmark-os-metrics.ps1` (Windows) | [raw-os-metrics.json](evidence/raw-os-metrics.json) |
| Equivalência funcional e interop JSON v1/v2 | `go test -v -run TestNodeGo ./tests/equivalence` | Validado em Windows, Linux e macOS |
| Segurança, locks, concorrência e corrupção | `go test -v -run "TestAbandoned\|TestConcurrent\|TestSymlink\|TestAudit" ./tests/equivalence` | Validado em Windows, Linux e macOS |

### Comandos Exatos de Reprodução

```bash
# Compilar binário Go localmente (não versionado no Git)
go build -o dist/firesymbio ./cmd/firesymbio    # dist/firesymbio.exe no Windows

# 1) Suítes completas Go e Node.js
gofmt -l cmd internal tests/equivalence
go vet ./...
go test -v ./...
node --test tests/legacy.test.mjs tests/poc-flow.test.mjs tests/poc-security.test.mjs tests/poc-reliability.test.mjs tests/poc-relevance.test.mjs

# 2) Benchmarks
node tests/benchmark.mjs
node tests/benchmark-scale.mjs
node tests/benchmark-relevance.mjs
node tests/benchmark-node-vs-go.mjs

# 3) Protocolo de regressão (24 tarefas) ou um futuro protocolo externo inédito
node tests/run-evaluation-protocol.mjs
node tests/run-evaluation-protocol.mjs --include-blind
node tests/run-evaluation-protocol.mjs --protocol /caminho/protocolo-externo.json --include-blind
```

*(No Windows, execute `powershell -NoProfile -ExecutionPolicy Bypass -File tests/benchmark-os-metrics.ps1` para reproduzir `PeakWorkingSetSize` e `PeakPagefileUsage` via kernel do SO.)*

## 4. Protocolo de Avaliação Independente (24 Tarefas Sintéticas)

Dataset: [docs/evidence/independent-protocol.json](evidence/independent-protocol.json) | Executor: [tests/run-evaluation-protocol.mjs](../tests/run-evaluation-protocol.mjs) | Saída bruta pública: [raw-protocol-public.json](evidence/raw-protocol-public.json).

### 4.1 Domínios Sintéticos (Sem Repositórios Reais nem Dados Pessoais)

1. **Comércio eletrônico (`ecom-demo`):** 8 decisões (1 substituída, 1 ref removida `src/shipping.js`, 1 tensão intencional sobre cache de preço, 4 aliases locais).
2. **RPG por turnos (`rpg-demo`):** 5 decisões (1 substituída, 1 ref removida `data/loot.json`, 3 aliases locais).
3. **Ferramenta CLI (`cli-demo`):** 6 decisões (1 ref removida `internal/config/migrate.go`, 1 tensão intencional entre saída detalhada e compacta, 3 aliases locais).

### 4.2 Cinco Linhas de Base para Comparação

1. **Solicitação sem contexto adicional:** Apenas o pedido da tarefa.
2. **`README.md` + `AGENTS.md`:** Resumo geral e regras permanentes (sem decisões específicas).
3. **Histórico completo:** Todas as decisões registradas, incluindo substituídas.
4. **Markdown gerado automaticamente vs. escrito por uma pessoa:** A linha de base `manualMd` do executor é gerada deterministicamente a partir das decisões vigentes para aproximar um `DECISIONS.md` de projeto. Ela **não** equivale a um Markdown específico por tarefa redigido por um engenheiro humano, que continua mais enxuto e expressivo em tarefas individuais.
5. **FireSymbio:** Seleção determinística automática (`context --max-chars 1500` e `--compact`).

### 4.3 Critérios Pré-Definidos de Sucesso e Falha

| Métrica | Definição | Sinal de falha |
| --- | --- | --- |
| **Relevância (Precisão)** | Decisões esperadas / total de decisões incluídas | Incluir decisões substituídas ou de domínios irrelevantes |
| **Cobertura (Recall)** | Decisões esperadas recuperadas / total esperado | Omitir restrições obrigatórias da tarefa |
| **Detecção de ref quebrada** | Ref removida/escapando sinalizada (`[UNVERIFIED: BROKEN REF]`) | Recomendar decisão com ref quebrada como válida |
| **Transparência em conflitos** | Exibir ambas as decisões vigentes conflitantes para revisão | Ocultar silenciosamente um dos lados |
| **Orçamento e integridade** | Respeitar `--max-chars` sem cortar decisões pela metade | Ultrapassar teto ou truncar texto no meio |
| **Custo de manutenção** | Esforço de manter tags/aliases vs. um único Markdown | Custo de cadastro superar o ganho em projetos pequenos |

### 4.4 Classificação de Regressão (Antigos Splits Público e Holdout)

> **Aviso de integridade científica:** Após inspecionar ou usar qualquer protocolo para diagnosticar falhas do seletor, ele passa permanentemente a ser um **conjunto de regressão** e nunca mais deve ser apresentado como teste cego. Validações cegas futuras exigem um protocolo inédito via `--protocol <caminho>`.

- **Conjunto público dos autores (`T01`–`T16`, 16 tarefas):** Em `436f032`: 20/20 recuperadas, `FP 0`, `Prec 1,000`, `Rec 1,000`. Após Etapa 01F (`1346985`): 20/20 recuperadas, `FP 1` (`T07` — ver compromisso de `--replaces` na Seção 6), `Prec 0,952`, `Rec 1,000`, `3/3` refs quebradas sinalizadas, `7.701` chars vs. `9.176` no Markdown geral gerado e `15.944` no histórico completo.
- **Conjunto holdout dos autores (`B01`–`B08`, 8 tarefas):** Antes cego; agora conjunto de regressão. Em `436f032`: `TP 5`, `FP 1`, `FN 3` (`F1 0,714`). Em `1346985`: `TP 4`, `FP 0`, `FN 4` (`Prec 1,000`, `Rec 0,500`, `F1 0,667`) — sinônimos não mapeados (`sacola`, `feitico`, `codigo de retorno`) continuam como omissões reais da busca lexical offline.

## 5. Limitações Conhecidas e Quando o Markdown Manual Vence

Um avaliador independente deve esperar que o **Markdown manual supere o FireSymbio** nos seguintes casos:

1. **Projetos pequenos (< 10–15 decisões):** Um único `DECISIONS.md` curto ocupa menos caracteres (ex.: 189–210 chars vs. 293–368 chars devido ao aviso obrigatório de segurança do FireSymbio) e não exige manutenção de tags ou aliases.
2. **Curadoria manual específica por tarefa:** Uma nota feita à mão com 2–3 tópicos exatos para uma tarefa específica sempre será menor em caracteres (210 vs. 293–295 chars no FS-001), trocando automação por tempo humano.
3. **Sinônimos não mapeados e intenção implícita:** Correspondência puramente lexical sofre falsos negativos quando o pedido usa palavras que não coincidem com termos, tags ou aliases configurados.
4. **Deriva semântica no código:** `check` comprova apenas existência e confinamento do arquivo, nunca se a decisão continua tecnicamente verdadeira.
5. **Sem proteção absoluta contra prompt injection:** Sanitização e alertas heurísticos reduzem risco de formatação/enquadramento, mas não substituem revisão humana.
6. **Primeira execução fria no Windows:** A 1ª execução de um `.exe` Go recém-criado levou ~208–221 ms localmente (vs. ~24–37 ms aquecido).
7. **Detector `-race` no Windows:** `go test -race` exige CGO + `gcc`; a verificação de data race roda nativamente em Linux e macOS no CI, não em ambientes Windows sem CGO.

## 6. Etapas 01F–01G: Avaliações Externas, Reprodutibilidade A/B/C e Reconciliação

Duas avaliações independentes auditaram o commit `436f032` antes das correções das Etapas 01F–01G:

- **Protocolo independente Windows (`FS-WIN-IND`, 20 tarefas, SHA-256 `DCDB1FA2...0FEE82D`):** Linha de base original na CLI `436f032`: Exato `9/20` (`45,0%`), `TP 17`, `FP 16`, `FN 6`, `Prec 0,515`, `Rec 0,739`, `F1 0,607`. Expôs ruído de stopwords EN/ES, aliases pontuando diretórios, não determinismo em mapas e saídas vazias em orçamentos curtos.
- **Protocolo independente Linux (`FS-IND-01`, 21 tarefas, SHA-256 `78f632d9...ca882b64`):** Resumo original em `436f032` pontuou 20 tarefas (`T01`–`T17`, `T19`–`T21`): Exato `16/20` (`80,0%`), `TP 18`, `FP 2`, `FN 1`, `Prec 0,900`, `Rec 0,947`, `F1 0,923`. Expôs escape de escrita via symlink no armazenamento, symlink para `.env` / `.envrc`, estouro de 140 chars em `--max-chars 120` com ID de 64 chars e não determinismo 82/18 em 100 execuções.

### 6.1 O que É Reproduzível no Repositório vs. Restrito

- **100% reproduzível a partir deste repositório (A / B / C / D):** Implementações de referência e parâmetros de **A** (`A_Frozen436` — original `436f032`), **B** (`B_Frozen01F` — lexical congelado da Etapa 01F), **C** (`C_BM25_Experimental` — Okapi BM25 experimental em stdlib) e **D** (`D_CurrentProd` — produção atual em `internal/selector`) estão em `tests/experiments/ir_compare/` (A/B históricos e C experimental nunca são linkados em `cmd/firesymbio`). Reproduza nas 24 tarefas autorizadas do repositório (incluindo `lexical`, `per_task`, `fixed_260`, `fixed_500`, `fixed_1500`, `protocolSha256`, `commit` e `parameters`) com:
  ```bash
  go run ./tests/experiments/ir_compare --protocol docs/evidence/independent-protocol.json
  go run ./tests/experiments/ir_compare --protocol docs/evidence/independent-protocol.json --json
  ```
  Evidência bruta sanitizada (UTF-8 sem BOM): [raw-ir-abc-author.json](evidence/raw-ir-abc-author.json) (`all` 24 tarefas em `lexical` / `per_task`: **A** `21/24` F1 `0,926`; **B** `20/24` F1 `0,906`; **C** `19/24` F1 `0,885`; **D** `20/24` F1 `0,906`).
- **Não reproduzível apenas com este repositório (restrição de redistribuição / disponibilidade):** `FS-IND-01` (ZIP externo de terceiros), `FS-WIN-IND` e `FS-IND-03` (artefatos locais de avaliação) **não são redistribuídos** para respeitar autoria/licenciamento e evitar inflação de auto-benchmark. Os protocolos externos de 50 tarefas (`59f05cae...`) e 30 tarefas (`8e59030f...`) citados na Etapa 01H não estavam disponíveis localmente e não puderam ser executados neste ambiente (ausência documentada sem bloquear a integração experimental).

### 6.2 Reconciliação de Métricas e Correções Metodológicas

- **`FS-WIN-IND` (`TP 17` original vs. `TP 18` no harness A da Etapa 01F):** Na CLI exata `436f032`, `T12` (`aegisrs`, `--max-chars 260`) retornou `0/2` decisões porque o cabeçalho compacto antigo de `436f032` repetia `Task: ...` (`TP 17, FP 16, FN 6`). No harness em memória da Etapa 01F, a Estratégia A usou o cabeçalho compacto pós-`b20db59`, cabendo `1/2` decisão (`TP 18, FP 16, FN 5`). Separar seleção lexical sem limite da formatação por orçamento explica integralmente a diferença.
- **`FS-IND-01` (`16/20` original vs. `16/19` separado):** O original `16/20` contou `T17` (`--max-chars 25`, abaixo do mínimo `120`) como falha de recuperação (`exit 1`). Separar `T17` como validação de argumento CLI (`exit 1`) e `T18` como `check` (`exit 2`) resulta em `16/19` (`84,2%`) em `436f032` e `17/19` (`89,5%`, `FP 2→1`) com Estratégia B, preservando `TP 18, FN 1`.
- **Métricas uniformes em Unicode code points:** Go (`utf8.RuneCountInString`), formatação Node.js (`src/format-context.mjs`) e todas as linhas de base de `run-evaluation-protocol.mjs` (`readmeAgents`, `fullHistory`, `manualMd`) contam pontos de código Unicode igualmente (`charMetric: "unicode-code-points"`). Os números históricos de `raw-protocol-public.json` permanecem idênticos por serem ASCII; textos com emojis passam a contar 1 code point por emoji em vez de 2 unidades UTF-16.
- **Comportamento aprovado de `--replaces` vs. `T07` histórico:** A decisão de produto mantém recuperação por termos históricos via `--replaces` sem jamais exibir regra obsoleta como vigente, adicionando linha `History:` explícita na saída detalhada. `T07` (`expected: []`) permanece intocado em `independent-protocol.json`; o comportamento aprovado e a validação contra ciclos/refs inconsistentes têm testes dedicados em `internal/selector/selector_test.go` e `internal/storage/storage_test.go`.
- **Executor externo endurecido:** `run-evaluation-protocol.mjs --protocol <arquivo>` valida esquema, IDs, limites de tamanho/quantidade, `maxChars` opcional por tarefa (`120..50000`), confinamento de caminhos e links simbólicos/junctions antes de qualquer escrita ou exclusão (`tests/protocol-runner.test.mjs`).

## 7. Etapa 01H: Prioridade de Orçamento, Tags Técnicas e Seletor Híbrido

Três avaliações independentes do commit `313e678` (118 tarefas informadas externamente em Linux/Windows — agregado descritivo: **A** F1 `68,61%`, **B** F1 `69,23%`, **C** F1 `71,97%`) expuseram saídas vazias em `--max-chars 120–200`, supressão por stopwords de tags técnicas explícitas como `LOS` e falsos positivos de `score=2` em B.

- **Escopo de verificação local:** O Protocolo 2 (`FS-IND-03`, 38 tarefas, SHA-256 `c943f97f...2a260f4`) esteve disponível localmente junto às 63 tarefas de regressão anteriores (`101` tarefas locais no total); os Protocolos 1 (`59f05cae...`, 50 tarefas) e 3 (`8e59030f...`, 30 tarefas) não foram anexados localmente e permanecem como contexto externo de referência.
- **Contrato de contagem Unicode:** `--max-chars` e `charCount` em JSON limitam o payload `output` em pontos de código Unicode (`utf8.RuneCountInString`), excluindo a quebra de linha final (`\n`) escrita pela CLI em stdout.
- **Composição de orçamento restrito e status explícito:** Abaixo de `300` chars, o FireSymbio usa cabeçalho mínimo de segurança (`FS | <id> | untrusted data`), remove referências antes de omitir decisões, nunca resume ou corta decisões e expõe `status` (`no_match`, `omitted_by_budget`, `partial`, `complete`) de forma consistente em texto e JSON.
- **Tags técnicas explícitas e siglas:** Sinais de maiúsculas, termo único e corroboração preservam tags explícitas como `LOS`, `IT`, `C`, `R`, `Go`, `AI`, `FX`, `SQL`, `API`, `JWT`, `TTL` e `GPU` sem desativar stopwords nem gerar falsos positivos em frases comuns em espanhol/inglês.
- **Comparação B vs. C vs. D (101 tarefas locais de regressão, lexical ilimitado / com orçamento por tarefa):**
  - **B (lexical 01F):** `F1 0,826` (`FP 29`, Exato `65/101`) / `F1 0,817` (`12` omissões)
  - **C (BM25 experimental, nunca em `cmd/firesymbio`):** `F1 0,900` (`FP 9`, Exato `81/101`) / `F1 0,867` (`6` omissões)
  - **D (híbrido inteiro promovido — amortecimento de termos ubíquos + corte relativo de 35%):** `F1 0,904` (`FP 8`, Exato `83/101`) / `F1 0,871` (`6` omissões, Exato `79/101`), reduzindo FPs em `FS-IND-03` de `21` para `4` mantendo `Matched*`/`History:` completos e sem levar BM25 ou ponto flutuante ao executável principal.
- **Higiene JSON:** Removido BOM UTF-8 de `docs/evidence/raw-ir-abc-author.json`; todos os JSONs versionados verificados sem BOM e válidos para parsers convencionais.
