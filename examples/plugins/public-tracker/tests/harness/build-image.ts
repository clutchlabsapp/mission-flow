// Runs once before the tests: builds a MissionFlow image with this plugin in
// it. Docker keeps the slow layers, so only the first run takes minutes.
import { execFileSync } from 'node:child_process'
import { join } from 'node:path'
import { PLUGIN_FOLDER, TEST_IMAGE } from './plugin.ts'

/** The MissionFlow to test with. */
const MF_IMAGE = process.env.MF_IMAGE ?? 'clutchlabsapp/mission-flow:prerelease'

/** The commit an image was built from, which it prints with its version:
 *  2026.12.21 (abc1234). */
function commitOf(image: string): string {
  const said = execFileSync('docker', ['run', '--rm', image, 'version'], { encoding: 'utf8' })
  const commit = /\(([0-9a-f]{7,40})\)\s*$/.exec(said)?.[1]
  if (!commit) throw new Error(`${image} doesn't say which commit it was built from, so its test tool can't be found. Set MF_COMMIT to a commit of github.com/clutchlabsapp/mission-flow.`)
  return commit
}

export default function buildImage() {
  const commit = process.env.MF_COMMIT ?? commitOf(MF_IMAGE)
  console.log(`Testing with ${MF_IMAGE} (${commit}). The first run downloads and builds what it needs, which takes a few minutes.`)
  execFileSync('docker', [
    'build', '--quiet', '--tag', TEST_IMAGE,
    '--build-arg', `MF_IMAGE=${MF_IMAGE}`, '--build-arg', `MF_COMMIT=${commit}`,
    '--file', join(import.meta.dirname, 'Dockerfile'), PLUGIN_FOLDER,
  ], { stdio: ['ignore', 'ignore', 'inherit'] })
}
