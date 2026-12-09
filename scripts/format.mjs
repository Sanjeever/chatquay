import { formatProblems, goFiles, run } from './lib.mjs';

if (process.argv.includes('--check')) {
  const problems = formatProblems();
  if (problems.length) {
    console.error('Unformatted Go files:');
    for (const file of problems) console.error(`  ${file}`);
    process.exit(1);
  }
  console.log('gofmt: clean');
} else {
  const files = goFiles();
  if (files.length) run('gofmt', ['-w', ...files]);
}
