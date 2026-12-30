# FireSymbio · Prova de Conceito Local (Etapa 01A)

[English](poc-01a.md)

> **Estado experimental:** Esta é uma prova de conceito local e reversível em Node.js ESM sem dependências (`>= 20`). O FireSymbio ainda não possui release pública nem instalação oficial. A linguagem definitiva da CLI continua aberta para decisão na Issue `#9`.

## Objetivo

Validar se uma pessoa consegue transferir para outra IA apenas as decisões relevantes de um projeto para uma tarefa, entender por que cada decisão foi selecionada e detectar referências quebradas ou inseguras — totalmente offline, sem custo e sem APIs externas.

## Isolamento de Armazenamento

- Todos os registros são salvos fora das pastas analisadas.
- Diretório padrão de armazenamento: `~/.firesymbio-poc` (separado de qualquer armazenamento real `~/.firesymbio`).
- Pode ser sobrescrito por `FIRESYMBIO_HOME` (recomendado em testes isolados).
- Novos projetos de decisões ficam em `<FIRESYMBIO_HOME>/projects/<id>.json` (`version: 2`).
- Contextos legados `v1` permanecem intactos em `<FIRESYMBIO_HOME>/<id>.json` (`version: 1`) e nunca são reescritos nem despejados pelo comando `context`.

## Fluxo Local Testado

Execute em uma pasta temporária isolada (funciona sem Git):

```bash
export FIRESYMBIO_HOME=/tmp/firesymbio-demo
mkdir -p /tmp/demo-loja/src
touch /tmp/demo-loja/src/carrinho.js

node firesymbio.mjs init loja /tmp/demo-loja
node firesymbio.mjs decide loja "Descontar só itens confirmados" \
  --why "Preservar adições posteriores" \
  --tags "carrinho,checkout" \
  --ref "src/carrinho.js"
node firesymbio.mjs context loja "Corrigir carrinho" --max-chars 1500
node firesymbio.mjs check loja
```

Substituindo uma decisão preservando o histórico:

```bash
node firesymbio.mjs decide loja "Nova regra do carrinho" \
  --why "Substituir critério anterior" \
  --tags "carrinho,checkout" \
  --ref "src/carrinho.js" \
  --replaces DEC-001
```

- `--ref` pode ser repetido (`--ref "src/a.js" --ref "src/b.js"`).
- `context` e `check` aceitam `--format text` (padrão) ou `--format json`.

## Saída e Códigos de Retorno do `check`

`node firesymbio.mjs check <id>` opera em somente leitura e nunca altera arquivos do projeto nem registros salvos.

| Código | Significado |
| --- | --- |
| `0` | Pasta raiz existe e todas as referências de decisões vigentes existem dentro da raiz. |
| `2` | Problemas detectados: raiz ausente, arquivo referenciado ausente, referência inválida/bloqueada ou link escapando da raiz. |
| `1` | Erro de uso, validação de argumentos ou leitura do armazenamento. |

> **Importante:** Um arquivo existente **não comprova** que a decisão continua tecnicamente correta. Decisões com referência quebrada são sinalizadas no `context` como `[UNVERIFIED: BROKEN REF]` em vez de recomendadas como válidas.

## Diferenças: Comandos Antigos (v0.2.0) vs. Novos (PoC 01A)

| Legado v0.2.0 (`v1`) | PoC 01A (`v2`) | Principais diferenças |
| --- | --- | --- |
| `analisar [pasta]` | `init <id> <pasta>` | `init` exige pasta explícita, detecta indícios na raiz em somente leitura, impede sobrescrita de ID e salva em `projects/<id>.json`. |
| `iniciar <id> [pasta]` | `init <id> <pasta>` | O legado grava JSON `v1` livre (`<id>.json`); `init` cria metadados estruturados `v2`. |
| `registrar <id> "<texto>"` | `decide <id> "<texto>" --why "<motivo>"` | Adiciona IDs estáveis (`DEC-001`), motivo obrigatório, tags, referências relativas validadas e substituição explícita `--replaces <id>` com histórico preservado. |
| `gerar <id> [--modo ...]` | `context <id> "<tarefa>" [--max-chars N]` | Substitui o despejo completo do histórico por seleção determinística por termos/tags, justificativa de entrada, teto rígido de caracteres sem cortes no meio e alerta de referência quebrada. |
| *(inexistente)* | `check <id>` | Verifica existência e confinamento das referências sem alterar arquivos nem ler conteúdos. |
| `importar` / `atualizar` / `contexto` | Preservados | Comandos legados continuam disponíveis para ler e testar dados `v1` sem reescrever arquivos antigos. |

## Limites de Segurança e Restrições

- **Inspeção somente leitura:** Nunca escreve nas pastas analisadas nem executa código, hooks ou comandos encontrados nelas.
- **Sem leitura de conteúdo:** `init`, `decide`, `context` e `check` inspecionam apenas nomes de entrada e metadados de caminho (`lstat`/`realpath`), nunca o conteúdo dos arquivos referenciados.
- **Referências bloqueadas:** Rejeita caminhos absolutos, travessia `..`, links simbólicos/junctions que escapem da raiz, `.env*`, chaves privadas (`.pem`, `.key`, `.p12`, `.pfx`, `.ssh/*`) e arquivos de credenciais/segredos.
- **Texto não confiável:** Os textos registrados são sanitizados em linha, enquadrados como dados não confiáveis e marcados por heurística quando contêm padrões semelhantes a instruções maliciosas. Isso **não** oferece proteção absoluta contra injeção de instruções; revisão humana continua obrigatória.

## Execução dos Testes e Comparação

```bash
node --test tests/legacy.test.mjs tests/poc-flow.test.mjs tests/poc-security.test.mjs
node tests/benchmark.mjs
```

## Resumo Comparativo de Linguagens (Issue `#9` — Aberta)

| Critério | Node.js (JS/TS) | Go | Python |
| --- | --- | --- | --- |
| Distribuição multiplataforma | Exige runtime Node ou empacotamento SEA | Binário estático único por SO/arquitetura | Exige runtime Python / venv / pipx |
| Desempenho de inicialização | Moderado (~40–100 ms) | Muito rápido (~5–15 ms) | Moderado (~30–80 ms) |
| Ecossistema CLI e JSON | Amplo (`node:util`, `node:test`, npm) | Biblioteca padrão sólida (`os`, `path`, `encoding/json`) | Biblioteca padrão sólida (`argparse`, `pathlib`, `json`) |
| Acessibilidade a contribuidores | Muito alta | Média-alta (sintaxe enxuta) | Muito alta |
| Custo de manutenção | Baixo sem deps; sobe com árvore npm | Muito baixo (tipagem estática, binário único, stdlib) | Baixo-médio (atrito de versões/empacotamento) |

**Recomendação preliminar para `#9` (sem oficializar):** Preferir **Go** para a CLI definitiva distribuída (binário único offline, inicialização imediata, ótima portabilidade de caminhos/symlinks e zero dependência de runtime para iniciantes), mantendo Node.js sem dependências apenas nesta prova de conceito reversível até a decisão formal na Issue `#9`.
