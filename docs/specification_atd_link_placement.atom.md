---
id: specification_atd_link_placement
status: DRAFT
priority: 5
parents:
  - [[domain_atd_structure]]
dependents: []
type: SPECIFICATION
layer: ARCHITECTURE
version: 1.0
tags: [atd, links, placement]
human_name: Link Tag Placement
---

# Link Tag Placement

## INTENT
Define which piece of code a `@spec-link` or `@test-link` tag belongs to, so that every command that reads tags gives the same answer and a tag attached to nothing can be told from one attached to a declaration.

## THE RULE / LOGIC
A tag is the text `@spec-link` or `@test-link` followed by an atom id, normally in double square brackets, written in a comment. The same text inside a string literal, or directly after a quote or backtick, is a quotation and not a tag. A tag written without brackets counts only when the word after it is the id of an existing atom.

Every tag gets exactly one scope:

- **decl** — the tag belongs to a named declaration: a function, method, type, class, constant, variable, test, SQL table or query, shell function, CSS rule, or a top-level block of a Vue single-file component.
- **block** / **line** — in a file without declarations, the tag belongs to the block or line it sits on.
- **file** — the tag is attached to nothing; it is file-wide.
- **unknown** — the file could not be read well enough to say (for example a Go file with a syntax error).

Attachment, in order:

1. A tag in a comment that ends on the line directly above a declaration, with no blank line between, belongs to that declaration. Several comment lines and several tags may be stacked.
2. A tag inside the body of a declaration belongs to the innermost declaration that contains it.
3. A tag in a trailing comment belongs to the declaration that starts on, or contains, that line.
4. The comment that opens a file (nothing but blank lines or an interpreter line before it) is placed only when it sits directly above a named declaration: a file may start with its first function, and a tag above that function is on it. When a blank line, a `package` line, an import, an include, a `#define` without a value (an include guard, `_GNU_SOURCE`), or a plain statement such as `set -eu` or `defineOptions(...)` comes next, the comment is the file's header and a tag in it is file-wide. In a Vue single-file component the same holds for the comment that opens the `<script>` block.
5. A Python docstring belongs to the function or class it documents, never to the declaration below it.
6. Anything else is file-wide.

A grouped declaration (a Go `const (...)` or `var (...)` group) carries the tag for all its members; a tag above one member belongs to that member.

Go files are read with the Go parser. Every other language is read by a lexer that knows the language's comments and strings and by a recogniser of its declaration forms; when a file's structure cannot be established the scope is **unknown** and commands say so instead of guessing.

Files scanned: every file that is not prose, data or binary. Declarations are recognised in Go, TypeScript, JavaScript (with JSX/TSX), Vue, C and C++ (sources and headers), PHP, Python, shell, SQL and CSS, and more loosely in other brace languages (Java, Kotlin, Rust, C#, Swift). YAML, TOML, Dockerfiles, Makefiles, HTML and files of unknown type are treated as files without declarations. Markdown, plain text, JSON, lock files, images and archives, and anything under a dot-directory, `vendor`, `node_modules`, `dist` or `build` are never scanned.

## TECHNICAL INTERFACE
- **Package:** `pkg/links` — `ScanFile(rel, content, opts)` returns a `FileScan` with `Decls` and `Tags`; each `Tag` has `Kind`, `ID`, `Line`, `Scope`, `How` (`above`, `inside`, `trailing`, `sole-test`), `DeclName`, `Start`, `End`.
- **Consumers:** the explorer (every command that reports links), `atd links`, `atd check`, `atd lint`.
- **Code Tag:** `@spec-link [[specification_atd_link_placement]]`

## EXPECTATION
- A tag directly above `func Attack(...)` has scope `decl` and declaration `Attack`, and its range is the function's lines.
- The same tag in the header comment above `package combat` has scope `file`.
- In a TypeScript file whose first line is a tag comment and whose second line is `export function first() {}`, the tag has scope `decl` and declaration `first`; with a blank line or an import between them it has scope `file`.
- A tag inside a method body is attached to that method.
- `"@spec-link [[x]]"` inside a string literal produces no tag.
- A Go file that does not parse yields tags with scope `unknown`.
