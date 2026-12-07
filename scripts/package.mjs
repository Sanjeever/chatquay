import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { chmod, copyFile, mkdir, mkdtemp, rename, rm } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { createInterface } from 'node:readline';
import { text } from 'node:stream/consumers';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('..', import.meta.url));
const artifacts = new Map([
  ['x86_64-pc-windows-msvc', 'ChatQuay-win-x64'],
  ['aarch64-apple-darwin', 'ChatQuay-mac-arm64'],
  ['x86_64-apple-darwin', 'ChatQuay-mac-x86_64'],
]);
const licenses = [
  'LICENSE',
  'THIRD-PARTY-NOTICES.md',
  'licenses/Geist-OFL.txt',
  'licenses/Geist-LICENSE.txt',
  'licenses/SourceSerif4-OFL.txt',
  'licenses/KaTeX-OFL.txt',
  'licenses/Lucide.txt',
];

async function run(command, args, { env = process.env, readStdout } = {}) {
  const child = spawn(command, args, {
    cwd: root,
    env,
    stdio: ['inherit', readStdout ? 'pipe' : 'inherit', 'inherit'],
    windowsHide: true,
  });
  const [[code, signal], output] = await Promise.all([
    once(child, 'close'),
    readStdout?.(child.stdout),
  ]);
  if (code !== 0) {
    throw new Error(`${command} ${args[0]} failed (${signal ?? `exit code ${code}`})`);
  }
  return output;
}

async function readExecutable(stream) {
  let executable;
  for await (const line of createInterface({ input: stream, crlfDelay: Infinity })) {
    if (!line.startsWith('{')) {
      console.log(line);
      continue;
    }
    const message = JSON.parse(line);
    if (message.reason === 'compiler-artifact' && message.target.name === 'chatquay'
        && message.target.kind.includes('bin') && message.executable) {
      executable = message.executable;
    }
  }
  return executable;
}

async function packageChatQuay() {
  const rustc = await run('rustc', ['-vV'], { readStdout: text });
  const target = rustc.match(/^host: (\S+)/m)?.[1];
  const artifact = artifacts.get(target);
  if (!artifact) {
    throw new Error(`Unsupported Rust host for packaging (${target ?? 'unknown'})`);
  }

  const macOS = target.endsWith('-apple-darwin');
  const binary = await run('cargo', [
    'build', '--locked', '--release', '--bin', 'chatquay', '--target', target,
    '--message-format=json-render-diagnostics',
  ], {
    env: macOS ? { ...process.env, MACOSX_DEPLOYMENT_TARGET: '13.0' } : process.env,
    readStdout: readExecutable,
  });
  if (!binary) {
    throw new Error('Cargo did not report the ChatQuay executable');
  }

  const dist = join(root, 'dist');
  await mkdir(dist, { recursive: true });
  const scratch = await mkdtemp(join(dist, '.package-'));
  try {
    const stage = join(scratch, macOS ? 'ChatQuay.app' : artifact);
    const executable = join(stage, macOS ? 'Contents/MacOS/ChatQuay' : 'ChatQuay.exe');
    const resources = macOS ? join(stage, 'Contents', 'Resources') : stage;
    await mkdir(dirname(executable), { recursive: true });
    await mkdir(join(resources, 'licenses'), { recursive: true });
    await copyFile(binary, executable);
    for (const license of licenses) {
      await copyFile(join(root, license), join(resources, license));
    }
    await run('cargo', [
      'about', 'generate', '--locked', '--fail',
      '--output-file', join(resources, 'dependency-licenses.html'), '.github/license-notices.hbs',
    ]);

    if (macOS) {
      const metadata = await run('cargo', [
        'metadata', '--locked', '--no-deps', '--format-version', '1',
      ], { readStdout: text });
      const { version } = JSON.parse(metadata).packages.find(({ name }) => name === 'chatquay');
      const plist = join(stage, 'Contents', 'Info.plist');
      await chmod(executable, 0o755);
      await copyFile(join(root, 'assets', 'chatquay.icns'), join(resources, 'ChatQuay.icns'));
      await copyFile(join(root, 'assets', 'Info.plist'), plist);
      await run('/usr/libexec/PlistBuddy', [
        '-c', `Set :CFBundleShortVersionString ${version}`,
        '-c', `Set :CFBundleVersion ${version}`, plist,
      ]);
      await run('codesign', ['--force', '--sign', '-', stage]);
      await run('codesign', ['--verify', '--strict', stage]);
    }

    await run(executable, ['--smoke-test']);
    const zip = join(scratch, `${artifact}.zip`);
    if (macOS) {
      await run('ditto', ['-c', '-k', '--sequesterRsrc', '--keepParent', stage, zip]);
    } else {
      await run('tar.exe', ['-caf', zip, '-C', scratch, artifact]);
    }
    const destination = join(dist, `${artifact}.zip`);
    await rename(zip, destination);
    console.log(destination);
  } finally {
    await rm(scratch, { recursive: true, force: true });
  }
}

await packageChatQuay();
