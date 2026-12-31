# FireSymbio

[English](README.md)

Criatividade humana. Inteligência artificial. Evolução compartilhada.

O FireSymbio é uma CLI open source e offline-first que ajuda desenvolvedores a registrar decisões técnicas de projetos, selecionar apenas o que importa para a tarefa atual e detectar referências quebradas ou inseguras antes de compartilhar contexto com assistentes de IA.

## Problema Resolvido

Trocar de conversa ou de ferramenta de IA costuma exigir reexplicar regras do projeto ou colar anotações extensas cheias de itens desatualizados ou irrelevantes. O FireSymbio armazena decisões localmente fora do repositório, filtra apenas decisões vigentes de forma determinística e verifica se os arquivos referenciados continuam dentro da raiz do projeto.

## Estado Experimental Atual

O FireSymbio está em **fase experimental** pronta para uso diário local em Windows e Linux.

- **Implementação principal:** Go (`go.mod`, zero dependências externas, `ADR-0001`).
- **Referência funcional temporária:** protótipo Node.js (`firesymbio.mjs`), mantido apenas para testes de equivalência durante esta fase.
- **Acessibilidade econômica:** *FireSymbio should enable effective human–AI collaboration regardless of the user's financial resources* — funcionamento local e offline, sem assinatura obrigatória, fluxo manual de copiar e colar e orçamentos configuráveis de contexto.
- O planejamento completo segue nas Milestones e Issues do GitHub.

## Suporte de Plataformas

- **Oficial (testado nativamente no CI):** Windows (`windows/amd64`) e Linux (`linux/amd64`, incluindo `go test -race`).
- **Experimental (verificação apenas de compilação):** Linux ARM64 (`linux/arm64`).
- **Futuro (validação nativa adiada):** macOS (`darwin/amd64` e `darwin/arm64` são compilados de forma cruzada no CI sem reivindicar validação nativa nesta fase; acompanhado na Issue `#72`).

## Compilação, Instalação de Usuário e Uso Diário

Exige **Go** (testado com Go 1.27; sem pacotes externos, privilégios administrativos nem chaves de API):

```bash
git clone https://github.com/DevCoff/FireSymbio.git
cd FireSymbio
go build -o dist/firesymbio ./cmd/firesymbio   # use dist/firesymbio.exe no Windows
```

Instalação opcional e reversível por usuário (nunca sobrescreve executáveis desconhecidos; a desinstalação preserva `FIRESYMBIO_HOME`):

- **Windows x64 (PowerShell, sem administrador):**
  ```powershell
  powershell -NoProfile -ExecutionPolicy Bypass -File scripts/install.ps1
  # Para desinstalar mantendo seus dados:
  powershell -NoProfile -ExecutionPolicy Bypass -File scripts/uninstall.ps1
  ```
- **Linux x64 (`~/.local/bin`, sem alterar perfis de shell silenciosamente):**
  ```bash
  sh scripts/install.sh
  # Para desinstalar mantendo seus dados:
  sh scripts/uninstall.sh
  ```

Execute um fluxo local isolado (funciona sem Git; dentro de uma pasta registrada ou subdiretório você pode omitir `<id>`):

```bash
export FIRESYMBIO_HOME=/tmp/firesymbio-demo
mkdir -p /tmp/demo-loja/src
touch /tmp/demo-loja/src/carrinho.js

firesymbio init loja /tmp/demo-loja
cd /tmp/demo-loja
firesymbio decide "Descontar só itens confirmados" \
  --why "Preservar adições posteriores" \
  --tags "carrinho,checkout" \
  --ref "src/carrinho.js"
firesymbio alias carrinho "cesta,cart"
firesymbio list --tag carrinho
firesymbio show DEC-001
firesymbio context "Corrigir confirmação da cesta" --max-chars 600
firesymbio context "Revisar regras do checkout" --ids DEC-001 --compact
firesymbio context "Revisar regras do checkout" --tag carrinho --compact
firesymbio check
```

### Quando o contexto vem vazio

Use `--lang pt-BR` para receber orientações em português. Em scripts, consulte `status` e `omittedIds` com `--format json`. O idioma não altera o JSON. Os dois casos abaixo podem retornar código de saída zero.

| Estado | O que fazer |
|---|---|
| `no_match` | Nenhuma decisão vigente correspondeu à consulta. Tente outros termos ou confira as tags com `firesymbio list`. Se não houver decisões vigentes, use `firesymbio list --all` para consultar o histórico. |
| `omitted_by_budget` | A busca encontrou decisões, mas nenhuma coube. Aumente `--max-chars` e repita a consulta. |

Se apenas parte das decisões couber (`partial`), o aviso pode mostrar só a quantidade omitida.

A ajuda está disponível no comando principal e por subcomando em inglês (padrão) ou português do Brasil:

```bash
./dist/firesymbio --help --lang pt-BR
./dist/firesymbio context --help --lang pt-BR
```

## Privacidade, Segurança e Limitações

- **Offline e custo zero:** Sem APIs externas de IA, sem nuvem e sem telemetria.
- **Inspeção somente leitura:** Nunca altera pastas analisadas, nunca executa scripts/hooks do projeto e nunca lê o conteúdo de arquivos referenciados.
- **Proteção de caminhos:** Bloqueia caminhos absolutos, travessia `..`, symlinks/junctions que escapam da raiz, `.env*`, chaves privadas e arquivos de credenciais.
- **Limitações honestas:** A seleção é lexical (termos, tags e aliases locais por projeto); `check` valida existência de arquivo, não validade semântica; sanitização e avisos de texto suspeito **não** garantem proteção absoluta contra injeção de instruções — revisão humana continua obrigatória.

## Documentação e Testes

- [Princípios Fundamentais](docs/principles.pt-BR.md)
- [ADR-0001: Linguagem Principal Go](docs/adr/0001-implementation-language-go.pt-BR.md)
- [ADR-0002: Licença MPL-2.0](docs/adr/0002-license-mpl-2.0.pt-BR.md)
- [Guia Inicial em Go](docs/go-guide.pt-BR.md)
- [Guia Seguro de Testes Manuais](docs/manual-testing.pt-BR.md)
- [Experimento FS-001: Seleção e Redução de Contexto](docs/experiments/FS-001-context-selection.pt-BR.md)
- [Pacote de Avaliação Independente e Evidências](docs/evaluation.pt-BR.md)
- [Proposta para Próximas Etapas](docs/roadmap-next-stages.pt-BR.md)
- [Regras para Agentes e Contribuidores](AGENTS.md)

Execute a suíte de testes localmente:

```bash
go vet ./...
go test -v ./...
```

## Contribuições

Ideias, relatos de problemas, replicação independente de experimentos e feedback construtivo são bem-vindos via GitHub Issues e Discussions. Consulte [AGENTS.md](AGENTS.md) para as diretrizes permanentes de código, commits (`#15`) e tamanhos (`#13`).

## Licença

O código-fonte do FireSymbio é licenciado sob a **Mozilla Public License 2.0 (`MPL-2.0`)**. Veja [LICENSE](LICENSE) e [ADR-0002](docs/adr/0002-license-mpl-2.0.pt-BR.md).
