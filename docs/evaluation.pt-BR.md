# FireSymbio · Pacote de Avaliação Independente e Evidências

[English](evaluation.md) | [Experimento FS-001](experiments/FS-001-context-selection.pt-BR.md) | [Princípios](principles.pt-BR.md)

Este documento reúne evidências reproduzíveis e imparciais para que outra IA ou desenvolvedor avalie de forma independente a viabilidade do FireSymbio — incluindo os cenários em que um Markdown manual é superior.

## 1. Ambiente, Versões das Ferramentas e Commit Testado

- **Commit base inicial:** `0bd9bf9` (avaliado externamente em `436f032`, atualizado na Etapa 01F até `1346985` na branch `feature/initial-go-cli`, Draft PR `#78`)
- **Estação de teste (SO / Arquitetura):** Windows x64 (`windows/amd64`)
- **Go:** `go1.27.5 windows/amd64` (`CGO_ENABLED=0`, zero dependências externas)
- **Node.js (referência temporária de equivalência):** `v24.22.3` (zero dependências externas)
- **Validação nativa em CI:** GitHub Actions `ubuntu-latest`, `windows-latest`, `macos-latest` (`.github/workflows/ci.yml`)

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

## 6. Etapa 01F: Avaliações Externas, Comparação de Recuperação e Correções Metodológicas

Duas avaliações independentes auditaram o commit `436f032` antes das correções da Etapa 01F (arquivos de protocolos externos não são redistribuídos neste repositório por respeito à autoria e licenciamento de terceiros):

- **Protocolo independente Windows (`FS-WIN-IND`, 20 tarefas, SHA-256 `DCDB1FA2...0FEE82D`):** Expôs ruído de stopwords EN/ES, aliases pontuando diretórios, não determinismo em mapas e saídas vazias em orçamentos curtos (base `436f032`: Exato `9/20`, `Prec 0,529`, `Rec 0,783`, `F1 0,632`).
- **Protocolo independente Linux (`FS-IND-01`, 21 tarefas: 19 de recuperação + `T17` validação de argumento `--max-chars 25` + `T18` `check`, SHA-256 `78f632d9...ca882b64`):** Expôs escape de escrita via symlink no diretório de armazenamento, aceitação de symlink para `.env` e `.envrc`, estouro de 140 caracteres em orçamento de 120 com ID de 64 caracteres, e não determinismo 82/18 em 100 execuções (base `436f032`: Exato `16/19`, `Prec 0,900`, `Rec 0,947`, `F1 0,923`).

### 6.1 Experimento de Três Estratégias de Recuperação (63 Tarefas Totais)

As três estratégias foram medidas nos mesmos dados, consultas e critérios (apenas biblioteca padrão Go):

| Estratégia | Exato (63) | TP | FP | FN | Precisão | Recall | F1 | Tempo Médio | Alocação |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| **A — Congelada `436f032`** | 46/63 | 61 | 19 | 9 | 0,762 | 0,871 | 0,813 | 115,9 µs | 2.414 KB |
| **B — Lexical Corrigida (adotada)** | 49/63 | 61 | 7 | 9 | 0,897 | 0,871 | 0,884 | 68,6 µs | 1.573 KB |
| **C — Okapi BM25 Experimental** | 50/63 | 60 | 5 | 10 | 0,923 | 0,857 | 0,889 | 58,5 µs | 2.289 KB |

**Justificativa da escolha:** A estratégia **B** foi adotada em vez de BM25 (**C**). A estratégia B entrega ~94% do ganho de F1 (`+0,071` vs. `+0,076`), reduz falsos positivos de 19 para 7, reduz alocações em 35%, mantém pontuação inteira transparente (`score >= 2`) e evita a complexidade de ajuste de ponto flutuante/IDF/limiar do BM25 e sua queda de recall (`60` vs. `61` TP, com regressões em corpora curtos em PT como `rpg`).

### 6.2 Correções Metodológicas e Limitações Documentadas

- **Contagem Unicode uniforme:** Go (`utf8.RuneCountInString`) e Node.js (`[...str].length`) agora contam pontos de código Unicode igualmente, eliminando divergência entre unidades UTF-16 e runes.
- **Separação entre recuperação lexical e formatação:** Sem orçamento, o F1 lexical da estratégia B é `0,901` (`TP 64, FP 8, FN 6`); com orçamento estrito, `1500` mantém `0,901`, `500` atinge `0,906`, `260` atinge `0,859` (`TP 55`) e `120` entrega `0` decisões nesses conjuntos porque decisões nunca são cortadas pela metade após reservar o aviso mínimo de segurança.
- **Validação de argumentos vs. busca:** Casos como `FS-IND-01` `T17` (`--max-chars 25`, abaixo do mínimo 120) são classificados como validação de CLI (exit `1`), separados das métricas de busca.
- **Compromisso documentado do `--replaces`:** Conectar termos obsoletos à decisão substituta corrige consultas com termos históricos (`FS-WIN-IND`), mas faz `FS-AUTHOR` `T07` (que esperava `[]` para termo substituído) retornar a substituta ativa `DEC-002`. Ambos os resultados ficam registrados sem ocultação.
- **Preparação para 3º protocolo inédito:** Avaliadores externos podem executar conjuntos desconhecidos diretamente via `node tests/run-evaluation-protocol.mjs --protocol <arquivo.json> --include-blind`.
