#!/bin/bash
# Builds atd and installs it in ~/.local/bin, with the extension in the editors
# that are there.
set -e

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BUILT="$PROJECT_ROOT/atd/bin/atd"
INSTALL_DIR="$HOME/.local/bin"
TARGET="$INSTALL_DIR/atd"

# Copies $1 beside $2 and renames it over $2: a process running $2 keeps its
# file, and a failed copy leaves the old one in place.
replace() {
    local new
    new="$(mktemp "$2.XXXXXX")"
    if cp "$1" "$new" && chmod 755 "$new" && mv -f "$new" "$2"; then
        return 0
    fi
    rm -f "$new"
    return 1
}

echo "[Build] Compiling atd..."
mkdir -p "$(dirname "$BUILT")"
(cd "$PROJECT_ROOT/atd" && go build -o "$BUILT" ./cmd/atd)

echo "[Install] Installing $TARGET..."
mkdir -p "$INSTALL_DIR"
# Installing the same build twice must not lose the previous one.
if [ -e "$TARGET" ] && ! cmp -s "$BUILT" "$TARGET"; then
    replace "$TARGET" "$TARGET.previous"
fi
replace "$BUILT" "$TARGET"

for editor in "$HOME/.vscode" "$HOME/.antigravity"; do
    [ -d "$editor" ] || continue
    extension="$editor/extensions/local-dev.atd-linker"
    echo "[Extension] Installing $extension..."
    mkdir -p "$editor/extensions"
    rm -rf "$extension"
    cp -r "$PROJECT_ROOT/extension" "$extension"
done

echo "[Done] atd installed in $TARGET."
