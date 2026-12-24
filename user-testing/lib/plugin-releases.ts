// A plugin's releases, as folders on this machine. The tests' own server
// (server/cmd/usertesting/releases.go) reads them in place of a repository,
// so a scenario can publish a new release itself.
import { cpSync, mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { HERE } from './server.ts'

/** The small plugin the plugin tests install. */
export const TEST_PLUGIN = join(HERE, 'plugins/grant-tracking')

export interface ReleasedField { apiName: string; label: string; type: string }

export class PluginReleases {
  constructor(readonly folder: string) {
    rmSync(folder, { recursive: true, force: true })
    mkdirSync(folder, { recursive: true })
  }

  /** Publishes the test plugin, with extra fields on its grants. */
  publish(tag: string, fields: ReleasedField[]) {
    const release = join(this.folder, tag)
    cpSync(TEST_PLUGIN, release, { recursive: true })
    const change = (file: string, work: (content: any) => void) => {
      const content = JSON.parse(readFileSync(join(release, file), 'utf8'))
      work(content)
      writeFileSync(join(release, file), JSON.stringify(content))
    }
    change('mission-flow-plugin.json', (manifest) => { manifest.version = tag.slice(1) })
    change('objects/grant.json', (grant) => { grant.fields.push(...fields) })
  }
}
