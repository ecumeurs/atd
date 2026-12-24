# ATD Linker for VS Code

This extension provides seamless navigation for Atomic Traceable Documentation (ATD) within VS Code.

## Features

- **Link Resolution**: Automatically transforms `[[atomic_id]]` patterns into clickable links (Ctrl+Click).
- **Go to Definition**: Right-click or use `F12` on an `[[atomic_id]]` to jump directly to the target `.atom.md` file.
- **Hover Information**: Hover over `@spec-link [[ID]]` in source code to see the atom's intent and live health metrics.
- **Rename**: `ATD: Rename Atom` renames the open atom through `atd update`, then runs `atd weave` and opens the file under the new id.
- **Code Lenses**: View implementation and test coverage percentages, and rename the atom directly at the top of `.atom.md` files.
- **ATD Graph Explorer**: A dedicated sidebar tree view showing the parents and dependents of the currently open atom.
- **Full System Graph**: Visualize the entire project architecture with an interactive graph (Command: `ATD: Show Full System Graph`).
- **Config Awareness**: Reads `.atd` config to resolve the correct `docs_path`.

## Version

Current: **1.0.2** - Adds Rename Atom feature

## Installation

The extension runs the `atd` found on the PATH. Since this is a development extension, you can install it manually by fetching its one library and creating a symlink in your extensions directory:

```bash
(cd extension && npm ci --omit=dev)
mkdir -p ~/.vscode/extensions/
ln -s "$PWD/extension" "$HOME/.vscode/extensions/local-dev.atd-linker"
```

## Devcontainer Integration

To use this extension within a Devcontainer, add the following to your `.devcontainer/devcontainer.json`:

```json
{
    "extensions": [
        "local-dev.atd-linker"
    ],
    "mounts": [
        "source=${localEnv:HOME}/.vscode/extensions,target=/home/vscode/.vscode-server/extensions,type=bind,consistency=cached"
    ]
}
```

> [!NOTE]
> The exact target path might vary depending on your devcontainer user and whether you are using VS Code Desktop or Web.

## Development

In `extension/`, with Node 24:

```bash
npm ci
npm run lint
npm test
```

The tests need no editor: they stand in for it and for `atd`. `lib/` needs no editor either; `lib/atd.js` is the only code that starts a process.

## Documentation

This extension is documented using ATD itself. See `docs/specification_vscode_atd_linker.atom.md` for more details.
