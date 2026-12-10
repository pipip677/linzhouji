// 逻辑测试运行器：esbuild 打包 mock 与云函数（别名 @ → src），注入内存 uniCloud 后跑断言
import { createRequire } from 'node:module'
import { resolve } from 'node:path'
import { spawnSync } from 'node:child_process'

const require = createRequire(import.meta.url)
function loadEsbuild() {
  try {
    return require('esbuild')
  } catch (e) {
    // pnpm 布局下从 .pnpm 目录兜底
    return require(resolve('node_modules/.pnpm/node_modules/esbuild'))
  }
}
const esbuild = loadEsbuild()

// mock（H5 本地实时服务）
esbuild.buildSync({
  entryPoints: ['src/api/mock.js'],
  bundle: true,
  format: 'esm',
  alias: { '@': './src' },
  outfile: '.tmp/mock-bundle.mjs',
  logLevel: 'warning',
})

// uniCloud 云函数（保持 CJS 形态，测试注入内存数据库后 require）
esbuild.buildSync({
  entryPoints: ['uniCloud-tcb/cloudfunctions/room/index.js'],
  bundle: true,
  format: 'cjs',
  platform: 'node',
  outfile: '.tmp/mj-room-cloud.cjs',
  logLevel: 'warning',
})

const node = process.execPath
let fail = 0
for (const file of ['tests/mock-flow.mjs', 'tests/cloud-flow.mjs']) {
  const r = spawnSync(node, [file], { stdio: 'inherit' })
  if (r.status !== 0) fail++
}
process.exit(fail ? 1 : 0)