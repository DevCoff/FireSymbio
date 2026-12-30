# ADR-0002: Adotar Mozilla Public License 2.0 (MPL-2.0) para o Código-Fonte

[English](0002-license-mpl-2.0.md)

- **Status:** Aceita (decisão oficial do proprietário; Issue `#6` permanece aberta até revisão/merge do PR)
- **Data:** 2026-12-29
- **Issues relacionadas:** `Refs #6, #12, #63, #64`

## Contexto

O FireSymbio precisa de uma licença open source reconhecida e aprovada pela OSI antes da primeira publicação de código no GitHub. A licença deve incentivar colaboração aberta, manter abertas melhorias feitas nos arquivos do próprio FireSymbio e continuar compatível com o uso em projetos comerciais e pessoais.

## Decisão

Adotar a **Mozilla Public License Version 2.0 (`MPL-2.0`)** para o código-fonte do FireSymbio:

1. Adicionar o texto oficial integral da Mozilla em [LICENSE](../../LICENSE) sem alterar cláusulas originais.
2. Utilizar `SPDX-License-Identifier: MPL-2.0` nos arquivos de código-fonte próprios aplicáveis.
3. Preservar integralmente atribuições e licenças de terceiros sempre que houver material externo.
4. Separar claramente o versionamento do software (`#12`) da versão da licença (`MPL-2.0`).
5. **Limite de escopo:** esta decisão cobre exclusivamente o código-fonte do FireSymbio. Não define automaticamente licenças para futuros pacotes comunitários de conhecimento ou dados criados pelos usuários, que serão tratados separadamente (`#63`, `#64`).

## Alternativas Consideradas

| Licença | Pontos fortes | Contrapontos |
| --- | --- | --- |
| **MIT / Apache-2.0** | Muito permissivas; baixo atrito. | Não exigem que melhorias nos arquivos do FireSymbio retornem abertas. |
| **GPL-3.0 / AGPL-3.0** | Copyleft forte em toda obra derivada. | Barreira maior de adoção em ambientes corporativos ou mistos. |
| **MPL-2.0 (Escolhida)** | Copyleft fraco por arquivo; concessão explícita de patentes; aprovada pela OSI; compatível com uso em projetos sob outras licenças. | Exige manter modificações nos arquivos cobertos disponíveis sob MPL-2.0. |

## Consequências

- Melhorias nos arquivos-fonte do FireSymbio permanecem abertas sob `MPL-2.0`.
- Qualquer pessoa pode usar a CLI em repositórios privados ou comerciais sem que a licença afete seus próprios projetos ou dados de contexto.
- Futuros pacotes comunitários terão política própria e explícita de licenciamento antes de serem adotados.
