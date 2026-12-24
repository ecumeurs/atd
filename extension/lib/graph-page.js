// @ts-check
// The graph page of one atom. No editor here.

/**
 * @param {string} atomId
 * @param {any} traceData
 * @param {{toString(): string}} visNetworkUri
 */
// @spec-link [[mechanic_vscode_webview_graph]]
function graphPage(atomId, traceData, visNetworkUri) {
    return `
        <!DOCTYPE html>
        <html lang="en">
        <head>
            <script type="text/javascript" src="${visNetworkUri}"></script>
            <style type="text/css">
                body { margin: 0; padding: 0; background: var(--vscode-editor-background); color: var(--vscode-editor-foreground); font-family: sans-serif; }
                #mynetwork { width: 100vw; height: 100vh; }
                .header { position: absolute; top: 10px; left: 10px; z-index: 10; background: var(--vscode-editor-background); padding: 10px; border-radius: 5px; border: 1px solid var(--vscode-panel-border); }
            </style>
        </head>
        <body>
            <div class="header">
                <h2>${atomId}</h2>
                <p>Scroll to zoom. Drag to move.</p>
            </div>
            <div id="mynetwork"></div>
            <script type="text/javascript">
                const traceData = ${JSON.stringify(traceData)};
                
                const nodes = new vis.DataSet();
                const edges = new vis.DataSet();
                
                // Center Node
                nodes.add({ 
                    id: traceData.target_id, 
                    label: traceData.target_id + "\\n(" + traceData.layer + ")", 
                    shape: 'box', 
                    color: { background: '#007acc', border: '#005a9e' }, 
                    font: { color: 'white', face: 'monospace' },
                    borderWidth: 2
                });
                
                // Parents
                if (traceData.graph_slice && traceData.graph_slice.parents) {
                    traceData.graph_slice.parents.forEach(p => {
                        if (!nodes.get(p)) {
                            nodes.add({ id: p, label: p, shape: 'ellipse', color: '#4d4d4d', font: { color: 'white' } });
                        }
                        edges.add({ from: p, to: traceData.target_id, arrows: 'to', color: '#888888' });
                    });
                }
                
                // Dependents
                if (traceData.graph_slice && traceData.graph_slice.dependents) {
                    traceData.graph_slice.dependents.forEach(d => {
                        if (!nodes.get(d)) {
                            nodes.add({ id: d, label: d, shape: 'ellipse', color: '#4d4d4d', font: { color: 'white' } });
                        }
                        edges.add({ from: traceData.target_id, to: d, arrows: 'to', color: '#888888' });
                    });
                }

                // Code Links
                if (traceData.graph_slice && traceData.graph_slice.code_links) {
                    traceData.graph_slice.code_links.forEach(codeFile => {
                        if (!nodes.get(codeFile)) {
                            nodes.add({ id: codeFile, label: codeFile, shape: 'text', font: { color: '#4EC9B0' } });
                        }
                        edges.add({ from: traceData.target_id, to: codeFile, arrows: 'to', color: '#4EC9B0', dashes: true });
                    });
                }
                
                const container = document.getElementById('mynetwork');
                const data = { nodes: nodes, edges: edges };
                const options = {
                    physics: { solver: 'repulsion', repulsion: { nodeDistance: 150 } },
                    layout: { hierarchical: { direction: 'UD', sortMethod: 'directed' } }
                };
                
                new vis.Network(container, data, options);
            </script>
        </body>
        </html>
    `;
}

module.exports = { graphPage };
