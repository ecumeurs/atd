// @ts-check
// Everything that runs atd. No editor here, and nothing newer than the Node of
// the oldest editor supported (14).
const cp = require('child_process');
const path = require('path');

/** @typedef {{cwd: string, onWarning?: (text: string) => void}} AtdOptions */

/**
 * Runs atd to its end and resolves with all it printed. Only its exit status
 * makes a failure.
 * @param {string[]} args
 * @param {AtdOptions} options
 * @returns {Promise<string>}
 */
// @spec-link [[specification_vscode_atd_linker]]
function runAtd(args, { cwd, onWarning }) {
    return new Promise((resolve, reject) => {
        const child = cp.spawn('atd', args, { cwd, stdio: ['ignore', 'pipe', 'pipe'] });
        const out = [];
        const err = [];
        child.stdout.on('data', data => out.push(data));
        child.stderr.on('data', data => err.push(data));
        child.on('error', e => reject(new Error(`could not run atd: ${e.message}`)));
        // 'close' rather than 'exit': both outputs have been read to the end.
        child.on('close', (status, signal) => {
            const stdout = Buffer.concat(out).toString('utf8');
            const stderr = Buffer.concat(err).toString('utf8').trim();
            if (status !== 0) {
                const ended = `atd ${args[0]} ended with ${signal || `status ${status}`}`;
                reject(new Error(stderr || stdout.trim() || ended));
                return;
            }
            if (stderr && onWarning) onWarning(stderr);
            resolve(stdout);
        });
    });
}

/**
 * @param {string} atomId
 * @param {AtdOptions} options
 */
async function trace(atomId, options) {
    const answer = await runAtd(['trace', atomId], options);
    try {
        return JSON.parse(answer);
    } catch (e) {
        throw new Error(`atd trace printed no readable answer: ${e.message}`);
    }
}

/**
 * Renames the atom in `file`, then weaves. A failed weave leaves the rename
 * done, so it is returned beside the new file rather than thrown.
 * @param {string} file
 * @param {string} newID
 * @param {AtdOptions} options
 * @returns {Promise<{id: string, file: string, weaveError: Error | null}>}
 */
// @spec-link [[mechanic_vscode_rename_atom]]
async function renameAtom(file, newID, options) {
    const answer = await runAtd(['update', '--file', file, '--set', `id=${newID}`], options);
    const reported = answer.match(/^Success: \w+ atom id=(\S+) \(([^)]+\.atom\.md)\)/m);
    let weaveError = null;
    try {
        await runAtd(['weave'], options);
    } catch (e) {
        weaveError = e;
    }
    if (!reported) throw new Error(`atd update did not report the renamed file: ${answer.trim()}`);
    return { id: reported[1], file: path.join(path.dirname(file), reported[2]), weaveError };
}

module.exports = { runAtd, trace, renameAtom };
