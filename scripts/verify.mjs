import { formatProblems, go, goEnv, isMac, mygo } from './lib.mjs';

const problems = formatProblems();
if (problems.length) {
  console.error('Unformatted Go files:');
  for (const file of problems) console.error(`  ${file}`);
  process.exit(1);
}
console.log('gofmt: clean');

go(['test', './...'], { env: goEnv({ CGO_ENABLED: '0' }) });
go(['vet', './...'], { env: goEnv({ CGO_ENABLED: '0' }) });
mygo(['vet', '.'], { env: goEnv({ CGO_ENABLED: '0' }) });

if (isMac) {
  go(
    [
      'test',
      '-race',
      './internal/storage',
      './internal/generation',
      './internal/provider',
      './internal/tools',
    ],
    { env: goEnv({ CGO_ENABLED: '1' }) },
  );
}

go(['build', './...'], { env: goEnv({ CGO_ENABLED: '0' }) });

console.log('\nVerification passed.');
