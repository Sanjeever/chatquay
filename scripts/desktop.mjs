import { spawnSync } from 'node:child_process';
import { existsSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('../', import.meta.url));
const executable = {
    darwin: 'dist/ChatQuay.app/Contents/MacOS/ChatQuay',
    win32: 'dist/bin/ChatQuay.exe',
}[process.platform];

function run(command, args) {
    const { error, status, signal } = spawnSync(command, args, { cwd: root, stdio: 'inherit' });
    if (error) {
        console.error(error.message);
        process.exit(1);
    }
    if (signal) {
        console.error(`${command} stopped on ${signal}`);
        process.exit(1);
    }
    if (status !== 0) process.exit(status);
}

if (!executable) {
    console.error(`Unsupported desktop platform: ${process.platform}`);
    process.exit(1);
}

const [task, ...args] = process.argv.slice(2);
switch (task) {
    case 'dev':
        if (!existsSync(join(root, 'build/dev/build.ninja'))) {
            run('cmake', ['--preset', 'dev']);
        }
        run('cmake', ['--build', '--preset', 'dev', '--target', 'install']);
        run(join(root, executable), args);
        break;
    case 'smoke':
        run(join(root, executable), ['--smoke-test', ...args]);
        break;
    default:
        console.error('Usage: node scripts/desktop.mjs <dev|smoke>');
        process.exit(1);
}
