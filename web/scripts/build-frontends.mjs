import { execFileSync } from 'node:child_process'
import { copyFile, cp, rename } from 'node:fs/promises'
import { fileURLToPath } from 'node:url'

const web = new URL('../', import.meta.url)
const legacy = new URL('../web-legacy/', web)
for (const project of [legacy, web]) {
  execFileSync(process.execPath, [fileURLToPath(new URL('node_modules/nuxt/bin/nuxt.mjs', project)), 'build', '--preset', 'node-listener'], { cwd: project, stdio: 'inherit' })
}
const output = new URL('.output/', web)
await cp(new URL('.output/', legacy), new URL('v1/', output), { recursive: true, verbatimSymlinks: true })
await rename(new URL('server/index.mjs', output), new URL('server/v2.mjs', output))
await copyFile(new URL('scripts/frontend-server.mjs', web), new URL('server/index.mjs', output))
