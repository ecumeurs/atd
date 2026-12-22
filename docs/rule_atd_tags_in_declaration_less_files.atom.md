---
id: rule_atd_tags_in_declaration_less_files
status: DRAFT
parents:
  - [[domain_atd_structure]]
human_name: Tags In Files Without Declarations
version: 1.0
priority: 5
dependents: []
type: RULE
layer: ARCHITECTURE
tags: [atd, links, placement, yaml]
---

# Tags In Files Without Declarations

## INTENT
Give a tag a precise meaning in files that declare nothing — YAML, TOML, Dockerfiles, Makefiles — so that such a tag is not treated as file-wide.

## THE RULE / LOGIC
In a file whose language has no declarations, a tag belongs to the line or block it sits on:

- a tag in a trailing comment belongs to that **line**;
- a tag in a comment directly above a line belongs to the **block** that line opens: the line itself, the lines that continue it with a trailing backslash, and every following line indented deeper than it;
- a tag at the very top of such a file, followed by a blank line, is file-wide like in any other language.

The block is named by the text of its first line.

## TECHNICAL INTERFACE
- **Package:** `pkg/links` — scope `block` or `line` on the `Tag`, with `Start`/`End` giving the block's lines.
- **Code Tag:** `@spec-link [[rule_atd_tags_in_declaration_less_files]]`

## EXPECTATION
- In a compose file, a tag in a comment directly above `  web:` has scope `block`, is named `web:`, and covers the lines of that service.
- A tag at the end of a `RUN` line of a Dockerfile has scope `line`.
