// The extension run against a stand-in for the editor and a fake atd.
const test = require('node:test');
const assert = require('assert');
const fs = require('fs');
const os = require('os');
const path = require('path');
const Module = require('module');
const { install } = require('./fake-atd');

let editor;
// The extension keeps the module it was handed, so it is one that reads the current editor.
const vscode = new Proxy({}, { get: (_, name) => editor.api[name] });
const load = Module._load;
Module._load = function (request, ...rest) {
    return request === 'vscode' ? vscode : load.call(this, request, ...rest);
};
const { activate } = require('../extension');

/** The part of the editor's API the extension calls, recording what it is asked. */
function fakeEditor(root) {
    const seen = { commands: {}, providers: {}, messages: [], opened: [], answers: {} };
    const disposable = { dispose() { } };
    const say = kind => (message) => { seen.messages.push([kind, message]); };
    const provider = name => (selector, implementation) => {
        seen.providers[name] = implementation;
        return disposable;
    };
    class Bag { constructor(...args) { this.args = args; } }
    class MarkdownString {
        constructor() { this.value = ''; }
        appendMarkdown(text) { this.value += text; }
        appendText(text) { this.value += text; }
    }
    const api = {
        window: {
            createOutputChannel: () => ({ appendLine() { }, dispose() { } }),
            createStatusBarItem: () => (seen.statusBar = { show() { } }),
            showInformationMessage: say('info'),
            showWarningMessage: say('warning'),
            showErrorMessage: say('error'),
            showQuickPick: async items => seen.answers.pick(items),
            showInputBox: async (options) => {
                seen.validate = options.validateInput;
                return seen.answers.input;
            },
            registerTreeDataProvider: (id, tree) => { seen.tree = tree; return disposable; },
            onDidChangeActiveTextEditor: () => disposable,
            showTextDocument: async (doc) => { seen.opened.push(doc.file); }
        },
        workspace: {
            workspaceFolders: [{ uri: { fsPath: root } }],
            createFileSystemWatcher: () => ({ onDidChange() { }, onDidCreate() { }, dispose() { } }),
            openTextDocument: async uri => ({ file: uri.fsPath })
        },
        commands: {
            registerCommand: (id, run) => { seen.commands[id] = run; return disposable; }
        },
        languages: {
            registerDocumentLinkProvider: provider('link'),
            registerDefinitionProvider: provider('definition'),
            registerCodeLensProvider: provider('codeLens'),
            registerHoverProvider: provider('hover')
        },
        Uri: { file: fsPath => ({ fsPath }) },
        EventEmitter: class { constructor() { this.event = () => disposable; } fire() { } },
        CodeLens: class { constructor(range, command) { this.command = command; } },
        Hover: class { constructor(contents) { this.contents = contents; } },
        TreeItem: class { constructor(label) { this.label = label; } },
        MarkdownString,
        Range: Bag,
        Position: Bag,
        Location: Bag,
        DocumentLink: Bag,
        RelativePattern: Bag,
        ThemeIcon: Bag,
        ThemeColor: Bag,
        StatusBarAlignment: { Left: 1 },
        TreeItemCollapsibleState: { None: 0, Expanded: 2 }
    };
    return { api, seen };
}

/** Activates the extension in a temporary folder holding the given files. */
function start(t, files, plan = {}) {
    const root = fs.mkdtempSync(path.join(os.tmpdir(), 'atd-ext-'));
    for (const [name, content] of Object.entries(files)) {
        fs.writeFileSync(path.join(root, name), JSON.stringify(content));
    }
    const fake = install(plan);
    t.after(() => {
        fake.remove();
        fs.rmSync(root, { recursive: true, force: true });
    });
    editor = fakeEditor(root);
    activate(/** @type {any} */({ subscriptions: [] }));
    return { root, fake, seen: editor.seen };
}

const workspace = {
    '.atd.workspace': { projects: [{ name: 'one', path: 'one' }, { name: 'two', path: 'two' }] }
};

// @test-link [[mechanic_vscode_switch_project]]
test('the project chosen becomes active, and the status bar and list say so', async (t) => {
    const { seen } = start(t, workspace);
    assert.match(seen.statusBar.text, /ATD: one$/);
    assert.strictEqual(seen.statusBar.command, 'atd.switchProject');
    let shown;
    seen.answers.pick = (items) => { shown = items; return items[1]; };

    await seen.commands['atd.switchProject']();

    assert.deepStrictEqual(shown.map(i => [i.label, i.description]), [['one', 'one'], ['two', 'two']]);
    assert.match(seen.statusBar.text, /ATD: two$/);
    seen.answers.pick = (items) => { shown = items; return undefined; };
    await seen.commands['atd.switchProject']();
    assert.deepStrictEqual(shown.map(i => i.detail !== ''), [false, true]);
    assert.match(seen.statusBar.text, /ATD: two$/);
});

// @test-link [[mechanic_vscode_switch_project]]
test('without a workspace file there is nothing to switch', async (t) => {
    const { seen } = start(t, { '.atd': { docs_path: 'docs/' } });

    await seen.commands['atd.switchProject']();

    assert.deepStrictEqual(seen.messages, [['info', 'ATD: Not in a multi-project workspace.']]);
    assert.strictEqual(seen.statusBar.text, undefined);
});

const atom = (root, id) => ({ fileName: path.join(root, 'docs', `${id}.atom.md`) });
const updated = 'Success: Updated atom id=requirement_new (requirement_new.atom.md) | set: 1 keys\n';

// @test-link [[mechanic_vscode_rename_atom]]
test('the rename command opens the file under the reported id', async (t) => {
    const { root, seen } = start(t, {}, { update: { stdout: updated }, weave: {} });
    editor.api.window.activeTextEditor = { document: atom(root, 'req_old') };
    seen.answers.input = 'req_new';

    await seen.commands['atd.renameAtom']();

    assert.deepStrictEqual(seen.opened, [atom(root, 'requirement_new').fileName]);
    assert.deepStrictEqual(seen.messages, [['info', 'Atom renamed from "req_old" to "requirement_new"']]);
    assert.ok(seen.validate(''));
    assert.ok(seen.validate('a b'));
    assert.ok(seen.validate('a(b)'));
    assert.strictEqual(seen.validate('a_b'), null);
});

// @test-link [[mechanic_vscode_rename_atom]]
test('the rename command shows a failed update and opens nothing', async (t) => {
    const { root, seen } = start(t, {}, { update: { stderr: 'the id is taken\n', status: 1 } });
    editor.api.window.activeTextEditor = { document: atom(root, 'req_old') };
    seen.answers.input = 'req_new';

    await seen.commands['atd.renameAtom']();

    assert.deepStrictEqual(seen.messages, [['error', 'Failed to rename atom: the id is taken']]);
    assert.deepStrictEqual(seen.opened, []);
});

// @test-link [[mechanic_vscode_rename_atom]]
test('keeping the same id changes nothing', async (t) => {
    const { root, fake, seen } = start(t, {});
    editor.api.window.activeTextEditor = { document: atom(root, 'req_old') };
    seen.answers.input = 'req_old';

    await seen.commands['atd.renameAtom']();

    assert.deepStrictEqual(fake.calls(), []);
});

test('a failed trace is shown above the file and in the hover', async (t) => {
    const { root, seen } = start(t, {}, { trace: { stderr: 'graph is broken\nmore\n', status: 1 } });
    const document = {
        fileName: atom(root, 'a').fileName,
        getText: () => 'id: a\n',
        getWordRangeAtPosition: () => ({})
    };

    const lenses = await seen.providers.codeLens.provideCodeLenses(document);
    const hover = await seen.providers.hover.provideHover(
        { ...document, getText: () => '@spec-link [[a]]' }, {});

    assert.deepStrictEqual(lenses.map(l => l.command.title), ['⚠️ atd trace failed: graph is broken', '✏️ Rename Atom']);
    assert.match(hover.contents.value, /atd trace failed: graph is broken/);
});

test('the sidebar marks a node whose trace failed and says why', async (t) => {
    const { root, seen } = start(t, { '.atd': { docs_path: 'docs' } },
        { trace: { stderr: 'graph is broken\n', status: 1 } });
    fs.mkdirSync(path.join(root, 'docs'));
    fs.writeFileSync(atom(root, 'a').fileName, 'parents:\n  - [[p]]\ndependents: []\n');
    seen.tree.refresh('a');

    const [node] = await seen.tree.getChildren({ contextValue: 'parents' });

    assert.strictEqual(node.iconPath.args[0], 'error');
    assert.strictEqual(node.tooltip, 'graph is broken');
});
