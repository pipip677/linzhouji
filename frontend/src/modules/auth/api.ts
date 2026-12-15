// 认证模块：微信登录与开发期临时登录，token 由公共 request 持久化。
import { http, setToken, upload } from '@/api/request'
import type { LoginResult, User } from '@/types/api'

interface WxLoginPayload {
  code: string
  nickname?: string
}

// 小程序端：wx.login 拿 code 后换自家 JWT。
export async function wxLogin(payload: WxLoginPayload): Promise<LoginResult> {
  const res = await http.postPublic<LoginResult>('/auth/wx-login', payload)
  setToken(res.token)
  return res
}

// 开发/测试期免微信登录（后端 LINZHOUJI_DEV_LOGIN=1 时可用）。
export async function devLogin(nickname: string): Promise<LoginResult> {
  const res = await http.postPublic<LoginResult>('/auth/dev-login', { nickname })
  setToken(res.token)
  return res
}

export function fetchMe(): Promise<User> {
  return http.get<User>('/me')
}

export async function persistProfile(nickname: string, avatarPath?: string): Promise<User> {
  let avatarUrl: string | undefined
  if (avatarPath) {
    const uploaded = await upload<{ avatarUrl: string }>('/me/avatar', avatarPath)
    avatarUrl = uploaded.avatarUrl
    if (!avatarUrl || !/^https?:\/\//.test(avatarUrl)) {
      throw new Error('头像上传响应异常，请重试')
    }
  }
  return http.put<User>('/me', {
    nickname,
    ...(avatarUrl ? { avatarUrl } : {}),
  })
}
