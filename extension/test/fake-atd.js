#!/usr/bin/env node
// A stand-in for atd. Run as `atd`, it answers from the plan named by
// FAKE_ATD_PLAN and records when each call starts and ends. Required by a
// test, it puts itself first on the PATH.
const fs = require('fs');
const os = require('os');
const path = require('path');

/**
 * @typedef {{stdout?: string, stderr?: string, status?: number, delayMs?: number}} Answer
 * @param {Record<string, Answer>} plan one answer per atd command
 */
function install(plan) {
    const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'fake-atd-'));
    const planFile = path.join(dir, 'plan.json');
    const logFile = path.join(dir, 'calls.log');
    fs.symlinkSync(__filename, path.join(dir, 'atd'));
    fs.writeFileSync(planFile, JSON.stringify(plan));
    fs.writeFileSync(logFile, '');
    const before = process.env.PATH;
    process.env.PATH = `${dir}${path.delimiter}${before}`;
    process.env.FAKE_ATD_PLAN = planFile;
    process.env.FAKE_ATD_LOG = logFile;

    return {
        dir,
        calls: () => fs.readFileSync(logFile, 'utf8').split('\n').filter(Boolean).map(line => JSON.parse(line)),
        remove() {
            process.env.PATH = before;
            fs.rmSync(dir, { recursive: true, force: true });
        }
    };
}

function answer(args) {
    const plan = JSON.parse(fs.readFileSync(process.env.FAKE_ATD_PLAN, 'utf8'));
    const reply = plan[args[0]] || { stderr: `unknown command ${args[0]}\n`, status: 1 };
    const record = (event) => fs.appendFileSync(process.env.FAKE_ATD_LOG,
        JSON.stringify({ event, command: args[0], args, cwd: process.cwd() }) + '\n');
    record('start');
    setTimeout(() => {
        if (reply.stderr) process.stderr.write(reply.stderr);
        if (reply.stdout) process.stdout.write(reply.stdout);
        process.exitCode = reply.status || 0;
        record('end');
    }, reply.delayMs || 0);
}

if (require.main === module) {
    answer(process.argv.slice(2));
} else {
    module.exports = { install };
}
