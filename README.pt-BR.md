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

## Primeiros passos

Vamos guardar uma regra do carrinho de compras e recuperar seu motivo em outra conversa. Se já instalou o FireSymbio, pule para [Sua primeira decisão](#sua-primeira-decisão).

### Instale uma vez

Use Go 1.27 e um terminal comum, sem administrador ou chave de API. Confira a versão com `go version`. Se já tem o código, abra a pasta que contém `go.mod`. Para obtê-lo com Git, execute:

```sh
git clone https://github.com/DevCoff/FireSymbio.git
cd FireSymbio
```

Escolha **apenas o seu sistema**. O instalador já compila o programa e recusa sobrescrever executáveis desconhecidos.

**Windows x64 (PowerShell)**

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/install.ps1
```

Abra um novo PowerShell para carregar o PATH atualizado.

**Linux x64 (Bash)**

```bash
sh scripts/install.sh
export PATH="$HOME/.local/bin:$PATH"
```

A segunda linha vale para o terminal atual. Repita-a em novos terminais se necessário. O instalador não edita seu perfil.

### Sua primeira decisão

Use um terminal dedicado ao exemplo. Confira a instalação com `firesymbio --help --lang pt-BR`. Escolha um bloco abaixo para criar uma pasta temporária e separar os dados da demonstração dos seus projetos. Se a preparação falhar, pare aqui.

**Windows (PowerShell)**

```powershell
$demo = Join-Path $env:TEMP ([guid]::NewGuid().ToString())
$env:FIRESYMBIO_HOME = Join-Path $demo 'store'
New-Item -ItemType Directory -Path "$demo/shop" -ErrorAction Stop | Out-Null
Set-Location -LiteralPath "$demo/shop"
```

**Linux (Bash)**

```bash
demo=$(mktemp -d) && mkdir "$demo/shop" && cd "$demo/shop" && export FIRESYMBIO_HOME="$demo/store"
```

Na mesma janela, registre a pasta atual (`.`), grave uma regra com seu motivo e procure a regra. O ID `loja` é opcional após o registro se você estiver nessa pasta ou em uma subpasta.

```sh
firesymbio init loja .
firesymbio decide "No carrinho, descontar só itens confirmados" --why "Preservar adições posteriores"
firesymbio context "Corrigir carrinho"
```

Procure estas duas linhas na resposta:

```text
DEC-001 [ACTIVE] No carrinho, descontar só itens confirmados
  Why: Preservar adições posteriores
```

`Why` indica o motivo. Revise a regra, remova dados sensíveis e cole o trecho relevante na conversa com a IA. Experimente pedir **“Como corrigir o carrinho sem perder produtos adicionados depois da confirmação?”** O FireSymbio não envia nada à IA.

### Depois da primeira busca

Na mesma demonstração, adicione uma segunda regra com a tag `carrinho` e associe `cesta` a ela. Procure `DEC-002` na resposta. Use `list` e `show` para conferir o registro e `--ids` ou `--tag` para escolher o contexto diretamente.

```sh
firesymbio decide "Reservar estoque por dez minutos" --why "Liberar reservas abandonadas" --tags carrinho
firesymbio alias carrinho "cesta,cart"
firesymbio context "Revisar cesta"
firesymbio list --tag carrinho
firesymbio show DEC-002
firesymbio context "Revisar estoque" --ids DEC-002 --compact
firesymbio context "Revisar estoque" --tag carrinho --compact
firesymbio check
```

Em um projeto real, acrescente `--ref` ao `decide` com um caminho relativo existente. `check` verifica as referências. **Feche o terminal da demonstração antes de usar seus projetos** para deixar de usar o armazenamento temporário. A pasta de teste permanece no diretório temporário do sistema.

### Quando o contexto vem vazio

Use `--lang pt-BR` para receber orientações em português. Em scripts, consulte `status` e `omittedIds` com `--format json`. O idioma não altera o JSON. Os dois casos abaixo podem retornar código de saída zero.

| Estado | O que fazer |
|---|---|
| `no_match` | Nenhuma decisão vigente correspondeu à consulta. Tente outros termos ou confira as tags com `firesymbio list`. Se não houver decisões vigentes, use `firesymbio list --all` para consultar o histórico. |
| `omitted_by_budget` | A busca encontrou decisões, mas nenhuma coube. Aumente `--max-chars` e repita a consulta. |

Se apenas parte das decisões couber (`partial`), o aviso pode mostrar só a quantidade omitida.

Consulte `firesymbio context --help --lang pt-BR` para ver todas as opções. Para compilar sem instalar, execute `go build -o dist/firesymbio ./cmd/firesymbio` na pasta do código (use `dist/firesymbio.exe` no Windows). Ao mudar de pasta, use o caminho absoluto do executável no lugar de `firesymbio`.

### Desinstale apenas se necessário

Na pasta do código, execute o comando do seu sistema. Suas decisões serão preservadas.

**Windows**

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/uninstall.ps1
```

**Linux**

```bash
sh scripts/uninstall.sh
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
