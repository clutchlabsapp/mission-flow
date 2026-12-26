// The plugin under test, read from its own manifest.
import { readFileSync } from 'node:fs'
import { join, resolve } from 'node:path'

export const PLUGIN_FOLDER = resolve(import.meta.dirname, '../..')
const manifest = JSON.parse(readFileSync(join(PLUGIN_FOLDER, 'mission-flow-plugin.json'), 'utf8'))

export const PLUGIN: { id: string; name: string } = { id: manifest.id, name: manifest.name }
export const TEST_IMAGE = `mission-flow-plugin-test:${PLUGIN.id}`

/** The administrator in the test image (see Dockerfile). */
export const ADMIN = { email: 'admin@example.org', password: 'Testing-only-1!' }
