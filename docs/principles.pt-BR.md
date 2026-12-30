# FireSymbio · Princípios Fundamentais

[English](principles.md)

Estes princípios permanentes orientam a arquitetura, a governança e as decisões diárias de engenharia do FireSymbio.

1. **Código sob MPL-2.0:** Os arquivos-fonte do FireSymbio são licenciados sob a [Mozilla Public License 2.0](../LICENSE) oficial (`ADR-0002`). O versionamento do software é independente da versão da licença, e futuros pacotes comunitários de conhecimento não recebem licença automática sem definição explícita.
2. **Governança aberta e colaborativa:** O planejamento, as decisões arquiteturais e as mudanças ocorrem de forma aberta via GitHub Issues, Milestones, ADRs e Pull Requests.
3. **Metodologia inspirada na ciência aberta:** Afirmações sobre eficiência, relevância ou segurança devem ser formuladas como hipóteses testáveis, com metodologia transparente e limitações explícitas.
4. **Reprodutibilidade e verificabilidade:** Benchmarks e experimentos utilizam dados sintéticos determinísticos e comandos reproduzíveis (veja [FS-001](experiments/FS-001-context-selection.pt-BR.md)) para que terceiros possam confirmar ou contestar os resultados.
5. **Conhecimento comunitário versionado e revisável:** Quaisquer diretrizes ou vocabulários compartilhados no futuro serão estáticos, versionados e revisados por humanos — nunca código executável ou atualizações silenciosas.
6. **Conhecimento privado protegido por padrão:** Projetos analisados permanecem em somente leitura, o armazenamento fica fora das pastas analisadas e caminhos sensíveis (`.env`, chaves privadas, credenciais e links que escapam da raiz) são bloqueados por padrão.
7. **Independência de fornecedores de IA:** O FireSymbio funciona offline, com custo zero, sem APIs externas de IA, sem dependência de fornecedores e sem telemetria.
8. **Evolução baseada em evidências e controle humano:** A automação prepara e verifica o contexto; pessoas aprovam decisões, alterações e merges.
9. **Melhoria contínua e reavaliação aberta:** Toda proposta técnica — inclusive decisões já aceitas — pode ser questionada, reavaliada e substituída mediante evidências e justificativa técnica.
10. **Acessibilidade econômica:** *FireSymbio should enable effective human–AI collaboration regardless of the user's financial resources* (o FireSymbio deve viabilizar colaboração eficaz entre humanos e IA independentemente dos recursos financeiros do usuário). Preserva permanentemente funcionamento local e offline, uso sem assinatura obrigatória, independência de fornecedores de IA, fluxo manual de copiar e colar, privacidade por padrão, controle humano e orçamentos configuráveis de contexto.
11. **Simplicidade e manutenibilidade:** O FireSymbio deve manter responsabilidades claras, código compreensível para humanos e assistentes de IA e uma arquitetura proporcional aos problemas que resolve. Toda complexidade adicional deve possuir uma justificativa demonstrável, e a modularização deve facilitar a manutenção e evitar fragmentação desnecessária.
