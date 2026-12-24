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
A tag is the text `@spec-link` or `@test-link` followed by an atom id, normally in double square brackets, written in a comment. The same text inside a string literal, or directly after a quote or backtick, is a quotation and not a tag. A tag written without brackets counts only when the word after it names an atom as a reference written in that file would; a plain id that only another project has is prose.

Every tag gets exactly one scope:

- **decl** — the tag belongs to a named declaration: a function, method, type, class, constant, variable, test, SQL table or query, shell function, CSS rule, or a top-level block of a Vue single-file component.
- **block** / **line** — in a file without declarations, the tag belongs to the block or line it sits on.
- **file** — the tag is attached to nothing; it is file-wide.
- **unknown** — the file could not be read well enough to say (for example a Go file with a syntax error).

Attachment, in order:

1. A tag in a comment that ends on the line directly above a declaration, with no blank line between, belongs to that declaration. Several comment lines and several tags may be stacked.
2. A tag inside the body of a declaration belongs to the innermost declaration that contains it.
3. A tag in a trailing comment belongs to the declaration that starts on, or contains, that line.
4. The comment that opens a file (nothing but blank lines or an interpreter line before it) is placed only when it sits directly above a named declaration: a file may start with its first function, and a tag above that function is on it. When a blank line, a `package` line, an import, an include, a `#define` without a value or with a name starting with an underscore (an include guard, `_GNU_SOURCE`, `_POSIX_C_SOURCE 200809L`), or a plain statement such as `set -eu` or `defineOptions(...)` comes next, the comment is the file's header and a tag in it is file-wide. In a Vue single-file component the same holds for the comment that opens the `<script>` block.
5. A Python docstring belongs to the function or class it documents, never to the declaration below it.
6. Anything else is file-wide.

A grouped declaration (a Go `const (...)` or `var (...)` group) carries the tag for all its members; a tag above one member belongs to that member.

Go files are read with the Go parser. Every other language is read by a lexer that knows the language's comments and strings and by a reader of its declaration forms; when a file's structure cannot be established the scope is **unknown** and commands say so instead of guessing.

TypeScript, JavaScript, PHP and C/C++ are the languages atd is used on most, and each has a reader of its own:

- **TypeScript and JavaScript.** JSX elements are lexed as markup (text, attributes, `{expression}` holes, nested elements), so quotes and braces in markup do not disturb the code around them; in `.tsx` a generic arrow function (`<T,>(x: T) => x`) and a comparison are not markup. Overload signatures and the implementation that follows them are one declaration. The members of a class, of an interface and of a namespace are declarations named `Owner.member`. In an object literal (`const api = {…}`, `export default {…}`, `defineComponent({…})`, `module.exports = {…}`) the function-valued members are declarations, named through the objects that hold them (`methods.save`); data members are not.
- **PHP.** Markup outside `<?php … ?>` is not code; heredocs, nowdocs, `#` comments and `#[Attribute]` lines are understood. `namespace`, `use`, `declare`, `require` and `include` lines are imports. Classes, interfaces, traits and enums are declarations and so are their members, named `Owner::method`, `Owner::CONST`, `Owner::$property` and `Owner::Case`. Functions, `const` and `define('NAME', …)` are declarations, also inside an `if (!function_exists(…)) {…}` guard. Pest's `test('title', …)`, `it(…)` and `describe(…)` are tests and suites.
- **C and C++.** Namespaces and `extern "C" {…}` are read through and add nothing to names. Classes, structs and unions are declarations and so are their members, named `Owner::member` (nested types likewise: `Outer::Inner::run`); access labels (`public:`, `signals:`) and macros standing alone on a line (`Q_OBJECT`) separate members and are not declarations. Templates, attributes, storage specifiers and an export macro before a class name are skipped. A function defined outside its class keeps its qualified name (`Grid::resize`, `Engine::~Engine`, `operator==`); a constructor's initialiser list belongs to the constructor. `TEST(Suite, Name)` and its GoogleTest, Catch2 and Boost relatives are tests. Raw strings and digit separators are lexed. Where the branches of an `#if … #else … #endif` group do not each balance their brackets, only the first branch is read (the `#else` branch after `#if 0`), so a brace opened in both branches and closed once does not make the file unreadable.

A member can be named in either spelling when asking for it (`Grid.at` or `Grid::at`), and the bare name of a type means the type, not its constructor.

Files scanned: every file of the project's own file list that is not prose, data or binary. Declarations are recognised in Go, TypeScript, JavaScript (with JSX/TSX), Vue, C and C++ (sources and headers), PHP, Python, shell, SQL and CSS, and more loosely in other brace languages (Java, Kotlin, Rust, C#, Swift). A file is a test file by its name: `_test`, `.test.`, `.spec.`, `test_` and, for PHP, C++, Java, Kotlin, C#, Swift and Scala, a name ending in `Test` or `Tests` (`UserTest.php`). YAML, TOML, Dockerfiles, Makefiles, HTML and files of unknown type are treated as files without declarations. Markdown, plain text, JSON, lock files, images and archives are never scanned. The file list is what git does not ignore, so a tracked file under a dot-directory, `vendor`, `dist` or `build` is read. Outside a git repository, dot-files, dot-directories, `vendor`, `node_modules`, `dist` and `build` are left out.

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
