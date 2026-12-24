#!/bin/bash
# Runs compile_tools.sh against a temporary home directory, never the caller's.
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CALLER_HOME="${HOME:-}"

fail() {
    echo "FAIL: $*" >&2
    exit 1
}

# Read before HOME changes, so the build finds its caches and works offline.
GOCACHE="$(go env GOCACHE)"
GOMODCACHE="$(go env GOMODCACHE)"
GOPATH="$(go env GOPATH)"
export GOCACHE GOMODCACHE GOPATH

WORK="$(mktemp -d)"
RUNNING=""
cleanup() {
    if [ -n "$RUNNING" ]; then
        kill "$RUNNING" 2>/dev/null || true
        wait "$RUNNING" 2>/dev/null || true
    fi
    rm -rf "$WORK"
}
trap cleanup EXIT

TEST_HOME="$WORK/home"
STUBS="$WORK/stubs"
mkdir -p "$TEST_HOME" "$STUBS"
if [ "$TEST_HOME" = "$CALLER_HOME" ] || [ "$TEST_HOME" -ef "$CALLER_HOME" ]; then
    fail "the temporary home is the caller's home"
fi

# The script must stop no process: these record a call instead of making it.
for tool in killall pkill; do
    printf '#!/bin/sh\necho "%s $*" >>"%s/killed"\n' "$tool" "$WORK" >"$STUBS/$tool"
    chmod +x "$STUBS/$tool"
    [ "$(PATH="$STUBS:$PATH" command -v "$tool")" = "$STUBS/$tool" ] || fail "$tool is not stubbed"
done

BIN="$TEST_HOME/.local/bin"
TARGET="$BIN/atd"
BUILT="$REPO/atd/bin/atd"
EXT=extensions/local-dev.atd-linker

# install [directory of extra stubs]
install() {
    HOME="$TEST_HOME" PATH="${1:+$1:}$STUBS:$PATH" bash "$REPO/compile_tools.sh" >"$WORK/install.log" 2>&1
}

must_install() {
    install || {
        cat "$WORK/install.log" >&2
        fail "$1: the script failed"
    }
    [ ! -e "$WORK/killed" ] || fail "$1: a process was killed: $(cat "$WORK/killed")"
}

expect_bin() {
    local got
    got="$(ls -A "$BIN" | tr '\n' ' ')"
    [ "$got" = "$2" ] || fail "$1: $BIN holds '$got', want '$2'"
}

no_editors() {
    [ ! -e "$TEST_HOME/.vscode" ] && [ ! -e "$TEST_HOME/.antigravity" ] ||
        fail "$1: an editor directory was created"
}

echo "== first install, no ~/.local/bin"
must_install "first install"
cmp -s "$TARGET" "$BUILT" || fail "first install: not the built binary"
HOME="$TEST_HOME" "$TARGET" version >/dev/null || fail "first install: the binary does not run"
expect_bin "first install" "atd "
no_editors "first install"

echo "== install while another atd runs from the target"
# bash runs under any name; where coreutils is one binary, a renamed sleep doesn't.
cp "$(command -v bash)" "$WORK/old-atd"
cp "$WORK/old-atd" "$TARGET"
mkfifo "$WORK/never"
"$TARGET" -c 'read -r _ <>"$1"' atd "$WORK/never" &
RUNNING=$!
for _ in $(seq 50); do
    [ "/proc/$RUNNING/exe" -ef "$TARGET" ] && break
    sleep 0.1
done
[ "/proc/$RUNNING/exe" -ef "$TARGET" ] || fail "the stand-in atd did not start"
must_install "running atd"
kill -0 "$RUNNING" 2>/dev/null || fail "running atd: it was stopped"
cmp -s "$TARGET" "$BUILT" || fail "running atd: not the built binary"
HOME="$TEST_HOME" "$TARGET" version >/dev/null || fail "running atd: the binary does not run"
cmp -s "$TARGET.previous" "$WORK/old-atd" || fail "running atd: previous binary not kept"
expect_bin "running atd" "atd atd.previous "
no_editors "running atd"

echo "== installing the same build again keeps the previous one"
must_install "same build"
cmp -s "$TARGET.previous" "$WORK/old-atd" || fail "same build: previous binary lost"

echo "== a failed build or copy leaves the installed binary"
# /bin/true stands for an installed atd that differs from the build.
cp "$(type -P true)" "$TARGET"
mkdir "$WORK/no-go" "$WORK/no-cp"
printf '#!/bin/sh\nexit 1\n' >"$WORK/no-go/go"
cat >"$WORK/no-cp/cp" <<EOF
#!/bin/sh
# Fails half way through writing the new binary.
for last; do :; done
case "\$1 \$last" in
"$BUILT $BIN"/*) echo half >"\$last"; exit 1 ;;
esac
exec "$(command -v cp)" "\$@"
EOF
chmod +x "$WORK/no-go/go" "$WORK/no-cp/cp"
for broken in no-go no-cp; do
    ! install "$WORK/$broken" || fail "$broken: the script succeeded"
    cmp -s "$TARGET" "$(type -P true)" || fail "$broken: the installed binary changed"
    expect_bin "$broken" "atd atd.previous "
done

echo "== an editor that is there gets the extension, the other is not created"
mkdir "$TEST_HOME/.vscode"
must_install "vscode only"
diff -r "$REPO/extension" "$TEST_HOME/.vscode/$EXT" >/dev/null || fail "vscode only: extension not copied"
[ ! -e "$TEST_HOME/.antigravity" ] || fail "vscode only: ~/.antigravity was created"

mkdir "$TEST_HOME/.antigravity"
touch "$TEST_HOME/.vscode/$EXT/stale"
must_install "both editors"
for editor in .vscode .antigravity; do
    diff -r "$REPO/extension" "$TEST_HOME/$editor/$EXT" >/dev/null || fail "both editors: $editor differs"
done

echo "PASS"
