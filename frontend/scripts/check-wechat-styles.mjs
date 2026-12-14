import { existsSync, readdirSync, readFileSync } from 'node:fs'
import { join, relative, resolve } from 'node:path'
import { spawnSync } from 'node:child_process'

const root = resolve(process.argv[2] || 'dist/build/mp-weixin')
function collect(directory) {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const path = join(directory, entry.name)
    return entry.isDirectory()
      ? collect(path)
      : path.endsWith('.wxss')
        ? [path]
        : []
  })
}
const files = collect(root)
if (!files.length) throw new Error('未生成小程序 WXSS 文件')
// uni 编译通过不代表微信支持全部 CSS 选择器，构建时阻止已知不兼容语法
for (const file of files) {
  const source = readFileSync(file, 'utf8')
  for (const match of source.matchAll(/(?:^|})\s*([^{}]+)\{/g)) {
    if (/(?:^|[\s>+~,])\*/.test(match[1])) {
      throw new Error(
        `微信 WXSS 不支持通配选择器: ${relative(root, file)}: ${match[1]}`,
      )
    }
  }
}
// 外置 style src 可能被当作空 JS 处理，确认公共主题确实进入组件样式
for (const name of ['ui-page', 'ui-sheet']) {
  const file = join(root, 'components/ui', `${name}.wxss`)
  const source = readFileSync(file, 'utf8')
  if (!/--ui-bg\s*:/.test(source) || !/--ui-card-radius\s*:/.test(source)) {
    throw new Error(`公共主题未进入小程序样式: ${relative(root, file)}`)
  }
}
const compiler =
  '/Applications/wechatwebdevtools.app/Contents/Resources/app.asar.unpacked/node_modules/wcc-exec/wcsc'
if (existsSync(compiler)) {
  const result = spawnSync(
    compiler,
    files.map((file) => relative(root, file)),
    { cwd: root, encoding: 'utf8' },
  )
  if (result.error) throw result.error
  if (result.status !== 0)
    throw new Error(result.stderr || result.stdout || '微信原生 WXSS 编译失败')
  console.log(`微信原生 WXSS 编译通过（${files.length} 个文件）`)
} else {
  console.log(
    `WXSS 兼容检查通过（${files.length} 个文件；当前环境未安装微信原生编译器）`,
  )
}
