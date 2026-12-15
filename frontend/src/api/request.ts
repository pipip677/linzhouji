// 跨模块公共 HTTP 客户端：统一 baseURL、JWT 注入、错误信封解析。
// 业务模块只调用本文件导出的 request，不直接碰 uni.request。
import { API_V1 } from '@/config'
import type { ApiErrorBody } from '@/types/api'

const TOKEN_KEY = 'linzhouji_token'

// 开发期（H5）token 放 sessionStorage：同一浏览器开多个标签页时各自独立登录，
// 才能在本机模拟「房主 + 其他玩家」。生产环境仍用 localStorage 保持登录态。
const perTabToken = import.meta.env.DEV && typeof window !== 'undefined'

export function getToken(): string {
  if (perTabToken) return window.sessionStorage.getItem(TOKEN_KEY) || ''
  return uni.getStorageSync(TOKEN_KEY) || ''
}

export function setToken(token: string): void {
  if (perTabToken) window.sessionStorage.setItem(TOKEN_KEY, token)
  else uni.setStorageSync(TOKEN_KEY, token)
}

export function clearToken(): void {
  if (perTabToken) window.sessionStorage.removeItem(TOKEN_KEY)
  else uni.removeStorageSync(TOKEN_KEY)
}

// ApiError 保留后端错误码，便于页面按 code 分支处理。
export class ApiError extends Error {
  code: string
  status: number

  constructor(code: string, message: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.code = code
    this.status = status
  }
}

type Method = 'GET' | 'POST' | 'PUT' | 'DELETE'

interface RequestOptions {
  method: Method
  url: string
  data?: AnyObject
  auth?: boolean // 默认 true，登录类显式传 false
}

function request<T>(opts: RequestOptions): Promise<T> {
  const { method, url, data, auth = true } = opts
  const header: Record<string, string> = {
    'Content-Type': 'application/json',
  }
  if (auth) {
    const token = getToken()
    if (token) {
      header.Authorization = `Bearer ${token}`
    }
  }

  return new Promise<T>((resolve, reject) => {
    uni.request({
      url: `${API_V1}${url}`,
      method,
      data,
      header,
      success: (res) => {
        const status = res.statusCode
        if (status >= 200 && status < 300) {
          resolve(res.data as T)
          return
        }
        const body = res.data as ApiErrorBody | undefined
        const code = body?.error?.code ?? 'INTERNAL'
        const message = body?.error?.message ?? `请求失败(${status})`
        if (auth && status === 401) {
          clearToken()
        }
        reject(new ApiError(code, message, status))
      },
      fail: () => {
        reject(new ApiError('NETWORK', '网络异常，请检查连接', 0))
      },
    })
  })
}

export const http = {
  get: <T>(url: string) => request<T>({ method: 'GET', url }),
  post: <T>(url: string, data?: AnyObject) => request<T>({ method: 'POST', url, data }),
  put: <T>(url: string, data?: AnyObject) => request<T>({ method: 'PUT', url, data }),
  del: <T>(url: string) => request<T>({ method: 'DELETE', url }),
  postPublic: <T>(url: string, data?: AnyObject) =>
    request<T>({ method: 'POST', url, data, auth: false }),
}

// uploadFile 的响应是 JSON 字符串，沿用普通请求的鉴权和错误信封。
export function upload<T>(url: string, filePath: string): Promise<T> {
  return new Promise((resolve, reject) => {
    uni.uploadFile({
      url: `${API_V1}${url}`,
      filePath,
      name: 'file',
      header: { Authorization: `Bearer ${getToken()}` },
      success: (res) => {
        if (res.statusCode === 401) clearToken()
        let body: unknown
        try {
          body = JSON.parse(res.data)
        } catch {
          reject(new ApiError('INTERNAL', '上传响应异常，请重试', res.statusCode))
          return
        }
        if (res.statusCode >= 200 && res.statusCode < 300) {
          resolve(body as T)
          return
        }
        const error = (body as ApiErrorBody | null)?.error
        reject(new ApiError(error?.code ?? 'INTERNAL', error?.message ?? '头像上传失败', res.statusCode))
      },
      fail: () => reject(new ApiError('NETWORK', '头像上传失败，请检查连接', 0)),
    })
  })
}
