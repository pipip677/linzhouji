import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vitest/config'

// vitest 专用配置：不加载 @dcloudio/vite-plugin-uni（它依赖小程序构建环境）。
// 领域纯函数测试不碰 uni 运行时，只需要 @ 路径别名。
// 业务构建仍走 vite.config.ts 的 uni 插件，两者互不干扰。
export default defineConfig({
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  test: {
    environment: 'node',
    include: ['src/**/*.test.ts'],
  },
})
