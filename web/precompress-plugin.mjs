import { readFile, writeFile } from 'node:fs/promises'
import { brotliCompress, gzip, constants } from 'node:zlib'
import { promisify } from 'node:util'

const brotli = promisify(brotliCompress)
const gz = promisify(gzip)

/** Types that compress. Images and fonts are already compressed. */
const COMPRESSIBLE = /\.(js|mjs|css|html|json|svg|map|txt|webmanifest)$/

/**
 * Below about a kilobyte the framing overhead cancels the saving out, and a
 * tiny file is one packet either way.
 */
const MINIMUM_BYTES = 1024

/**
 * Writes `.br` and `.gz` beside every compressible build output, so the server
 * hands over a pre-compressed file rather than compressing on each request.
 *
 * Both formats, deliberately. Brotli compresses better, but Chrome and Firefox
 * only offer `br` over HTTPS — on a plain-HTTP install they ask for gzip alone,
 * and that is exactly the single-binary deployment this serving path exists
 * for. Shipping one format would leave it uncompressed.
 *
 * Doing it here rather than per request also buys the highest compression
 * levels for free: quality 11 costs seconds per build and nothing per request.
 */
export function precompress() {
  return {
    name: 'mission-flow-precompress',
    apply: 'build',
    async writeBundle(options, bundle) {
      const dir = options.dir
      const saved = []

      for (const name of Object.keys(bundle)) {
        if (!COMPRESSIBLE.test(name)) continue
        const path = `${dir}/${name}`
        const source = await readFile(path)
        if (source.length < MINIMUM_BYTES) continue

        const [br, gzipped] = await Promise.all([
          brotli(source, {
            params: {
              [constants.BROTLI_PARAM_QUALITY]: constants.BROTLI_MAX_QUALITY,
              [constants.BROTLI_PARAM_SIZE_HINT]: source.length,
            },
          }),
          gz(source, { level: constants.Z_BEST_COMPRESSION }),
        ])

        // A format that came out bigger is not written, so the server never
        // has the chance to serve a worse encoding than the original.
        if (br.length < source.length) await writeFile(`${path}.br`, br)
        if (gzipped.length < source.length) await writeFile(`${path}.gz`, gzipped)
        saved.push({ name, raw: source.length, br: br.length, gz: gzipped.length })
      }

      const total = saved.reduce((sum, f) => sum + f.raw, 0)
      const brTotal = saved.reduce((sum, f) => sum + f.br, 0)
      const gzTotal = saved.reduce((sum, f) => sum + f.gz, 0)
      if (total) {
        const kb = (bytes) => `${(bytes / 1024).toFixed(0)} kB`
        console.log(
          `precompressed ${saved.length} files: ${kb(total)} → ${kb(brTotal)} brotli, ${kb(gzTotal)} gzip`,
        )
      }
    },
  }
}
