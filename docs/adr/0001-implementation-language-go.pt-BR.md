# ADR-0001: Adotar Go como Linguagem Principal da CLI

[English](0001-implementation-language-go.md)

- **Status:** Proposta (direção aprovada pelo proprietário; pendente de revisão antes de encerrar a Issue `#9`)
- **Data:** 2026-12-29
- **Issues relacionadas:** `Refs #9, #8, #13, #15, #23, #66, #72`

## Contexto

O FireSymbio é uma CLI offline-first, de custo zero e focada em segurança, voltada a desenvolvedores em Windows, Linux e macOS — incluindo iniciantes.

As Etapas 01A e 01B validaram o fluxo principal (`init`, `decide`, `context`, `alias`, `check` e compatibilidade legada `v1`) por meio de um protótipo reversível em Node.js ESM sem dependências.

### Evidências Medidas (PoC Node.js v24.22.3) vs. Estimativas

- **Medido (PoC Node.js, Windows):**
  - Inicialização mínima da CLI (`--help`): mediana de **71,65 ms** / p95 de **105,86 ms**.
  - Processamento em memória (seleção + checagem de refs + formatação): mediana de **1,80 ms** (10 decisões) a **10,70 ms** (1.000 decisões).
  - Invocação completa da CLI: mediana de **77,20 ms** (10) a **98,23 ms** (1.000) — **89% a 97% do tempo é inicialização do runtime**, não a lógica de seleção.
  - Memória (RSS do processo Node.js): **46,8 MB** (10) a **76,8 MB** (1.000).
- **Estimativas para Go (não medidas localmente — `go` não está instalado nesta máquina):**
  - Inicialização a frio estimada: ~5–15 ms; binário estático com RSS base baixo (~5–15 MB).
  - Esses valores permanecem como estimativas até validação real após a instalação do Go.

## Decisão

Adotar **Go** como linguagem principal da CLI definitiva do FireSymbio, sob as seguintes diretrizes:

1. **Biblioteca padrão em primeiro lugar:** Priorizar a stdlib do Go (`flag`, `os`, `path/filepath`, `encoding/json`, `unicode`, `testing`), evitando frameworks e dependências desnecessárias.
2. **Preservar contratos:** Manter o formato JSON `v2`, a compatibilidade somente leitura com `v1`, os subcomandos da CLI, os códigos de saída (`0`, `1`, `2`), o funcionamento offline e os limites de segurança.
3. **Preservar o protótipo Node.js na transição:** Manter o protótipo como referência funcional e oráculo para testes de equivalência caixa-preta até confirmar paridade em Go.
4. **Compatibilidade multiplataforma:** Suportar Windows, Linux e macOS de forma nativa (`filepath.EvalSymlinks`, `filepath.Rel`, lock atômico de arquivo e rename com retry no Windows).
5. **Ferramentas idiomáticas e padrões do projeto:** Adotar `gofmt`, `go vet` e `go test`, mantendo as Issues `#13` (limites de tamanho) e `#15` (Conventional Commits).

## Alternativas Consideradas

| Opção | Pontos fortes | Por que não foi escolhida como principal |
| --- | --- | --- |
| **Node.js (JS/TS)** | Prototipação ágil; base enorme de contribuidores; já executa a PoC 01A/01B. | Exige runtime Node ou empacotamento SEA complexo; piso medido de ~72 ms de startup e ~47–77 MB de RSS. |
| **Python** | Muito acessível; stdlib robusta. | Atrito de distribuição para o usuário final (versões Python/venv/pipx); inicialização mais lenta que binário nativo. |
| **Rust** | Desempenho e segurança de memória no topo; binário único. | Curva de aprendizado mais íngreme e menor velocidade de manutenção para uma CLI focada em simplicidade. |

## Benefícios

- Binário estático único e offline por SO/arquitetura (zero instalação de runtime para iniciantes).
- Biblioteca padrão estável e alinhada ao princípio de zero/mínimas dependências.
- Tipagem estática, sintaxe concisa, formatador (`gofmt`), analisador (`go vet`) e runner de testes/benchmarks (`go test`) nativos.
- Compilação cruzada simples (`GOOS`/`GOARCH`) para Windows, Linux e macOS.

## Limitações

- Exige instalação do compilador Go para contribuidores e manutenção.
- Tratamento de erros explícito (`if err != nil`) pode parecer mais verboso no início.
- Peculiaridades de lock de arquivos e symlinks/junctions no Windows continuam exigindo testes multiplataforma dedicados.

## Consequências

- **Sem reescrita na Etapa 01B:** O protótipo Node.js segue como referência ativa na branch `feature/context-proof`.
- **Próxima etapa (migração para Go):** Implementar a CLI em Go por pacotes coesos com suíte de equivalência executando os mesmos cenários contra os binários Node.js e Go antes de aposentar o protótipo.
- **Documentação e aprendizado:** Manter guias bilíngues claros sobre compilação, testes e conceitos essenciais de Go para o proprietário e contribuidores.
