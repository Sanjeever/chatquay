import { goEnv, mygo } from './lib.mjs';

const args = process.argv.slice(2).filter((arg) => arg !== '--');

mygo(['dev', ...args], { env: goEnv({ CGO_ENABLED: '0' }) });
