# ADR-0002: Adopt Mozilla Public License 2.0 (MPL-2.0) for Source Code

[Português (Brasil)](0002-license-mpl-2.0.pt-BR.md)

- **Status:** Accepted (decided by the project owner; Issue `#6` remains open until PR review/merge)
- **Date:** 2026-12-29
- **Related Issues:** `Refs #6, #12, #63, #64`

## Context

FireSymbio requires a recognized, OSI-approved open-source license before publishing source code on GitHub. The license must encourage open contributions, keep modifications to FireSymbio source files open, and remain compatible with commercial and non-commercial developer workflows.

## Decision

Adopt the **Mozilla Public License Version 2.0 (`MPL-2.0`)** for FireSymbio's source code:

1. Place the official verbatim Mozilla text in [LICENSE](../../LICENSE) without modifying any clauses.
2. Include `SPDX-License-Identifier: MPL-2.0` headers in FireSymbio-authored source files.
3. Preserve all third-party attributions and licenses whenever external material is used.
4. Keep software versioning (`#12`) strictly separate from the license version (`MPL-2.0`).
5. **Scope boundary:** This decision applies to FireSymbio's source code only. It does **not** automatically assign a license to future community knowledge packages or user-created data, which require separate governance decisions (`#63`, `#64`).

## Alternatives Considered

| License | Strengths | Trade-offs |
| --- | --- | --- |
| **MIT / Apache-2.0** | Very permissive; minimal friction. | Does not require file-level improvements to FireSymbio source code to be shared back. |
| **GPL-3.0 / AGPL-3.0** | Strong copyleft across entire derivative works. | Higher adoption barrier for teams combining or integrating tooling in mixed environments. |
| **MPL-2.0 (Chosen)** | File-level weak copyleft; explicit patent grant; OSI-approved; compatible with larger projects under other licenses. | Requires keeping modifications to MPL-covered source files available under MPL-2.0. |

## Consequences

- Modifications to FireSymbio source files remain open under `MPL-2.0`.
- Users can freely use the CLI on proprietary or open-source projects without copyleft affecting their own repositories or private context data.
- Future community knowledge packs will define their own explicit licensing policy before adoption.
