const test = require('node:test');
const assert = require('assert');
const os = require('os');
const { install } = require('./fake-atd');
const { runAtd, trace } = require('../lib/atd');

const cwd = os.tmpdir();

function withAtd(t, plan) {
    const fake = install(plan);
    t.after(fake.remove);
    return fake;
}

// @test-link [[specification_vscode_atd_linker]]
test('an answer of 200 KB arrives whole', async (t) => {
    const answer = { target_id: 'a', intent: 'é'.repeat(100 * 1024) };
    assert.ok(Buffer.byteLength(JSON.stringify(answer)) > 200 * 1024);
    withAtd(t, { trace: { stdout: JSON.stringify(answer) } });

    assert.deepStrictEqual(await trace('a', { cwd }), answer);
});

// @test-link [[specification_vscode_atd_linker]]
test('a warning on the error output does not discard the answer', async (t) => {
    withAtd(t, { trace: { stdout: '{"target_id":"a"}', stderr: 'atd: careful\n' } });
    const warnings = [];

    const answer = await trace('a', { cwd, onWarning: text => warnings.push(text) });

    assert.deepStrictEqual(answer, { target_id: 'a' });
    assert.deepStrictEqual(warnings, ['atd: careful']);
});

test('a failure carries what atd said', async (t) => {
    withAtd(t, { trace: { stdout: '{}', stderr: 'atom a not found\n', status: 1 } });

    await assert.rejects(trace('a', { cwd }), /atom a not found/);
});

test('a failure with nothing on the error output carries the status', async (t) => {
    withAtd(t, { trace: { status: 3 } });

    await assert.rejects(runAtd(['trace', 'a'], { cwd }), /atd trace ended with status 3/);
});

test('an answer that cannot be read is a failure', async (t) => {
    withAtd(t, { trace: { stdout: 'not json' } });

    await assert.rejects(trace('a', { cwd }), /no readable answer/);
});

test('atd missing from the PATH is a failure', async (t) => {
    const before = process.env.PATH;
    t.after(() => { process.env.PATH = before; });
    process.env.PATH = '';

    await assert.rejects(runAtd(['trace', 'a'], { cwd }), /could not run atd/);
});
