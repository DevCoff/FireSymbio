# FS-004 · Quais campos fazem diferença na retomada?

[English](FS-004-fields.md) · [Dados e scripts](../../tests/experiments/fs004/) · [Evidências](../evidence/fs-004/)

Com `handoff --no-paths`, o Qwen2.5-0.5B-Instruct Q4_K_M acertou as mesmas perguntas que com o resumo completo nos dois conjuntos. A entrada usou 7,1% menos tokens nas perguntas novas e 6,3% menos no teste de regressão. Para revisar os caminhos, use o formato completo padrão. Quando bastarem as decisões e os motivos, `--no-paths` mantém ambos e ainda informa a quantidade de referências sem verificação. Revise o texto livre antes de compartilhar.

| Formato | Acertos novos | Tokens de entrada | Acertos anteriores | Tokens de entrada |
| --- | ---: | ---: | ---: | ---: |
| Completo | 13/16 | 3084 | 8/12 | 2257 |
| Sem caminhos | 13/16 | 2865 | 8/12 | 2115 |
| Sem motivos | 13/16 | 2808 | 6/12 | 2063 |
| Sem ambos, cabeçalho original | 12/16 | 2589 | 6/12 | 1921 |
| Compacto | 10/16 | 2365 | 4/12 | 1753 |

Nas perguntas novas, o compacto acertou duas que o completo errou e errou cinco que o completo acertou. Retirar só os motivos manteve os acertos nas perguntas novas e perdeu dois nas anteriores. Escolhemos a opção sem caminhos depois de examinar os novos resultados. O teste de regressão reaproveita as respostas dos formatos completo e compacto do [FS-003](FS-003-compact.pt-BR.md) e acrescenta 36 previsões novas. Os dois conjuntos são apresentados separadamente.

## O que ficou constante

Fixamos os dois projetos fictícios, as oito regras de cada um, as perguntas e o gabarito balanceado em `38d69f3` antes de medir as respostas. Doze perguntas usam uma decisão e quatro usam duas. O seletor recebeu apenas a pergunta e recuperou as 20 decisões necessárias sem extras dentro do limite padrão. A comparação rejeita mudanças na ordem ou no texto das decisões entre formatos.

Retiramos apenas as linhas identificadas nos resumos verificados em português. Os quatro primeiros formatos mantêm o cabeçalho completo. A comparação do quarto com o compacto isola, em conjunto, o cabeçalho mais curto e a retirada do título das decisões vigentes. A CLI gera diretamente os formatos completo e compacto. Depois da medição inicial, adicionamos `--no-paths` e verificamos que o texto coincide byte a byte com a retirada de caminhos nas 28 perguntas pontuadas. Os formatos sem os motivos e sem ambos os campos com o cabeçalho original continuam experimentais.

A cada pergunta, o modelo começou com o contexto limpo e escolheu a letra de maior pontuação entre A e D. Os tokens de entrada incluem o pedido inteiro, com a pergunta repetida e as alternativas, e excluem a resposta. As regras são curtas e factuais. Os autores conheciam as regras e o modelo precisava escolher uma alternativa. Os números não demonstram equivalência para outros modelos, perguntas abertas, mudanças em código ou tarefas que peçam justificativas ou nomes de arquivos.

## Reprodução na raiz do repositório

Python 3.11 ou posterior permite conferir os registros, pontuações, totais e mudanças por pergunta. Gerar os 80 textos novos exige Go 1.27. O coletor verifica os três formatos da CLI usando arquivos vazios temporários e armazenamento isolado.

```bash
P=tests/experiments/fs004
python3 -B "$P/test_fs004.py"
python3 -B "$P/summarize.py"
go build -o dist/firesymbio ./cmd/firesymbio
python3 -B "$P/collect.py" dist/firesymbio > dist/packets-004.jsonl
```

Para repetir a inferência local opcional, defina `MODEL` com o caminho do arquivo GGUF e use o [ambiente do FS-002](../../tests/experiments/pilot/README.pt-BR.md). Pequenas diferenças numéricas podem mudar escolhas próximas.

```bash
D=$(mktemp -d)
python3 -B "$P/collect.py" dist/firesymbio --model "$MODEL" > "$D/fresh.jsonl"
python3 -B "$P/replay.py" "$MODEL" > "$D/regression.jsonl"
python3 -B "$P/summarize.py" "$D"
```
