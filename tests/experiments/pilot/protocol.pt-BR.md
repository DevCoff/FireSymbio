# FS-002 · Etapa 02D

Fixe os três insumos antes de examinar qualquer resposta. O uso posterior serve para regressão.
As regras são fictícias. Cada perfil contém cinco decisões vigentes independentes.
Use quatro tarefas por perfil na ordem do arquivo. Os IDs esperados começam em 1, na ordem
das decisões. A pergunta direta e a paráfrase exigem uma decisão cada, a pergunta dupla
exige duas e a indireta exige uma. Cada letra é a resposta correta cinco vezes.

1. Compare contexto vazio e a seção fixa correspondente de manual.md, redigida à parte.
   Mantenha as mesmas perguntas e alternativas nos três cenários.
2. Selecione usando só a pergunta com handoff em pt-BR, modo automático, 1.500 pontos
   de código Unicode, sem pendências ou aliases. O seletor não recebe as alternativas
   nem o gabarito. Exija saídas idênticas em três execuções. Meça o processo incluindo a
   inicialização. Confira as cinco raízes e as referências antes de avaliar.
3. Use o Qwen2.5-0.5B-Instruct Q4_K_M local, ChatML, sem histórico ou ferramentas.
   Escolha o próximo token mais provável entre A/B/C/D. A escolha é forçada, sem repetir.
4. Informe acertos em 20 perguntas, tokens do prompt completo, caracteres de contexto,
   TP/FP/FN, conjuntos exatos e latência. Compare as respostas pareadas. Não presuma
   melhoria mínima nem extrapole os resultados para qualidade de código, custo ou produtividade.
