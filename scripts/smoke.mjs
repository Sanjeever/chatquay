import { spawnSync } from 'node:child_process';
import { existsSync, mkdtempSync, readdirSync, rmSync, statSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { isMac, isWindows, root, run } from './lib.mjs';

const out = join(root, 'dist', 'mygo');

function fail(message) {
  console.error(message);
  process.exit(1);
}

function find(dir, predicate, results = []) {
  if (!existsSync(dir)) return results;
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const path = join(dir, entry.name);
    if (predicate(path, entry)) results.push(path);
    if (entry.isDirectory()) find(path, predicate, results);
  }
  return results;
}

function newest(paths) {
  return paths.sort((a, b) => statSync(b).mtimeMs - statSync(a).mtimeMs)[0];
}

function filesIn(dir, predicate) {
  return readdirSync(dir, { withFileTypes: true })
    .filter((entry) => entry.isFile() && predicate(entry.name))
    .map((entry) => join(dir, entry.name))
    .sort();
}

if (!existsSync(out)) fail('Package output not found; run pnpm build first.');

let binary;
let packageDir;

if (isMac) {
  const app = newest(find(out, (path, entry) => entry.isDirectory() && entry.name === 'ChatQuay.app'));
  if (!app) fail('ChatQuay.app not found under dist/mygo; run pnpm build first.');

  run('codesign', ['--verify', '--deep', '--strict', app]);

  packageDir = dirname(app);
  const images = filesIn(packageDir, (name) => name.endsWith('.dmg'));
  if (!images.length) console.log('No disk image found next to ChatQuay.app.');
  for (const dmg of images) run('hdiutil', ['verify', dmg]);

  const executableDir = join(app, 'Contents', 'MacOS');
  const executable = readdirSync(executableDir, { withFileTypes: true }).find((entry) => entry.isFile());
  if (!executable) fail(`No executable found in ${executableDir}.`);
  binary = join(executableDir, executable.name);
} else if (isWindows) {
  const binaries = find(
    out,
    (path, entry) => entry.isFile() && entry.name.toLowerCase() === 'chatquay.exe',
  );
  if (!binaries.length) fail('ChatQuay.exe not found under dist/mygo; run pnpm build first.');
  binary = newest(binaries);
  packageDir = dirname(binary);

  const setups = filesIn(packageDir, (name) => /-setup-.*\.exe$/i.test(name));
  if (!setups.length) {
    fail('Windows installer not found next to ChatQuay.exe; build without -skip-installer first.');
  }
} else {
  fail(`Smoke test is not implemented for ${process.platform}.`);
}

const dataDir = mkdtempSync(join(tmpdir(), 'chatquay-smoke-'));

try {
  const result = spawnSync(binary, ['--smoke-test'], {
    cwd: root,
    env: { ...process.env, CHATQUAY_DATA_DIR: dataDir },
    stdio: 'inherit',
    windowsHide: true,
    timeout: 5 * 60 * 1000,
  });
  if (result.error) throw result.error;
  if (result.status !== 0) fail(`Smoke test failed with exit code ${result.status}.`);
} finally {
  rmSync(dataDir, { recursive: true, force: true });
}

console.log('\nSmoke test passed.');
