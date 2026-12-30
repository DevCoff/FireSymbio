# FireSymbio · Validação da Etapa 01B (Eficiência, Relevância e Confiabilidade)

[English](poc-01b.md) | [Guia da Etapa 01A](poc-01a.pt-BR.md) | [ADR-0001 (Go)](adr/0001-implementation-language-go.pt-BR.md)

> **Estado experimental:** O protótipo em Node.js é preservado como referência funcional e comparativa antes da transição para Go. Ainda não há release pública.

## Novidades da Etapa 01B

### 1. Contexto Compacto (`--compact`)

O modo detalhado continua como padrão. A opção `--compact` reduz o custo de formatação mantendo IDs, decisões, referências essenciais, aviso de dados não confiáveis, alertas de referência quebrada/texto suspeito e o limite estrito `--max-chars` sem cortar decisões no meio:

```bash
node firesymbio.mjs context loja "Corrigir confirmação do carrinho" --max-chars 1500 --compact
```

- Os dados armazenados nunca são alterados por `context` ou `--compact`.
- O limite mínimo aceito em `--max-chars` é `120`, impedindo que o aviso de segurança seja truncado.

### 2. Aliases Configuráveis por Projeto (`alias` / `--no-aliases`)

Permite configurar sinônimos simples e locais ao projeto, totalmente offline (sem dicionário global, IA ou APIs externas):

```bash
node firesymbio.mjs alias loja carrinho "cesta,cart"
node firesymbio.mjs alias loja rodape "footer"
node firesymbio.mjs context loja "Fix cart confirmation"
node firesymbio.mjs context loja "Fix cart confirmation" --no-aliases
```

- A expansão ocorre em 1 salto apenas no projeto atual e pontua abaixo de correspondências diretas.
- Verbos genéricos de tarefa (ex.: `validar`, `corrigir`, `fix`, `update`) são ignorados na correspondência para evitar falsos positivos.

### 3. Confiabilidade e Gravações Simultâneas

- Lock atômico por projeto (`<id>.json.lock` com flag `wx`) serializa gravações simultâneas (`decide`, `alias`, `init`), impedindo perda de atualizações e IDs duplicados.
- `rename` atômico com tentativas protege contra travas transitórias do Windows sem destruir dados anteriores.
- Validação estrita na leitura detecta JSON corrompido, entradas malformadas e IDs duplicados sem sobrescrever o arquivo existente.

## Como Reproduzir Testes e Benchmarks da Etapa 01B

```bash
# Suíte completa (18 testes)
node --test tests/legacy.test.mjs tests/poc-flow.test.mjs tests/poc-security.test.mjs tests/poc-reliability.test.mjs tests/poc-relevance.test.mjs

# Benchmark de escala (10, 50, 100, 500 e 1.000 decisões; separa inicialização da CLI do processamento)
node tests/benchmark-scale.mjs

# Benchmark de relevância (com e sem aliases por projeto em PT/EN/sinônimos/ambiguidades)
node tests/benchmark-relevance.mjs
```

> **Ressalva métrica:** Caracteres **não** equivalem a tokens de modelos de IA nem comprovam isoladamente ganho de produtividade.
