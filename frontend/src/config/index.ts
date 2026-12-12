// 运行环境配置。Vite 以 VITE_ 前缀注入 import.meta.env。
// 开发默认指向 mingli.bond 测试环境；本地联调可改 .env.development。

const fallback = 'https://mingli.bond/linzhouji'

export const API_BASE_URL: string =
  (import.meta.env.VITE_API_BASE_URL as string | undefined) ?? fallback

export const API_V1 = `${API_BASE_URL}/api/v1`
export const PUBLIC_WEB_BASE_URL: string =
  (import.meta.env.VITE_PUBLIC_WEB_URL as string | undefined) ?? API_BASE_URL
export const WS_BASE_URL: string =
  (import.meta.env.VITE_WS_BASE_URL as string | undefined) ??
  API_BASE_URL.replace(/^http/, 'ws')
