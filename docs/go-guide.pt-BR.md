# FireSymbio em Go — Guia Inicial de Manutenção

[English](go-guide.md) | [ADR-0001](adr/0001-implementation-language-go.pt-BR.md)

Este guia breve explica como a implementação em Go do FireSymbio funciona usando exemplos reais do repositório.

## 1. Pacotes (`cmd/` e `internal/`)

Em Go, cada pasta forma um pacote (`package`). Todos os arquivos `.go` na mesma pasta pertencem ao mesmo pacote:

- `cmd/firesymbio/` (`package main`) — gera o executável da CLI (`main.go`, `args.go`, `handlers.go`).
- `internal/*` — pacotes internos que o compilador impede outros repositórios de importar diretamente:
  - `internal/security` — validação de IDs/caminhos, limite de symlinks/junctions, sanitização e dobramento latino.
  - `internal/project` — consulta de metadados na raiz e verificação pontual de `public/index.php` no registro v2, em modo de leitura.
  - `internal/storage` — `FIRESYMBIO_HOME`, lock atômico, escrita temp+rename, validação estrita de JSON.
  - `internal/decisions` — `init`, `decide`, `alias`, `check`.
  - `internal/selector` — tokenização, aliases por projeto (1 salto), pontuação determinística e saída detalhada/`--compact`.
  - `internal/legacy` — compatibilidade preservada da `v0.2.0` (`v1`).

Identificadores iniciados com **Maiúscula** (`SelectContext`, `Decision`) são públicos no pacote; com **minúscula** (`scoreDecision`, `readJSONStrict`) são privados ao pacote.

## 2. Structs e Tags JSON

Structs definem estruturas de dados fixas. As tags entre crases mapeiam campos Go para as chaves exatas do JSON (veja `internal/storage/validate.go`):

```go
type Decision struct {
	ID           string   `json:"id"`
	Decision     string   `json:"decision"`
	Why          string   `json:"why"`
	Tags         []string `json:"tags"`
	Refs         []string `json:"refs"`
	Status       string   `json:"status"`
	Replaces     *string  `json:"replaces"`
	SupersededBy *string  `json:"supersededBy"`
	SupersededAt string   `json:"supersededAt,omitempty"`
	CreatedAt    string   `json:"createdAt"`
}
```

`*string` é um ponteiro para string: quando `nil`, gera `null` no JSON (igual ao Node.js). `omitempty` omite campos opcionais vazios.

## 3. Funções e Tratamento Explícito de Erros

Go não usa `try/catch`. Funções retornam `(valor, error)` e quem chama trata `if err != nil` logo em seguida (veja `internal/decisions/decisions.go`):

```go
safeID, err := security.ValidateID(id)
if err != nil {
	return storage.ProjectRecord{}, err
}
```

`defer` garante limpeza ao sair da função, mesmo se houver erro (como liberar o lock em `internal/storage/lock.go`):

```go
defer func() { _ = os.Remove(lockPath) }()
```

## 4. Leitura Segura de JSON

Em `internal/storage/store.go`, `readJSONStrict` protege memória e integridade:

```go
raw, err := io.ReadAll(io.LimitReader(f, MaxStoreFileBytes+1))
```

A função limita leituras a 10 MiB, remove BOM UTF-8 opcional, decodifica o JSON, rejeita bytes extras/truncados e valida o esquema (`ValidateProjectRecord`) antes de aceitar os dados.

## 5. Testes (pacote `testing`)

Arquivos de teste terminam com `_test.go` (veja `tests/equivalence/`). Go oferece `t.TempDir()` (pasta temporária removida automaticamente) e `t.Setenv()` (variável de ambiente restaurada ao fim do teste):

```bash
go test -v ./...
```

O arquivo `tests/equivalence/equivalence_test.go` compila o binário Go e executa os mesmos comandos em Go e em `node firesymbio.mjs` para garantir equivalência comportamental.

## 6. Formatação, Verificação e Compilação Cruzada

```powershell
# Formatar código no padrão oficial
gofmt -w cmd/ internal/ tests/equivalence/

# Análise estática de erros comuns
go vet ./...

# Compilar executável Windows (não versionado no Git)
go build -o dist/firesymbio.exe ./cmd/firesymbio

# Compilar para Linux x64 a partir do Windows (PowerShell)
$env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="amd64"
go build -o dist/firesymbio-linux-amd64 ./cmd/firesymbio
```
