import { NAMES, SECOND, wordsOf } from './language.ts'
import { RUN_SEED } from './random.ts'
import { checkBuilt, checkFresh } from './server.ts'

export default async function globalSetup() {
  checkBuilt()
  checkFresh()
  // Every worker reads the same seed, so print it once and pass it on.
  process.env.SEED = String(RUN_SEED)
  console.log(`\nSEED=${RUN_SEED}  (run again with SEED=${RUN_SEED} to repeat this run exactly)\nSecond language: ${NAMES[SECOND] ?? SECOND}  (SECOND_LANGUAGE=${SECOND} picks it again)\n`)
  await wordsOf(SECOND)
}
