const test = require('node:test');
const assert = require('assert');
const fs = require('fs');
const os = require('os');
const path = require('path');
const { install } = require('./fake-atd');
const { renameAtom } = require('../lib/atd');

const cwd = os.tmpdir();
const printed = fs.readFileSync(
    path.join(__dirname, '..', '..', 'atd', 'testdata', 'golden', 'update_rename.txt'), 'utf8');
const oldFile = path.join(cwd, 'project', 'docs', 'req_zzfix_alpha.atom.md');

function withAtd(t, plan) {
    const fake = install(plan);
    t.after(fake.remove);
    return fake;
}

const steps = fake => fake.calls().map(call => `${call.event} ${call.command}`);

// @test-link [[mechanic_vscode_rename_atom]]
test('weave starts only after the update has ended', async (t) => {
    const fake = withAtd(t, { update: { stdout: printed, delayMs: 300 }, weave: { stdout: 'woven\n' } });

    await renameAtom(oldFile, 'req_new', { cwd });

    assert.deepStrictEqual(steps(fake), ['start update', 'end update', 'start weave', 'end weave']);
    assert.deepStrictEqual(fake.calls()[0].args, ['update', '--file', oldFile, '--set', 'id=req_new']);
});

// @test-link [[mechanic_vscode_rename_atom]]
test('the file is the one atd reports, not the one typed', async (t) => {
    withAtd(t, { update: { stdout: printed }, weave: {} });

    const renamed = await renameAtom(oldFile, 'req_zzfix_alpha_renamed', { cwd });

    assert.strictEqual(renamed.id, 'requirement_zzfix_alpha_renamed');
    assert.strictEqual(renamed.file,
        path.join(path.dirname(oldFile), 'requirement_zzfix_alpha_renamed.atom.md'));
    assert.strictEqual(renamed.weaveError, null);
});

// @test-link [[mechanic_vscode_rename_atom]]
test('a failed update says why and nothing else is run', async (t) => {
    const fake = withAtd(t, { update: { stderr: 'the id is taken\n', status: 1 }, weave: {} });

    await assert.rejects(renameAtom(oldFile, 'req_new', { cwd }), /the id is taken/);

    assert.deepStrictEqual(steps(fake), ['start update', 'end update']);
});

// @test-link [[mechanic_vscode_rename_atom]]
test('a warning from the update is not a failure', async (t) => {
    withAtd(t, { update: { stdout: printed, stderr: 'atd: skipping a file\n' }, weave: {} });
    const warnings = [];

    const renamed = await renameAtom(oldFile, 'req_new', { cwd, onWarning: text => warnings.push(text) });

    assert.strictEqual(renamed.id, 'requirement_zzfix_alpha_renamed');
    assert.deepStrictEqual(warnings, ['atd: skipping a file']);
});

test('a failed weave still gives the renamed file, with the reason', async (t) => {
    withAtd(t, { update: { stdout: printed }, weave: { stderr: 'weave broke\n', status: 1 } });

    const renamed = await renameAtom(oldFile, 'req_new', { cwd });

    assert.strictEqual(renamed.id, 'requirement_zzfix_alpha_renamed');
    assert.match(renamed.weaveError.message, /weave broke/);
});

test('an update that reports no new file is a failure', async (t) => {
    withAtd(t, { update: { stdout: 'Success: nothing\n' }, weave: {} });

    await assert.rejects(renameAtom(oldFile, 'req_new', { cwd }), /did not report the renamed file/);
});
