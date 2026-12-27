// Whether a model's saved setup can stand in for running its setup again.
//
// Setup builds a model through the screens and takes several minutes, so a
// run of one or two scenarios spends most of its time there. With
// REUSE_SETUP=1 a run starts from the snapshot the last setup saved, as long
// as nothing that made it has changed since: the app, the setup feature, the
// model's own files, and the steps and helpers the setup runs (madeFrom).
// Anything newer and the setup runs again, as it does without REUSE_SETUP,
// and the run says which file it was.
import { existsSync, readdirSync, statSync } from 'node:fs'
import { join, relative } from 'node:path'
import { APP, HERE, SNAPSHOTS } from './server.ts'

export const REUSE = process.env.REUSE_SETUP === '1'

export const snapshotFile = (model: string) => join(SNAPSHOTS, `${model}-setup.sqlite`)

/** The most recently changed file among these, folders searched all the
 *  way down, and when it changed. */
export function newest(paths: string[]): { path: string; at: number } {
  let latest = { path: '', at: 0 }
  const visit = (path: string) => {
    if (!existsSync(path)) return
    const stat = statSync(path)
    if (stat.isDirectory()) {
      for (const name of readdirSync(path)) visit(join(path, name))
    } else if (stat.mtimeMs > latest.at) {
      latest = { path, at: stat.mtimeMs }
    }
  }
  paths.forEach(visit)
  return latest
}

/** What a model's setup snapshot is made from. The setup's sentences are
 *  in the shared setup steps, the sign-in steps and the model's own steps
 *  file, so a new or changed step for some other feature leaves the
 *  snapshot current. A change to another step file that a setup uses needs
 *  --fresh. */
export const madeFrom = (model: string) => [
  APP,
  join(HERE, 'tests', model, 'setup.feature'),
  join(HERE, 'models', model),
  ...['setup.ts', 'session.ts', `${model}.ts`].map((file) => join(HERE, 'tests', 'steps', file)),
  join(HERE, 'lib'),
]

/** Why the snapshot can't be reused, or '' when it can. */
export function staleBecause(model: string, from = madeFrom(model), snapshot = snapshotFile(model)): string {
  if (!existsSync(snapshot)) return 'no setup has been saved yet'
  const changed = newest(from)
  return changed.at > statSync(snapshot).mtimeMs ? `${relative(HERE, changed.path)} changed after it was saved` : ''
}
