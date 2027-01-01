# FS-003 · Expressões locais e resumo compacto

[English](FS-003-compact.md) · [Dados de entrada e scripts](../../tests/experiments/fs003/) · [Execuções registradas](../evidence/fs-003/)

O seletor passou de 8 para **12 conjuntos exatos em 12 perguntas**. O modelo local acertou 8 respostas com a saída completa e 4 com a compacta. O modo completo continua como padrão. Use `--compact` quando houver pouco espaço e confira as decisões originais antes de agir.

| CLI e formato | Conjuntos exatos | Regras recuperadas | Respostas certas | Caracteres do resumo | Tokens de entrada |
| --- | ---: | ---: | ---: | ---: | ---: |
| Completo anterior, `dfdd1e8` | 8/12 | 10/14 | 7/12 | 3317 | 2093 |
| Completo atual | 12/12 | 14/14 | 8/12 | 3813 | 2257 |
| Compacto atual | 12/12 | 14/14 | 4/12 | 2131 | 1753 |

Nenhum modo trouxe regras indevidas. Os quatro controles adicionais usaram fragmentos ou palavras fora de ordem. Todos os modos retornaram seleções vazias nesses controles. Eles ficaram fora dos totais de acertos e de tamanho.

## O que mudou

- Cadastramos os mesmos sinônimos em cada armazenamento novo. A busca por expressões preserva a ordem e a separação das palavras. Um sinônimo distintivo no enunciado da decisão pode bastar mesmo sem uma tag correspondente. O seletor recuperou a segunda regra das duas perguntas com pares, uma tag composta no acervo e um termo do enunciado na oficina.
- Os dois formatos atuais retornaram os mesmos IDs nas 16 entradas. O compacto omite motivos e caminhos verificados e preserva avisos. Usou 44,1% menos caracteres nos resumos e 22,3% menos tokens na entrada total em relação ao completo atual. Os pedidos completos cresceram 164 tokens ao todo em relação à versão anterior, que omitia quatro regras.
- Em uma verificação separada, a repetição do [FS-002](FS-002-handoff.pt-BR.md) nas mesmas cinco cópias reproduziu os 20 resumos padrão e validou 25 referências. O registro passou a identificar PHP em p1 e `Readme.md` em p3. O rastreamento no Linux mostrou aberturas de diretórios e consultas de metadados. Não observamos abertura de arquivos dos projetos nem chamadas de rede. Os metadados de 926 entradas fora de `.git` permaneceram iguais.

## Método e limites

Cada um dos dois projetos fictícios tem cinco regras e cinco sinônimos cadastrados. Fixamos perguntas, controles e gabarito em `a34b52a` antes da implementação. Eles foram elaborados com conhecimento das regras para testar o comportamento proposto. A amostra é pequena e serve para diagnóstico. Não permite estimar a precisão geral nem a produtividade em programação. A partir de agora, use esses casos para testar regressões.

A seleção recebeu apenas a pergunta. Geramos cada resumo duas vezes e exigimos saídas idênticas. O modelo local opcional foi o Qwen2.5-0.5B-Instruct Q4_K_M com as mesmas instruções e o mesmo avaliador do FS-002. Em cada pergunta independente, venceu a alternativa de maior pontuação entre A e D, sem abstenção. A contagem de tokens inclui a pergunta repetida e as alternativas e exclui a resposta. A contagem de caracteres exclui a quebra de linha final. Como o formato muda vários campos ao mesmo tempo, o teste não isola a causa da diferença nos acertos.

## Reprodução

Na raiz do repositório, use Python 3.11 ou posterior para conferir os registros e totais sem instalar um modelo. A verificação compara as escolhas com as pontuações gravadas. Uma nova contagem de tokens exige o tokenizador.

```bash
P=tests/experiments/fs003
python3 -B "$P/test_fs003.py"
python3 -B "$P/summarize.py"
```

Com Go 1.27 e um clone que contenha o commit de base, compile as duas versões. Use uma pasta temporária nova fora dos projetos analisados. Omita `--model` para coletar só decisões e textos. Para medir os acertos, defina `MODEL` com o caminho local do arquivo GGUF e siga as [instruções de execução do FS-002](../../tests/experiments/pilot/README.pt-BR.md). Pequenas diferenças numéricas podem mudar as escolhas.

```bash
D=$(mktemp -d)
mkdir "$D/base"
git archive dfdd1e8 | tar -x -C "$D/base"
(cd "$D/base" && go build -o "$D/previous" ./cmd/firesymbio)
go build -o "$D/current" ./cmd/firesymbio
python3 -B "$P/measure.py" "$D/previous" --model "$MODEL" > "$D/baseline.jsonl"
python3 -B "$P/measure.py" "$D/current" --model "$MODEL" > "$D/full.jsonl"
python3 -B "$P/measure.py" "$D/current" --compact --model "$MODEL" > "$D/compact.jsonl"
python3 -B "$P/summarize.py" "$D"
```
