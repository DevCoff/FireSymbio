# FireSymbio · Core Principles

[Português (Brasil)](principles.pt-BR.md)

These permanent principles guide FireSymbio's architecture, governance, and daily engineering decisions.

1. **Source code under MPL-2.0:** FireSymbio source files are licensed under the official [Mozilla Public License 2.0](../LICENSE) (`ADR-0002`). Software versioning stays independent from license versioning, and future community knowledge packs are not automatically assigned a license without explicit review.
2. **Open, collaborative governance:** Roadmap planning, architectural decisions, and changes happen openly through GitHub Issues, Milestones, ADRs, and Pull Requests.
3. **Open-science-inspired methodology:** Claims about efficiency, relevance, or safety must be stated as testable hypotheses, paired with transparent methodology and explicit limitations.
4. **Reproducibility and verifiability:** Benchmarks and experiments use deterministic synthetic datasets and documented reproduction commands (see [FS-001](experiments/FS-001-context-selection.md)) so independent contributors can verify or challenge results.
5. **Versioned, reviewable community knowledge:** Any future shared guidelines or vocabularies must be static, versioned, and human-reviewed — never executable hooks or silent auto-updates.
6. **Private knowledge protected by default:** Analyzed projects are inspected in read-only mode, personal/project stores live outside analyzed folders, and sensitive paths (`.env`, private keys, credentials, escaping symlinks) are blocked by default.
7. **AI provider independence:** FireSymbio operates offline, at zero cost, with no external AI APIs, no vendor lock-in, and no telemetry.
8. **Evidence-based evolution and human control:** Automation prepares and verifies context; humans approve decisions, code changes, and merges.
9. **Continuous improvement and open challenge:** Every technical choice — including existing architecture, formats, and heuristics — may be questioned, re-evaluated, and replaced whenever stronger evidence and justification are presented.
10. **Economic accessibility:** *FireSymbio should enable effective human–AI collaboration regardless of the user's financial resources.* FireSymbio permanently preserves local and offline operation, zero mandatory subscriptions, independence from AI vendors, manual copy-and-paste workflows, privacy by default, human control, and configurable context budgets.
11. **Simplicity and maintainability:** FireSymbio should keep clear responsibilities, code understandable to both humans and AI assistants, and an architecture proportional to the problems it solves. Any added complexity must have a demonstrable justification, and modularization should aid maintenance while avoiding unnecessary fragmentation.
