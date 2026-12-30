# ADR-0001: Adotar Go como Linguagem Principal da CLI

[English](0001-implementation-language-go.md)

- **Status:** Aceita (aprovada pelo proprietário após a Etapa 01B; Issue `#9` permanece aberta no GitHub até revisão/merge final)
- **Data:** 2026-12-29
- **Issues relacionadas:** `Refs #9, #8, #13, #15, #23, #66, #72`

## Contexto

O FireSymbio é uma CLI offline-first, de custo zero e focada em segurança, voltada a desenvolvedores em Windows, Linux e macOS — incluindo iniciantes.

As Etapas 01A e 01B validaram o fluxo principal (`init`, `decide`, `context`, `alias`, `check` e compatibilidade legada `v1`) em um protótipo reversível Node.js ESM sem dependências. A Etapa 01C implementou o núcleo inicial em Go (`go1.27.5 windows/amd64`, zero dependências externas) e comprovou equivalência funcional byte a byte com o Node.js.

### Evidências Medidas vs. Estimativas Anteriores

- **Estimativas da Etapa 01B (antes da instalação do Go):**
  - Inicialização estimada de ~5–15 ms e memória base baixa (~5–15 MB).
- **Métricas corrigidas pelo SO na Etapa 01D (mesma máquina Windows x64, `psapi.dll!GetProcessMemoryInfo` para ambos os processos):**
  - Inicialização fria (1ª execução `--help`): Node.js **96,60 ms** vs. Go **207,71 ms** (medição observada na 1ª execução de cópia nova do binário).
  - Inicialização aquecida (`--help`, 15 rodadas): Node.js **89,25 ms** mediana (**96,06 ms** p95) vs. Go **23,77 ms** mediana (**24,35 ms** p95).
  - Execução aquecida ponta a ponta (`context --compact`, 10–1.000 decisões, 11 rodadas): Node.js **96,90–105,60 ms** mediana vs. Go **25,50–37,04 ms** mediana (**2,9x–3,8x mais rápido**).
  - Pico de Working Set medido pelo SO (Peak OS RSS): Node.js **40,99–44,87 MB** vs. Go **6,78–11,85 MB** (**3,8x–6,0x menor**).
  - Pico de Commit privado medido pelo SO (`PeakPagefileUsage`): Node.js **23,99 MB** (`--help`) / **56,15–58,40 MB** (`context`) vs. Go **44,47 MB** (`--help`) / **44,66–49,26 MB** (`context`).
  - Binário estático único (`CGO_ENABLED=0`): **4,89 MB** (`windows/amd64`), **4,54–4,83 MB** em alvos Linux/macOS.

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
