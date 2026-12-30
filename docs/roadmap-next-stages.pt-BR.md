# FireSymbio · Proposta Enxuta para as Próximas Etapas (Sem Implementação)

[English](roadmap-next-stages.md)

Esta proposta mapeia evoluções futuras diretamente para as **Issues já existentes no GitHub**, sem duplicar tarefas nem ampliar o escopo. Nenhum item abaixo foi implementado na Etapa 01D.

## 1. Instalação Global e Desinstalação Limpa (`#20`, `#23`, `#72`, `#73`)

- Distribuir um binário estático único em Go por SO/arquitetura (`windows/amd64`, `linux/amd64`, `linux/arm64`, `darwin/amd64`, `darwin/arm64`) com checksums SHA-256 publicados (`#76`).
- Instalação no escopo do usuário por padrão (sem exigir administrador/root): ex., `%LOCALAPPDATA%\Programs\FireSymbio` no Windows e `~/.local/bin` em Linux/macOS.
- Desinstalação limpa remove apenas o binário e eventual entrada de `PATH`, sem apagar dados do usuário (`~/.firesymbio`) sem confirmação explícita.

## 2. Identificação Automática do Projeto pela Pasta (`#11`, `#26`, `#38`)

- Manter `<id>` explícito como modo principal e inequívoco.
- Permitir detecção opcional pela pasta atual (`cwd`) comparando o caminho canônico com `rootPath` registrado em `projects/*.json`, sem gravar nenhum arquivo dentro do repositório analisado.
- Em caso de ambiguidade ou ausência de cadastro, encerrar com erro claro pedindo `<id>` explícito.

## 3. Alias Curto de Terminal com Verificação de Conflitos (`#19`, `#20`, `#71`)

- Manter `firesymbio` como nome canônico do executável.
- Qualquer alias curto deve ser **opcional (opt-in)** e verificar conflitos no `PATH` antes da criação:
  - Evitar `fs` como padrão (conflito frequente com scripts/ferramentas de terminal e OpenAFS).
  - Avaliar candidatos de baixo conflito (ex.: `fsb` ou alias definido pelo próprio usuário) com instruções para PowerShell, Bash e Zsh.

## 4. Conhecimento Global, Pessoal e por Projeto (`#11`, `#30`, `#39`)

- Separar rigidamente três camadas sob `FIRESYMBIO_HOME`:
  - `personal/` — preferências privadas do desenvolvedor (nunca exportadas automaticamente).
  - `projects/<id>.json` — decisões e aliases específicos de cada projeto.
  - `shared/` — práticas e pacotes reutilizáveis ativados explicitamente após revisão humana.
- Manter projetos analisados em somente leitura por padrão.

## 5. Vocabulários Técnicos Reutilizáveis (`#31`, `#32`, `#33`, `#34`)

- Permitir vocabulários/aliases estáticos, pequenos e opcionais por domínio ou tecnologia (ex.: `web-pt-en`, `go-cli`) ativáveis por projeto, evitando um dicionário global monolítico.
- Aliases locais do projeto (`alias <id> ...`) continuam simples e independentes.

## 6. Precedência e Conflitos entre Instruções (`#10`, `#44`)

- Ordem determinística de precedência (da maior para a menor): flags explícitas da CLI → decisões vigentes do projeto → padrões pessoais → diretrizes compartilhadas/de tecnologia.
- Sinalizar decisões vigentes potencialmente conflitantes (mesma referência/tags) como aviso para revisão humana — nunca mesclar ou sobrescrever silenciosamente.

## 7. Pacotes Comunitários Revisados e Opcionais (`#35`, `#56`, `#63`)

- Tratar qualquer pacote externo/comunitário como **dado estático não confiável** (apenas JSON/Markdown versionado; nunca código executável ou hooks).
- Exigir ativação explícita pelo humano, validação estrita de esquema, verificação de integridade e passagem pelas mesmas regras de sanitização antes do uso.
