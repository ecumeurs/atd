// @ts-check
// @spec-link [[specification_vscode_atd_linker]]
/** @typedef {import('vscode')} vscode */
const vscode = require('vscode');
const fs = require('fs');
const path = require('path');
const atd = require('./lib/atd');
const { graphPage } = require('./lib/graph-page');

/**
 * What the parts of the extension share.
 * @typedef {object} Session
 * @property {vscode.ExtensionContext} context
 * @property {string} root the first workspace folder
 * @property {vscode.OutputChannel} output
 * @property {vscode.StatusBarItem} statusBar
 * @property {string} docsPath
 * @property {any} workspaceConfig
 * @property {any} activeProject
 */

/** @param {Session} session */
function atdOptions(session) {
    return {
        cwd: session.root,
        onWarning: text => session.output.appendLine(`stderr: ${text}`)
    };
}

/**
 * @param {Session} session
 * @param {string} atomId
 */
async function traceAtom(session, atomId) {
    try {
        return await atd.trace(atomId, atdOptions(session));
    } catch (e) {
        session.output.appendLine(`[ATD Linker ERROR] trace ${atomId}: ${e.message}`);
        throw e;
    }
}

const percent = rate => Math.round(rate * 100);
const isAtomFile = document => document.fileName.endsWith('.atom.md');

// Sets the active project and updates docsPath + status bar accordingly.
function setActiveProject(session, proj) {
    session.activeProject = proj;
    const projAtdFile = path.join(session.root, proj.path, '.atd');
    let projDocsPath = proj.docs_path || 'docs/';
    try {
        if (fs.existsSync(projAtdFile)) {
            const cfg = JSON.parse(fs.readFileSync(projAtdFile, 'utf8'));
            projDocsPath = cfg.docs_path || projDocsPath;
        }
    } catch (e) { /* keep default */ }
    session.docsPath = path.join(proj.path, projDocsPath);
    session.statusBar.text = `$(project) ATD: ${proj.name}`;
    session.statusBar.show();
    session.output.appendLine(`[ATD Linker] Active project: ${proj.name} (docs: ${session.docsPath})`);
}

function loadWorkspace(session) {
    const wsFile = path.join(session.root, '.atd.workspace');
    try {
        if (fs.existsSync(wsFile)) {
            const data = fs.readFileSync(wsFile, 'utf8');
            session.workspaceConfig = JSON.parse(data);
            session.output.appendLine(`[ATD Linker] Loaded workspace with ${session.workspaceConfig.projects?.length || 0} projects.`);
            // Auto-select the first project if none is active yet
            if (!session.activeProject && session.workspaceConfig.projects?.length > 0) {
                setActiveProject(session, session.workspaceConfig.projects[0]);
            }
        }
    } catch (err) {
        session.output.appendLine(`[ATD Linker ERROR] Failed to parse .atd.workspace: ${err}`);
    }
}

// @spec-link [[mechanic_vscode_atd_config]]
function loadConfig(session) {
    const atdFile = path.join(session.root, '.atd');
    try {
        if (fs.existsSync(atdFile)) {
            const data = fs.readFileSync(atdFile, 'utf8');
            const config = JSON.parse(data);
            session.docsPath = config.docs_path || 'docs/';
            session.output.appendLine(`[ATD Linker] Loaded docs_path: ${session.docsPath}`);
        }
    } catch (err) {
        session.output.appendLine(`[ATD Linker ERROR] Failed to parse .atd config: ${err}`);
    }
}

/** @param {Session} session */
function watchConfig(session) {
    return [['.atd', loadConfig], ['.atd.workspace', loadWorkspace]].map(([name, load]) => {
        const watcher = vscode.workspace.createFileSystemWatcher(new vscode.RelativePattern(session.root, String(name)));
        const reload = () => { /** @type {Function} */(load)(session); };
        watcher.onDidChange(reload);
        watcher.onDidCreate(reload);
        return watcher;
    });
}

function getTargetUri(session, ATDId) {
    // Handle cross-project references [[project:atom_id]]
    if (ATDId.includes(':') && session.workspaceConfig) {
        const [projName, atomId] = ATDId.split(':');
        const proj = session.workspaceConfig.projects.find(p => p.name === projName);
        if (proj) {
            const projDocs = proj.docs_path || 'docs/';
            const targetPath = path.join(session.root, proj.path, projDocs, `${atomId}.atom.md`);
            return vscode.Uri.file(targetPath);
        }
    }

    // Default to local project
    const targetPath = path.join(session.root, session.docsPath, `${ATDId}.atom.md`);
    return vscode.Uri.file(targetPath);
}

// @spec-link [[mechanic_vscode_atom_parser]]
// Helper to read and parse an atom file lightly
function parseAtomMetadata(session, atomId) {
    try {
        const uri = getTargetUri(session, atomId);
        if (!fs.existsSync(uri.fsPath)) return null;
        const content = fs.readFileSync(uri.fsPath, 'utf8');

        const layerMatch = content.match(/^layer:\s*(.+)$/m);
        const statusMatch = content.match(/^status:\s*(.+)$/m);
        const priorityMatch = content.match(/^priority:\s*(.+)$/m);
        const intentMatch = content.match(/## INTENT\n([^#]+)/);

        const getLinks = (section) => {
            const sectionRegex = new RegExp(`${section}:\\s*\\n(?:\\s*-\\s*\\[\\[([a-zA-Z0-9_\\-\\:]+)\\]\\]\\n?)*`, 'm');
            const match = content.match(sectionRegex);
            if (!match) return [];
            return [...match[0].matchAll(/\[\[([a-zA-Z0-9_\\-\\:]+)\]\]/g)].map(m => m[1]);
        };

        return {
            layer: layerMatch ? layerMatch[1].trim() : 'UNKNOWN',
            status: statusMatch ? statusMatch[1].trim() : 'UNKNOWN',
            priority: priorityMatch ? priorityMatch[1].trim() : '?',
            intent: intentMatch ? intentMatch[1].trim() : 'No intent documented.',
            parents: getLinks('parents'),
            dependents: getLinks('dependents')
        };
    } catch (e) {
        return null;
    }
}

// @spec-link [[service_vscode_linker_features]]
// @spec-link [[mechanic_vscode_link_provider]]
function registerLinkProviders(session) {
    const linkProvider = vscode.languages.registerDocumentLinkProvider('*', {
        provideDocumentLinks(document) {
            const text = document.getText();
            const links = [];
            const regex = /\[\[([^\]]+)\]\]/g;
            let match;
            while ((match = regex.exec(text))) {
                const ATDId = match[1];
                const startPos = document.positionAt(match.index);
                const endPos = document.positionAt(match.index + match[0].length);
                links.push(new vscode.DocumentLink(new vscode.Range(startPos, endPos), getTargetUri(session, ATDId)));
            }
            return links;
        }
    });

    const definitionProvider = vscode.languages.registerDefinitionProvider('*', {
        provideDefinition(document, position) {
            const wordRange = document.getWordRangeAtPosition(position, /\[\[[^\]]+\]\]/);
            if (!wordRange) return null;
            const ATDId = document.getText(wordRange).replace('[[', '').replace(']]', '');
            return new vscode.Location(getTargetUri(session, ATDId), new vscode.Position(0, 0));
        }
    });
    return [linkProvider, definitionProvider];
}

function renameLens() {
    return new vscode.CodeLens(new vscode.Range(0, 0, 0, 0), {
        title: '✏️ Rename Atom',
        command: 'atd.renameAtom'
    });
}

// @spec-link [[mechanic_vscode_codelens_provider]]
function registerCodeLens(session) {
    const lensEmitter = new vscode.EventEmitter();
    const codeLensProvider = vscode.languages.registerCodeLensProvider({ scheme: 'file', language: 'markdown' }, {
        onDidChangeCodeLenses: lensEmitter.event,
        async provideCodeLenses(document) {
            if (!document.fileName.endsWith('.atom.md')) return [];
            const text = document.getText(new vscode.Range(0, 0, 20, 0));
            const idMatch = text.match(/^id:\s*([a-zA-Z0-9_-]+)/m);
            if (!idMatch) return [];

            const atomId = idMatch[1];
            try {
                const traceData = await traceAtom(session, atomId);

                const implPercent = percent(traceData.health_summary.implementation_rate);
                const testPercent = percent(traceData.health_summary.test_coverage_rate);
                const warningCount = traceData.warnings ? traceData.warnings.length : 0;

                return [
                    new vscode.CodeLens(new vscode.Range(0, 0, 0, 0), {
                        title: `✅ Ancestry | ⚙️ Impl: ${implPercent}% | 🧪 Tests: ${testPercent}% ${warningCount > 0 ? `| ⚠️ ${warningCount}` : ''}`,
                        command: 'atd.showDetails',
                        arguments: [traceData]
                    }),
                    renameLens()
                ];
            } catch (e) {
                return [
                    new vscode.CodeLens(new vscode.Range(0, 0, 0, 0), {
                        title: `⚠️ atd trace failed: ${e.message.split('\n')[0]}`,
                        command: ''
                    }),
                    renameLens()
                ];
            }
        }
    });
    return codeLensProvider;
}

function registerShowDetails() {
    const showDetailsCommand = vscode.commands.registerCommand('atd.showDetails', (traceData) => {
        if (traceData.warnings && traceData.warnings.length > 0) {
            vscode.window.showWarningMessage(`Warnings for ${traceData.target_id}:\n• ${traceData.warnings.join('\n• ')}`, { modal: true });
        } else {
            vscode.window.showInformationMessage(`Health for ${traceData.target_id} looks great!`);
        }
    });
    return showDetailsCommand;
}

// @spec-link [[mechanic_vscode_rename_atom]]
function registerRename(session) {
    const renameAtomCommand = vscode.commands.registerCommand('atd.renameAtom', async () => {
        const activeEditor = vscode.window.activeTextEditor;
        if (!activeEditor || !activeEditor.document.fileName.endsWith('.atom.md')) {
            vscode.window.showWarningMessage('Please open an .atom.md file to rename it.');
            return;
        }

        const fileName = path.basename(activeEditor.document.fileName);
        const currentID = fileName.replace('.atom.md', '');

        const newID = await vscode.window.showInputBox({
            prompt: 'Enter new atom ID',
            value: currentID,
            placeHolder: 'new_atom_id',
            validateInput: (value) => {
                if (!value || value.trim() === '') {
                    return 'Atom ID cannot be empty';
                }
                if (value.includes(' ') || value.includes('(') || value.includes(')')) {
                    return 'Atom ID cannot contain spaces or parentheses';
                }
                return null;
            }
        });

        if (!newID || newID === currentID) {
            return;
        }

        const trimmedID = newID.trim();
        session.output.appendLine(`[ATD Rename] Renaming ${currentID} to ${trimmedID}`);

        try {
            const renamed = await atd.renameAtom(activeEditor.document.fileName, trimmedID, atdOptions(session));
            session.output.appendLine(`[ATD Rename] Success: atom is now ${renamed.id}`);
            if (renamed.weaveError) {
                session.output.appendLine(`[ATD Rename ERROR] atd weave: ${renamed.weaveError.message}`);
                vscode.window.showErrorMessage(`Atom renamed to "${renamed.id}", but atd weave failed: ${renamed.weaveError.message}`);
            } else {
                vscode.window.showInformationMessage(`Atom renamed from "${currentID}" to "${renamed.id}"`);
            }

            const doc = await vscode.workspace.openTextDocument(vscode.Uri.file(renamed.file));
            await vscode.window.showTextDocument(doc);
        } catch (e) {
            session.output.appendLine(`[ATD Rename ERROR] ${e.message}`);
            vscode.window.showErrorMessage(`Failed to rename atom: ${e.message}`);
        }
    });
    return renameAtomCommand;
}

// @spec-link [[mechanic_vscode_switch_project]]
function registerSwitchProject(session) {
    const switchProjectCommand = vscode.commands.registerCommand('atd.switchProject', async () => {
        if (!session.workspaceConfig || !session.workspaceConfig.projects?.length) {
            vscode.window.showInformationMessage('ATD: Not in a multi-project workspace.');
            return;
        }
        /** @type {Array<vscode.QuickPickItem & {project: any}>} */
        const items = session.workspaceConfig.projects.map(p => ({
            label: p.name,
            description: p.path,
            detail: session.activeProject?.name === p.name ? '$(check) currently active' : '',
            project: p
        }));
        const selected = await vscode.window.showQuickPick(items, {
            placeHolder: 'Select active ATD project',
            matchOnDescription: true
        });
        if (selected) {
            setActiveProject(session, selected.project);
            vscode.window.showInformationMessage(`ATD: Switched to project "${selected.label}"`);
        }
    });
    return switchProjectCommand;
}

// @spec-link [[mechanic_vscode_hover_provider]]
function registerHover(session) {
    const hoverProvider = vscode.languages.registerHoverProvider('*', {
        async provideHover(document, position) {
            const range = document.getWordRangeAtPosition(position, /@spec-link\s+\[\[([a-zA-Z0-9_\-\:]+)\]\]/);
            if (!range) return null;

            const text = document.getText(range);
            const match = text.match(/\[\[([a-zA-Z0-9_\-\:]+)\]\]/);
            if (!match) return null;

            const atomId = match[1];
            const meta = parseAtomMetadata(session, atomId);

            let traceData = null;
            let traceFailure = '';
            try {
                traceData = await traceAtom(session, atomId);
            } catch (e) {
                traceFailure = e.message;
            }

            const md = new vscode.MarkdownString();
            md.isTrusted = true;

            if (meta) {
                md.appendMarkdown(`### 📄 ${atomId} \n\n`);
                md.appendMarkdown(`**Layer:** ${meta.layer} | **Status:** ${meta.status} | **Priority:** ${meta.priority}\n\n`);

                if (traceData) {
                    const implPercent = percent(traceData.health_summary.implementation_rate);
                    const testPercent = percent(traceData.health_summary.test_coverage_rate);
                    const warnIcon = (traceData.warnings && traceData.warnings.length > 0) ? '🔴' : '🟢';
                    md.appendMarkdown(`**Health:** ⚙️ ${implPercent}% Impl | 🧪 ${testPercent}% Tests ${warnIcon}\n\n`);
                }

                md.appendMarkdown(`---\n**INTENT:**\n*${meta.intent}*\n\n---\n`);

                // Add a command link to open the file directly from the hover
                const args = encodeURIComponent(JSON.stringify([getTargetUri(session, atomId)]));
                md.appendMarkdown(`[📂 Open Document](command:vscode.open?${args})`);
            } else {
                md.appendMarkdown(`⚠️ **Atom not found:** \`${atomId}\``);
            }

            if (traceFailure) {
                // As text: what atd printed must not become a link here.
                md.appendMarkdown('\n\n');
                md.appendText(`⚠️ atd trace failed: ${traceFailure}`);
            }

            return new vscode.Hover(md, range);
        }
    });
    return hoverProvider;
}

// @spec-link [[mechanic_vscode_sidebar_tree]]
class ATDGraphProvider {
    constructor(session) {
        this.session = session;
        this._onDidChangeTreeData = new vscode.EventEmitter();
        this.onDidChangeTreeData = this._onDidChangeTreeData.event;
        this.currentAtomId = null;
    }

    refresh(atomId) {
        this.currentAtomId = atomId;
        this._onDidChangeTreeData.fire();
    }

    getTreeItem(element) { return element; }

    async getChildren(element) {
        if (!this.currentAtomId) return [new vscode.TreeItem("Open an .atom.md file to view its graph")];

        if (!element) {
            const meta = parseAtomMetadata(this.session, this.currentAtomId);
            const cur = new vscode.TreeItem(`📍 CURRENT: ${this.currentAtomId}`, vscode.TreeItemCollapsibleState.None);
            const parents = new vscode.TreeItem(`🔻 PARENTS (${meta?.parents.length || 0})`, vscode.TreeItemCollapsibleState.Expanded);
            parents.contextValue = 'parents';
            const deps = new vscode.TreeItem(`🔻 DEPENDENTS (${meta?.dependents.length || 0})`, vscode.TreeItemCollapsibleState.Expanded);
            deps.contextValue = 'deps';
            return [cur, parents, deps];
        }

        const meta = parseAtomMetadata(this.session, this.currentAtomId);
        if (!meta) return [];

        let listToProcess = [];
        if (element.contextValue === 'parents') listToProcess = meta.parents;
        if (element.contextValue === 'deps') listToProcess = meta.dependents;

        // Fetch health for each child asynchronously
        return Promise.all(listToProcess.map(id => this.getNode(id)));
    }

    async getNode(id) {
        const childMeta = parseAtomMetadata(this.session, id);
        const item = new vscode.TreeItem(`${id}`, vscode.TreeItemCollapsibleState.None);
        item.description = childMeta ? childMeta.layer : 'Unknown';

        try {
            const trace = await traceAtom(this.session, id);
            if (trace.health_summary.implementation_rate === 1 && trace.health_summary.test_coverage_rate === 1) {
                item.iconPath = new vscode.ThemeIcon('pass');
            } else {
                item.iconPath = new vscode.ThemeIcon('warning', new vscode.ThemeColor('problemsWarningIcon.foreground'));
            }
        } catch (e) {
            item.iconPath = new vscode.ThemeIcon('error', new vscode.ThemeColor('problemsErrorIcon.foreground'));
            item.tooltip = e.message;
        }

        item.command = {
            command: 'vscode.open',
            title: "Open File",
            arguments: [getTargetUri(this.session, id)]
        };
        return item;
    }
}

// @spec-link [[mechanic_vscode_webview_graph]]
function createGraphView(session) {
    let graphPanel = undefined; // Track the open panel

    // Helper function to update or create the graph
    const updateGraphPanel = async (editor) => {
        if (!editor || !isAtomFile(editor.document)) {
            return; // Ignore non-ATD files
        }

        const atomId = path.basename(editor.document.fileName, '.atom.md');

        // If the panel isn't open, create it
        if (!graphPanel) {
            graphPanel = vscode.window.createWebviewPanel(
                'atdGraph',
                `ATD Graph`,
                vscode.ViewColumn.Beside, // Open beside the current editor
                {
                    enableScripts: true,
                    retainContextWhenHidden: true, // Keeps the graph loaded when switching tabs
                    localResourceRoots: [vscode.Uri.joinPath(session.context.extensionUri, 'node_modules', 'vis-network', 'standalone', 'umd')]
                }
            );

            // Clean up the reference if the user closes the tab
            graphPanel.onDidDispose(() => {
                graphPanel = undefined;
            });
        }

        // Update the panel's title and show a loading state
        graphPanel.title = `ATD: ${atomId}`;
        graphPanel.webview.html = `
            <div style="padding: 20px; font-family: sans-serif; color: var(--vscode-editor-foreground);">
                <h2>Loading Graph for ${atomId}...</h2>
            </div>`;

        try {
            // Fetch new trace data for the newly opened file
            const traceData = await traceAtom(session, atomId);

            // Re-inject the HTML with the new data
            const visNetworkUri = graphPanel.webview.asWebviewUri(
                vscode.Uri.joinPath(session.context.extensionUri, 'node_modules', 'vis-network', 'standalone', 'umd', 'vis-network.min.js')
            );

            graphPanel.webview.html = graphPage(atomId, traceData, visNetworkUri);
        } catch (e) {
            graphPanel.webview.html = `<div style="padding: 20px;"><h1>Error generating graph</h1><p>${e.message.replace(/</g, '&lt;').replace(/>/g, '&gt;')}</p></div>`;
        }
    };

    return { update: updateGraphPanel, isOpen: () => Boolean(graphPanel) };
}

// @spec-link [[service_vscode_atd_ui]]
function registerGraphViews(session) {
    const tree = new ATDGraphProvider(session);
    const graph = createGraphView(session);

    // The manual command now just triggers the update function
    const showGraphCommand = vscode.commands.registerCommand('atd.showFullGraph', () => {
        graph.update(vscode.window.activeTextEditor);
    });

    // A tab change updates both the sidebar and the webview
    const editorListener = vscode.window.onDidChangeActiveTextEditor(editor => {
        if (editor && isAtomFile(editor.document)) {
            tree.refresh(path.basename(editor.document.fileName, '.atom.md'));

            // Opens the graph on its own if enabled
            const autoShow = vscode.workspace.getConfiguration('atd').get('autoShowGraph', true);
            if (autoShow || graph.isOpen()) {
                graph.update(editor);
            }
        }
    });

    return [vscode.window.registerTreeDataProvider('atdGraphExplorer', tree), showGraphCommand, editorListener];
}

/**
 * @param {vscode.ExtensionContext} context
 */
function activate(context) {
    const output = vscode.window.createOutputChannel("ATD Linker");
    context.subscriptions.push(output);
    output.appendLine("[ATD Linker] Extension activation started.");

    // Status bar item showing the active project (workspace mode only)
    const statusBar = vscode.window.createStatusBarItem(vscode.StatusBarAlignment.Left, 100);
    statusBar.command = 'atd.switchProject';
    statusBar.tooltip = 'ATD: click to switch active project';
    context.subscriptions.push(statusBar);

    // Get the first open workspace folder
    const workspaceFolder = vscode.workspace.workspaceFolders?.[0];
    if (!workspaceFolder) {
        output.appendLine("[ATD Linker] No workspace folder found.");
        return;
    }

    /** @type {Session} */
    const session = {
        context, output, statusBar,
        root: workspaceFolder.uri.fsPath,
        docsPath: '',
        workspaceConfig: null,
        activeProject: null
    };
    loadWorkspace(session);
    loadConfig(session);

    context.subscriptions.push(
        ...watchConfig(session),
        ...registerLinkProviders(session),
        registerCodeLens(session),
        registerShowDetails(),
        registerRename(session),
        registerSwitchProject(session),
        registerHover(session),
        ...registerGraphViews(session)
    );
}

function deactivate() { }

module.exports = { activate, deactivate };
