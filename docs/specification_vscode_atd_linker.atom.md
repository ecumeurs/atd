---
id: specification_vscode_atd_linker
human_name: "VS Code ATD Linker"
type: SPECIFICATION
status: DRAFT
priority: 5
version: 1.0.0
parents:
  - [[domain_atd_philosophy]]
dependents:
  - [[service_vscode_atd_ui]]
  - [[service_vscode_linker_features]]
layer: ARCHITECTURE
---

# VS Code ATD Linker

## INTENT
Provide seamless navigation and traceability within Atomic Traceable Documentation (ATD) enabled codebases directly from the VS Code editor.

## TECHNICAL INTERFACE (The Bridge)

The extension implements standard VS Code language features:

### Language Features
1.  **DocumentLinkProvider**: Recognizes `[[atomic_id]]` patterns and transforms them into clickable links resolving to `.atom.md` files.
2.  **DefinitionProvider**: Allows "Go to Definition" on `[[atomic_id]]` patterns.
3.  **HoverProvider**: When hovering over `@spec-link [[ID]]` in source code, displays atom metadata (layer, status, priority), intent, and live health metrics (implementation/test rates) fetched via `atd trace`.
4.  **CodeLensProvider**: In `.atom.md` files, displays a status bar at the top with ancestry completeness, implementation coverage, and test coverage metrics.

### Commands
1.  **Rename atom**: with an atom file open, asks for a new id, refusing an empty one or one with spaces or parentheses, renames through `atd update`, then runs `atd weave` and opens the file under its new name. (Not built: it waits for the update to finish before anything else, stops and shows why if it fails, and opens the file under the id the command line reports. Today it starts `weave` without waiting.)
2.  **Switch project**: in a workspace of several projects, lists them with their paths, marks the active one and makes the chosen one active.

### Visualizations
1.  **ATD Graph Explorer**: A sidebar tree view (in the "ATD" activity bar container) that displays the local graph slice (parents and dependents) for the currently active atom file. It uses `atd trace` to fetch child health status.
2.  **ATD System Graph**: A webview panel showing the full system architecture graph, generated using `atd crawl` and rendered via Vis.js.

## THE RULE / LOGIC

1.  **Link Detection**: Matches the regex `/\[\[([^\]]+)\]\]/g`.
2.  **Path Resolution** (not built: which file an id means is asked of the command line, run from the open file's directory, and a plain id is looked up in the open file's own project; the extension holds no rule of its own): 
    - Loads `docs_path` from `.atd` JSON.
    - Resolves `[[ID]]` to `<workspaceRoot>/<docs_path>/ID.atom.md`.
3.  **Reading the command line** (not built: the whole output is read, however long, and is not discarded because a warning was printed; today only the first chunk is read).
4.  **Health Integration**: 
    - Invokes `atd trace <ID>` as a subprocess to retrieve the `HealthSnapshot` JSON.
    - Maps the snapshot to UI elements (Hover, CodeLens, Tree Items).
5.  **Graph Visualization**: 
    - Invokes `atd crawl` to get the full project graph.
    - Renders the graph in a Webview using a Vis.js network.
6.  **Activation**: The extension activates when the workspace contains a `.atd` or `.atd.workspace` file.

---

## EXPECTATION (For Testing)

- Developers can navigate between atoms and from source code to atoms without manual searching.
- Documentation becomes a live, navigable map of the system architecture.

---

## Code Mapping

- **Implementation:** `extension/extension.js`
- **Code Tag:** `@spec-link [[specification_vscode_atd_linker]]`
