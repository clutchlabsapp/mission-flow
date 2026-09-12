import { compile } from 'vega-lite'
import { specs } from './charts/specs.mjs'

const MODULE_ID = 'virtual:vega-specs'

/**
 * Compiles the Vega-Lite specs to Vega at build time and serves them as a
 * module. Vega-Lite is a build tool here, like the TypeScript compiler: the
 * browser gets its output, never the compiler itself (~80 KB gzipped saved).
 */
export function vegaSpecs() {
  return {
    name: 'mission-flow-vega-specs',
    resolveId(id) {
      return id === MODULE_ID ? `\0${MODULE_ID}` : null
    },
    load(id) {
      if (id !== `\0${MODULE_ID}`) return null
      const compiled = Object.fromEntries(
        Object.entries(specs).map(([kind, spec]) => [kind, compile(spec).spec]),
      )
      return `export default ${JSON.stringify(compiled)}`
    },
  }
}
