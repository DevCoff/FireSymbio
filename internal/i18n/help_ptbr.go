// SPDX-License-Identifier: MPL-2.0
package i18n

const mainHelpPTBR = `FireSymbio CLI (núcleo experimental em Go) | firesymbio <comando> [opções]

Comandos principais (nomes mantidos em inglês):
  init <id> <pasta>                Associa um ID a uma pasta explícita (somente leitura)
  decide [id] "<texto>" --why "<m>" Registra decisão vigente (--tags, --ref, --replaces)
  context [id] "<tarefa>"          Seleciona decisões vigentes (--ids, --tag, --max-chars, --compact, --no-aliases)
  handoff [id] "<tarefa>"          Prepara um resumo offline para revisar e copiar (--pending, --ids, --tag, --no-paths, --compact)
  list [id]                        Lista decisões (--all, --superseded, --tag, --format)
  show [id] <DEC-ID>               Exibe detalhes e histórico de substituição (--format)
  alias [id] <termo> "<a,b>"       Configura sinônimos locais do projeto (offline)
  check [id]                       Verifica referências sem alterar arquivos (--format)
  (Omita [id] ao executar dentro de uma pasta de projeto registrada ou subdiretório.)

Opções globais:
  -h, --help                       Exibe ajuda geral ou por comando (ex.: firesymbio context --help)
  --lang en|pt-BR                  Define o idioma da ajuda e das mensagens da CLI

Exemplo rápido:
  firesymbio init loja ./exemplo
  firesymbio decide loja "Descontar só itens confirmados" --why "Preservar adições" --tags "carrinho" --ref "src/carrinho.js"
  firesymbio context loja "Corrigir carrinho" --max-chars 600
  firesymbio check loja

Comandos legados v0.2.0 (compatibilidade JSON v1, isolados da base v2):
  analisar [pasta] | iniciar <id> [pasta] | importar <id> <arquivo.json>
  atualizar <id> | registrar <id> "<nota>" | contexto <id> | gerar <id> [--modo revisar]

Códigos de saída do check: 0 = referências válidas, 2 = referências quebradas/inválidas, 1 = erro de uso/armazenamento.`

var commandHelpPTBR = map[string]string{
	"handoff": `Uso: firesymbio handoff [id] "<tarefa>" [opções]

Exibe um resumo para revisão manual em texto compatível com Markdown, com decisões vigentes e caminhos verificados.
Omita [id] dentro de um projeto registrado. A tarefa seleciona decisões na ausência de --ids ou --tag.

Opções:
  --pending "<item>"   Inclui uma pendência só neste resumo (repetível)
  --ids <DEC-ID,...>   Inclui apenas essas decisões vigentes, na ordem indicada
  --tag <tag>          Inclui apenas decisões vigentes com essa tag (incompatível com --ids)
  --no-paths           Omite os caminhos verificados e preserva os motivos
  --compact            Omite motivos e caminhos verificados, mantém os avisos
  --no-aliases         Desativa os aliases na seleção automática
  --max-chars <N>      Limite em caracteres Unicode sem a quebra final (padrão 1500, mínimo 120)
  --lang en|pt-BR      Idioma dos rótulos do resumo

Revise o texto livre em busca de segredos. A verificação confirma a existência dos caminhos sem ler os arquivos referenciados.
Aumente o limite se houver decisões omitidas ou se a tarefa e as pendências não couberem.

Exemplo:
  firesymbio handoff loja "Retomar checkout" --tag carrinho --pending "Testar carrinho vazio" --lang pt-BR`,

	"init": `Uso: firesymbio init <id> <pasta> [--lang en|pt-BR]

Associa um identificador em minúsculas a uma pasta explícita em modo somente leitura.
Verifica nomes e tipos na raiz e, quando aplicável, metadados de public/index.php.
Grava os dados fora da pasta analisada e não lê o conteúdo dos arquivos.

Exemplo:
  firesymbio init loja ./meu-projeto`,

	"decide": `Uso: firesymbio decide <id> "<decisão>" --why "<motivo>" [opções]

Registra uma decisão vigente com identificador estável (DEC-001, ...).

Opções:
  --why "<motivo>"     Justificativa obrigatória da decisão
  --tags "a,b"         Tags separadas por vírgula para seleção determinística
  --ref "<caminho>"    Caminho relativo dentro da raiz (repetível; bloqueia segredos/travessia)
  --replaces <DEC-ID>  Substitui decisão vigente no mesmo projeto preservando histórico
  --lang en|pt-BR      Idioma das mensagens da CLI

Exemplo:
  firesymbio decide loja "Descontar só itens confirmados" --why "Preservar adições" --tags "carrinho,checkout" --ref "src/carrinho.js"`,

	"context": `Uso: firesymbio context [id] "<tarefa>" [opções]

Seleciona decisões vigentes automaticamente para a tarefa ou de forma explícita via --ids ou --tag.
Adapta automaticamente para formato compacto quando --max-chars for restrito, sem cortar decisões no meio.
Sem correspondência (no_match), revise os termos ou a tag.
Se nenhuma decisão couber (omitted_by_budget), aumente --max-chars.

Opções:
  --ids <DEC-ID,...>   Seleciona exclusivamente os IDs vigentes informados na ordem (incompatível com --tag)
  --tag <tag>          Seleciona exclusivamente decisões vigentes com a tag normalizada (incompatível com --ids)
  --max-chars <N>      Limite de Unicode code points do conteúdo (sem contar a quebra de linha final do stdout; padrão: 1500, mínimo: 120)
  --compact            Força saída compacta
  --no-aliases         Desativa expansão por aliases locais do projeto (apenas seleção automática)
  --format text|json   Formato de saída (padrão: text; contrato JSON permanece estável)
  --lang en|pt-BR      Idioma das mensagens da CLI

Exemplos:
  firesymbio context loja "Corrigir confirmação do carrinho" --max-chars 300
  firesymbio context "Revisar arquitetura" --ids DEC-001,DEC-004 --compact
  firesymbio context "Auditar segurança" --tag seguranca --compact`,

	"alias": `Uso: firesymbio alias <id> <termo> "<alias1,alias2>" [--lang en|pt-BR]

Configura sinônimos locais ao projeto (1 salto, offline, sem dicionário global).
Use aspas em expressões. As palavras devem aparecer juntas e na ordem cadastrada.

Exemplo:
  firesymbio alias loja carrinho "cesta,cart"`,

	"check": `Uso: firesymbio check <id> [--format text|json] [--lang en|pt-BR]

Verifica se a pasta raiz e todas as referências de decisões vigentes existem dentro da raiz.
Somente leitura: nunca modifica arquivos do projeto nem o JSON armazenado.

Códigos de saída:
  0  Todas as referências vigentes existem na raiz (não comprova validade semântica)
  2  Raiz ausente, arquivo ausente, referência bloqueada ou link escapando da raiz
  1  Erro de uso, validação ou arquivo corrompido

Exemplo:
  firesymbio check loja
  firesymbio check`,

	"list": `Uso: firesymbio list [id] [--all|--superseded] [--tag <tag>] [--format text|json] [--lang en|pt-BR]

Lista decisões registradas em ordem determinística. Por padrão exibe apenas decisões vigentes.
Omita [id] ao executar dentro de um projeto registrado ou subdiretório dele.

Opções:
  --all                Inclui decisões vigentes e substituídas
  --superseded         Exibe apenas decisões substituídas
  --tag <tag>          Filtra por tag (sem distinção de maiúsculas ou acentos)
  --format text|json   Formato de saída (padrão: text)
  --lang en|pt-BR      Idioma das mensagens da CLI

Exemplos:
  firesymbio list
  firesymbio list --all --tag security --format json`,

	"show": `Uso: firesymbio show [id] <DEC-ID> [--format text|json] [--lang en|pt-BR]

Exibe texto completo, justificativa, tags, referências, status e cadeia de substituição da decisão.
Omita [id] ao executar dentro de um projeto registrado ou subdiretório dele.

Exemplos:
  firesymbio show DEC-001
  firesymbio show loja DEC-002 --format json`,
}
