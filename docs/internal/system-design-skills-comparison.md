# System Design Skill Comparison

Date researched: 2026-05-15

This note compares public agent skills that overlap with `arc-agent`'s goal:
turn requirements into structured system design artifacts and diagram-friendly
documentation. Popularity signals are from `skills.sh`/`npx skills find` at the
time of research, so treat exact install counts as directional.

## Shortlist

| Rank | Skill | Install command | Popularity signals | Best fit for `arc-agent` | Caveats |
| --- | --- | --- | --- | --- | --- |
| 1 | [anthropics/knowledge-work-plugins:system-design](https://skills.sh/anthropics/knowledge-work-plugins/system-design) | `npx skills add https://github.com/anthropics/knowledge-work-plugins --skill system-design` | 2.8K weekly installs on the skill page; parent repo has 189.3K installs and 12K GitHub stars | Closest high-quality baseline for the end-to-end design document framework: requirements, high-level design, deep dives, scale/reliability, and trade-off analysis. | Output is guidance-oriented, not a deterministic artifact pipeline. It does not enforce schemas or validate generated files. |
| 2 | [softaworks/agent-toolkit:mermaid-diagrams](https://skills.sh/softaworks/agent-toolkit/mermaid-diagrams) | `npx skills add https://github.com/softaworks/agent-toolkit --skill mermaid-diagrams` | 4.0K installs; 1.8K GitHub stars; security audits pass | Strongest Mermaid/C4 companion. Covers 9+ diagram types, version-controlled `.mmd` files, syntax references, rendering options, and common pitfalls. | Diagram-focused only. It does not produce the surrounding requirements/API/entities/deep-dive artifacts. |
| 3 | [aj-geddes/useful-ai-prompts:architecture-diagrams](https://skills.sh/aj-geddes/useful-ai-prompts/architecture-diagrams) | `npx skills add https://github.com/aj-geddes/useful-ai-prompts --skill architecture-diagrams` | 974 installs; 210 GitHub stars; security audits pass | Best targeted architecture-diagram skill. Covers Mermaid, PlantUML, C4, deployment, data flow, sequence, and class diagrams with templates and reference guides. | Less popular than Softaworks, but more specifically aligned with system architecture diagrams. |
| 4 | [anthropics/knowledge-work-plugins:architecture](https://skills.sh/anthropics/knowledge-work-plugins/architecture) | `npx skills add https://github.com/anthropics/knowledge-work-plugins --skill architecture` | 2.3K installs; 12K GitHub stars; security audits pass | Useful ADR/design-evaluation complement. It makes options, consequences, constraints, and trade-offs explicit, which could strengthen `arc-agent` repair prompts and final `DESIGN.md`. | More about ADRs and design review than generating a full design workspace. Best used as an input pattern, not a competing workflow. |
| 5 | [jwynia/agent-skills:system-design](https://skills.sh/jwynia/agent-skills/system-design) | `npx skills add https://github.com/jwynia/agent-skills --skill system-design` | 505 installs; 73 GitHub stars; security audits pass | High-quality workflow shape for solo-developer system design. Strong emphasis on constraints, avoiding over-engineering, ADRs, component maps, walking skeletons, and persisting outputs to files. | Lower popularity and smaller source reputation than Anthropic/Softaworks. Good ideas, but weaker adoption signal. |

## Near Misses

| Skill | Why not top 5 |
| --- | --- |
| [sickn33/antigravity-awesome-skills:software-architecture](https://skills.sh/sickn33/antigravity-awesome-skills/software-architecture) | Very popular source and useful architecture guidance, but it is mostly coding/architecture principles rather than design-doc generation. |
| [anthropics/knowledge-work-plugins:documentation](https://skills.sh/anthropics/knowledge-work-plugins/documentation) | Strong technical-docs companion skill, but too broad. Architecture docs are only one document type among README/API/runbook/onboarding docs. |
| `pranavred/claude-code-documentation-skill:docs-with-mermaid` | Name matches well, but the CLI search showed only 54 installs. Not enough adoption signal to rank above the options above. |
| `ruvnet/claude-flow:agent-arch-system-design` | Source repo is popular, but the skill itself showed low install counts in search results and is tied to a broader agent orchestration framework. |

## Takeaways for `arc-agent`

`arc-agent` is more productized than these skills. The public skills mostly provide
prompting guidance, whereas this repo already has a deterministic artifact list,
schema validation, CLI orchestration, Mermaid rendering, and repair loops.

The best ideas worth borrowing are:

1. Add explicit trade-off sections to generated design artifacts, following the
   Anthropic `system-design` and `architecture` skills.
2. Keep each diagram focused on one view and validate syntax early, following
   Softaworks and aj-geddes.
3. Consider ADR output as an optional future artifact, especially for major
   technology choices and NFR trade-offs.
4. Preserve file-based output conventions. The jwynia skill's insistence on
   persisted outputs aligns with `arc-agent`'s workspace model.

## Recommended Reference Set

For future prompt and artifact improvements, use these as references:

- Primary design framework: `anthropics/knowledge-work-plugins:system-design`
- Diagram reference: `softaworks/agent-toolkit:mermaid-diagrams`
- Architecture diagram templates: `aj-geddes/useful-ai-prompts:architecture-diagrams`
- ADR/trade-off structure: `anthropics/knowledge-work-plugins:architecture`
