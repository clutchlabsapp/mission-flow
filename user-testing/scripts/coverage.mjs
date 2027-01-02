// How much of MissionFlow the user tests run: the Go server and the web app.
//
//   npm run coverage                       # build, run every test, report
//   npm run coverage -- --report           # report on the last run again
//   npm run coverage -- --only rebrand     # build and report on some features (as npm run only)
//
// The server is built with Go's coverage counters and writes them to
// coverage/go as it stops. The web app is built with its source maps inside,
// and each browser page's counts go to coverage/js (lib/coverage.ts). The
// report lists both totals and writes coverage/js-report and coverage/go.txt.
import { execFileSync, spawnSync } from 'node:child_process'
import { existsSync, mkdirSync, readFileSync, readdirSync, rmSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { CoverageReport } from 'monocart-coverage-reports'

const here = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const root = resolve(here, '..')
const out = join(here, 'coverage')
const bin = join(out, 'bin')
const web = join(out, 'web')
const goCounts = join(out, 'go')
const jsCounts = join(out, 'js')
const run = (cmd, args, cwd, env = {}) => execFileSync(cmd, args, { cwd, stdio: 'inherit', env: { ...process.env, ...env } })

const args = process.argv.slice(2)
const reportOnly = args.includes('--report')
const only = args.indexOf('--only')

if (!reportOnly) {
  rmSync(out, { recursive: true, force: true })
  mkdirSync(bin, { recursive: true })
  mkdirSync(goCounts, { recursive: true })
  // The server embeds the web app, but the test server is pointed at this
  // build instead (MF_WEB_ROOT), so the embedded copy needn't be rebuilt.
  run('go', ['build', '-cover', '-coverpkg=./...', '-o', join(bin, 'mission-flow'), '.'], join(root, 'server'), { CGO_ENABLED: '0' })
  run('go', ['build', '-cover', '-coverpkg=./...', '-o', join(bin, 'user-testing'), './cmd/usertesting'], join(root, 'server'))
  run('npx', ['vite', 'build', '--sourcemap', 'inline', '--outDir', web, '--emptyOutDir'], join(root, 'web'))
  run('npx', ['vite', 'build', '-c', 'vite.embed.config.ts', '--sourcemap', 'inline', '--outDir', join(web, 'embed'), '--emptyOutDir'], join(root, 'web'))
  const env = {
    ...process.env, GOCOVERDIR: goCounts, JS_COVERAGE: jsCounts, MF_WEB_ROOT: web,
    MF_BIN: join(bin, 'mission-flow'), MF_TESTING_BIN: join(bin, 'user-testing'),
  }
  const tests = only >= 0 ? ['scripts/only.mjs', ...args.slice(only + 1)] : null
  const result = tests
    ? spawnSync('node', tests, { cwd: here, stdio: 'inherit', env })
    : spawnSync('npm', ['test'], { cwd: here, stdio: 'inherit', env })
  if (result.status) console.log(`\nSome tests failed (exit ${result.status}); the report counts what ran.\n`)
}

// Go: every server process's counts, merged, as a total per package.
const profile = join(out, 'go.out')
run('go', ['tool', 'covdata', 'textfmt', `-i=${goCounts}`, `-o=${profile}`], join(root, 'server'))
const perFunction = execFileSync('go', ['tool', 'cover', `-func=${profile}`], { cwd: join(root, 'server'), encoding: 'utf8', maxBuffer: 1 << 28 })
const goTotal = perFunction.trim().split('\n').pop().split(/\s+/).pop()

// The web app: each page's counts, mapped to web/src.
const report = new CoverageReport({
  name: 'MissionFlow web app, run by the user tests',
  outputDir: join(out, 'js-report'),
  reports: ['json-summary', 'html', 'console-summary'],
  sourceFilter: (path) => path.includes('src/') && !path.includes('node_modules'),
  // Files no page loaded count too, as not run at all.
  all: { dir: [join(root, 'web', 'src')], filter: (path) => /\.(ts|vue)$/.test(path) && !/\.(test|d)\.ts$/.test(path) },
  logging: 'error',
})
for (const file of existsSync(jsCounts) ? readdirSync(jsCounts) : []) {
  await report.add(JSON.parse(readFileSync(join(jsCounts, file), 'utf8')))
}
const js = await report.generate()

console.log(`\nGo server, statements run by the user tests: ${goTotal}`)
// Lines, not statements: only lines count the files no page loaded.
console.log(`Web app, lines run by the user tests: ${js?.summary?.lines?.pct ?? '?'}%`)
console.log(`Details: ${join(out, 'go.out')} (go tool cover -html), ${join(out, 'js-report', 'index.html')}`)
