import { execFileSync, spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';

export const root = fileURLToPath(new URL('../', import.meta.url));
export const isWindows = process.platform === 'win32';
export const isMac = process.platform === 'darwin';

const webViewTag = 'mygo_nowebview';

function addWebViewTag(flags) {
  const existing = flags?.match(/(?:^|\s)-tags=(?:"([^"]*)"|(\S+))/);
  if (!existing) return flags ? `${flags} -tags=${webViewTag}` : `-tags=${webViewTag}`;
  const tags = (existing[1] ?? existing[2]).split(',');
  if (tags.includes(webViewTag)) return flags;
  const updated = `-tags=${[...tags, webViewTag].join(',')}`;
  return flags.replace(existing[0], existing[0].startsWith(' ') ? ` ${updated}` : updated);
}

export function goEnv(extra = {}, windows = isWindows) {
  const env = { ...process.env, ...extra };
  if (windows) env.GOFLAGS = addWebViewTag(env.GOFLAGS);
  return env;
}

export function run(command, args, { env = process.env, cwd = root, allowFailure = false } = {}) {
  console.log(`\n$ ${[command, ...args].join(' ')}`);
  const result = spawnSync(command, args, { cwd, env, stdio: 'inherit', windowsHide: true });
  if (result.error) throw result.error;
  if (result.signal) {
    console.error(`${command} terminated by ${result.signal}`);
    if (allowFailure) return 1;
    process.exit(1);
  }
  if (result.status !== 0 && !allowFailure) process.exit(result.status ?? 1);
  return result.status ?? 1;
}

export function go(args, options) {
  return run('go', args, options);
}

export function mygo(args, options) {
  return run('go', ['tool', 'mygo', ...args], options);
}

export function goFiles() {
  const output = execFileSync('git', ['ls-files', '-z', '*.go'], {
    cwd: root,
    encoding: 'utf8',
  });
  return output.split('\0').filter(Boolean);
}

export function formatProblems() {
  const files = goFiles();
  if (!files.length) return [];
  const result = spawnSync('gofmt', ['-l', ...files], {
    cwd: root,
    encoding: 'utf8',
    maxBuffer: 64 * 1024 * 1024,
  });
  if (result.error) throw result.error;
  if (result.status !== 0) process.exit(result.status ?? 1);
  return result.stdout.split(/\r?\n/).filter(Boolean);
}
