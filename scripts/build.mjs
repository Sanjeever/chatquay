import { goEnv, isMac, isWindows, mygo } from './lib.mjs';

const args = process.argv.slice(2).filter((arg) => arg !== '--');
let platform;

for (let index = 0; index < args.length; index += 1) {
  const arg = args[index];
  if (arg === '--platform') {
    platform = args[index + 1];
    args.splice(index, 2);
    break;
  }
  if (arg.startsWith('--platform=')) {
    platform = arg.slice('--platform='.length);
    args.splice(index, 1);
    break;
  }
}

if (!platform) {
  if (isMac) platform = 'darwin/universal';
  else if (isWindows) platform = 'windows/amd64';
  else platform = `${process.platform}/${process.arch}`;
}

const flags = isMac && platform.startsWith('darwin/') ? ['-skip-notarize'] : [];

mygo(['build', '-platform', platform, ...flags, ...args], {
  env: goEnv({ CGO_ENABLED: '0' }, platform.startsWith('windows/')),
});
