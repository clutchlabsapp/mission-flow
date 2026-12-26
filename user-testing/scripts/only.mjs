#!/usr/bin/env node
// Runs only the features or scenarios you name, instead of the whole suite.
//
//   npm run only -- import-households                 one feature, on desktop
//   npm run only -- food-bank/recycle-bin first-visit two features
//   npm run only -- arts-center --grep "refund"       scenarios whose name has "refund"
//   npm run only -- stage-two --phone --language      also on a phone, and in the second language
//   npm run only -- stage-two --fresh                 build the model's setup again first
//   npm run only -- --list                            the features there are
//
// A name is a feature's file name (with or without .feature), a model and a
// file name, or a model on its own for all of that model's processes. Each
// model's setup is reused from its last snapshot when nothing it's made of
// has changed (REUSE_SETUP=1, see lib/reuse.ts), which is most of the time
// saved. Anything after `--` goes to Playwright as it is.
import { spawnSync } from 'node:child_process'
import { readdirSync } from 'node:fs'
import { basename, dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const HERE = join(dirname(fileURLToPath(import.meta.url)), '..')
const TESTS = join(HERE, 'tests')
const MODELS = ['arts-center', 'food-bank', 'youth-mentoring']
/** Run by their own projects, not as processes. */
const SPECIAL = new Set(['setup', 'generate'])

export function features() {
  return MODELS.flatMap((model) => readdirSync(join(TESTS, model))
    .filter((name) => name.endsWith('.feature'))
    .map((name) => ({ model, name: basename(name, '.feature') })))
}

/** The features a word names, or an error saying why it names none. */
export function pick(word, all = features()) {
  const bare = word.replace(/\.feature$/, '').replace(/^tests\//, '')
  if (MODELS.includes(bare)) return all.filter((one) => one.model === bare && !SPECIAL.has(one.name))
  const [model, name] = bare.includes('/') ? bare.split('/') : [undefined, bare]
  const found = all.filter((one) => one.name === name && (!model || one.model === model))
  if (found.length) return found
  const near = all.filter((one) => one.name.includes(name)).map((one) => `${one.model}/${one.name}`)
  throw new Error(`No feature is called "${word}".${near.length ? ` Did you mean ${near.join(', ')}?` : ' Run with --list to see them.'}`)
}

/** Playwright's arguments for what was asked. */
export function plan(args, all = features()) {
  const passThrough = args.includes('--') ? args.slice(args.indexOf('--') + 1) : []
  const ours = args.includes('--') ? args.slice(0, args.indexOf('--')) : args
  const flags = { phone: false, language: false, fresh: false, list: false, grep: '' }
  const words = []
  for (let i = 0; i < ours.length; i++) {
    const arg = ours[i]
    if (arg === '--phone') flags.phone = true
    else if (arg === '--language') flags.language = true
    else if (arg === '--fresh') flags.fresh = true
    else if (arg === '--list') flags.list = true
    else if (arg === '--grep' || arg === '-g') flags.grep = ours[++i] ?? ''
    else if (arg.startsWith('--')) throw new Error(`${arg} isn't an option here. Put Playwright's own options after --`)
    else words.push(arg)
  }
  if (flags.list) return { list: all.map((one) => `${one.model}/${one.name}`) }
  if (!words.length) throw new Error('Name at least one feature or model, such as: npm run only -- import-households')
  const chosen = words.flatMap((word) => pick(word, all))
  const special = chosen.find((one) => SPECIAL.has(one.name))
  if (special) throw new Error(`${special.model}/${special.name} runs on its own: use npx playwright test --project ${special.model}:${special.name === 'setup' ? 'setup' : 'generate'}`)
  const models = [...new Set(chosen.map((one) => one.model))]
  const projects = models.flatMap((model) => [model, ...(flags.phone ? [`${model}:phone`] : []), ...(flags.language ? [`${model}:language`] : [])])
  // Playwright reads each file argument as a pattern for the generated spec's path.
  const files = [...new Set(chosen.map((one) => `${one.model}/${one.name}.feature`))]
  return {
    args: ['playwright', 'test', ...files, ...projects.flatMap((p) => ['--project', p]), ...(flags.grep ? ['--grep', flags.grep] : []), ...passThrough],
    env: flags.fresh ? {} : { REUSE_SETUP: '1' },
  }
}

function main() {
  let what
  try {
    what = plan(process.argv.slice(2))
  } catch (error) {
    console.error(error.message)
    process.exit(2)
  }
  if (what.list) {
    console.log(what.list.join('\n'))
    return
  }
  const run = (args, env = {}) => spawnSync('npx', args, { cwd: HERE, stdio: 'inherit', env: { ...process.env, ...env } }).status ?? 1
  const made = run(['bddgen'])
  if (made !== 0) process.exit(made)
  console.log(`npx ${what.args.join(' ')}${what.env.REUSE_SETUP ? '  (reusing setup when it is current)' : ''}`)
  process.exit(run(what.args, what.env))
}

if (process.argv[1] === fileURLToPath(import.meta.url)) main()
