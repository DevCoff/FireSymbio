# FS-002 · Retomada de contexto em cinco projetos

[English](FS-002-handoff.md) · [Reprodução](../../tests/experiments/pilot/README.pt-BR.md) · [Protocolo](../../tests/experiments/pilot/protocol.pt-BR.md)

## Resultado

Em 20 perguntas de múltipla escolha, o Qwen2.5-0.5B-Instruct Q4_K_M local acertou **13** com o resumo automático, **11** com a nota fixa de Markdown e **6** sem contexto adicional.

| Cenário | Acertos | Caracteres de contexto | Tokens totais de entrada |
| --- | ---: | ---: | ---: |
| Sem contexto adicional | 6/20 | 0 | 1806 |
| Markdown por projeto | 11/20 | 3008 | 2874 |
| FireSymbio handoff | 13/20 | 6098 | 3684 |

Nos pares handoff/Markdown, só o handoff acertou em 5 casos e só a nota em 3. Nos outros 12, ambos acertaram ou erraram. O modelo escolheu a letra com maior logit entre quatro opções, sem abstenção. Os tokens incluem as instruções, a pergunta e as alternativas. O resumo repete a pergunta e inclui avisos, justificativas e caminhos quando aplicáveis.

## Desenho e limites

A CLI Go em `b42e50f` foi avaliada no Linux amd64 com cinco cópias públicas em modo de leitura. Os 25 caminhos são reais. As cinco regras de cada perfil, as tarefas e as notas em português foram criadas para este piloto. A nota de cada projeto contém todas as regras em formato breve e foi redigida à parte, sem medir esforço humano. As mesmas 20 perguntas foram usadas nos três cenários, uma vez por cenário, sem histórico. A seleção automática recebeu apenas a pergunta.

| Perguntas | Conjunto exato | Decisões recuperadas |
| --- | ---: | ---: |
| Diretas | 5/5 | 5/5 |
| Paráfrases | 2/5 | 2/5 |
| Duas regras | 5/5 | 10/10 |
| Indiretas | 1/5 | 1/5 |

O seletor acertou 13 conjuntos, com 18 acertos individuais, zero inclusões indevidas e sete omissões. A precisão foi de 100% e a cobertura de 72%. Nenhuma omissão decorreu do teto de 1500 caracteres. Em p2, a pergunta sobre o animal que representa o adversário perdeu a regra do inimigo. As sete omissões foram recuperadas em uma verificação posterior com IDs conhecidos, fora da pontuação do modelo.

Os 13 acertos do modelo e os 13 conjuntos exatos são medidas distintas. Com o handoff, o modelo acertou 10 das 13 perguntas com seleção exata e 3 das 7 com uma regra ausente. Os prompts usaram 28,2% mais tokens de entrada que os da nota fixa.

## Diagnóstico operacional

- Os cinco projetos compartilharam um armazenamento temporário isolado. As 25 referências passaram em `check`. Cada tarefa produziu o mesmo resumo em três execuções. A mediana local das 60 chamadas sem rastreamento foi de 5,9 ms, incluindo a inicialização da CLI e excluindo a inferência.
- Em uma coleta separada, o `strace` registrou a abertura dos cinco diretórios e nenhuma abertura de arquivo dos projetos ou chamada de rede. A comparação de metadados cobriu 926 entradas, excluindo `.git`, sem alteração observada.
- p1 sinalizou Python e Docker, mas deixou de indicar PHP sem o marcador `composer.json`. p2 e p3 sinalizaram Node.js. Em p3, `Readme.md` não correspondeu a `README.md`. p4 sinalizou Python e p5, Go. Os indícios de raiz são incompletos.
- Árvores temporárias com arquivos vazios reproduziram os mesmos textos. A distribuição pública omite as cópias originais e caminhos locais. O modo com arquivos vazios não reproduz a descoberta da raiz nem a latência.

Este conjunto já foi inspecionado e serve para regressão. Um único modelo pequeno, escolhas forçadas e cinco regras por projeto não sustentam conclusões sobre produtividade, programação ou outros modelos. Teste vocabulário local e notas mais longas em tarefas inéditas antes de mudar o seletor.

[Resumos e tempos](../evidence/fs-002/packets.json) · [Escolhas e logits](../evidence/fs-002/predictions.jsonl) · [Totais](../evidence/fs-002/summary.json)
