# FS-002 · Piloto offline

[English](README.md) · [Protocolo](protocol.pt-BR.md) · [Resultados](../../../docs/experiments/FS-002-handoff.pt-BR.md)

Este experimento opcional em Python 3.11 ou superior fica separado da CLI em Go. Só a inferência com o modelo exige dependências externas. Os scripts não baixam arquivos nem chamam serviços de IA. Comece na raiz do repositório.

## Conferir os resultados registrados

```bash
P=tests/experiments/pilot
E=docs/evidence/fs-002
python3 -B "$P/test_pilot.py"
python3 -B "$P/summarize.py" "$E/packets.json" "$E/predictions.jsonl"
```

O coletor valida os hashes das perguntas, decisões e seções fixas de Markdown após normalizar as quebras de linha para LF. Cada seção foi redigida à parte para a comparação e atende às quatro perguntas do projeto. O modelo nunca recebe o gabarito ou os IDs esperados.

## Recriar os resumos sem os projetos originais

```bash
go build -o dist/firesymbio ./cmd/firesymbio
python3 -B "$P/collect.py" dist/firesymbio > dist/packets.json
```

O coletor cria arquivos vazios nos caminhos relativos das referências em pastas temporárias isoladas. Isso reproduz o texto dos resumos e os IDs selecionados. Os indícios na raiz e os tempos variam. Para repetir a descoberta em cópias reais, acrescente os caminhos das cinco pastas existentes na ordem p1–p5 antes do redirecionamento da saída. Use um binário confiável e mantenha a pasta de trabalho, o diretório temporário e a saída fora dos projetos. Use apenas pastas locais autorizadas para análise em modo de leitura. Revise os metadados antes de compartilhá-los.

## Execução opcional do modelo

Disponibilize uma cópia local do [Qwen2.5-0.5B-Instruct Q4_K_M](https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF) e um ambiente isolado com `llama-cpp-python==0.3.9`. O script confere o hash do GGUF. A execução original usou Python 3.12.14, NumPy 2.3.5 e uma compilação para CPU Linux com duas threads. Os pesos e dependências não são distribuídos aqui.

```bash
python3 -B "$P/score.py" /caminho/qwen2.5-0.5b-instruct-q4_k_m.gguf dist/packets.json > dist/predictions.jsonl
python3 -B "$P/summarize.py" dist/packets.json dist/predictions.jsonl
```

O avaliador limpa o contexto do modelo entre perguntas. Ele consulta somente os logits finais por uma interface privada da versão fixada. Confira a API antes de atualizar. Pequenas diferenças numéricas podem mudar escolhas próximas. Os tokens incluem o prompt ChatML completo, inclusive a repetição da pergunta no handoff, e excluem a resposta. O cenário vazio mantém o modelo comum de prompt. A CLI não usa o modelo de IA.
