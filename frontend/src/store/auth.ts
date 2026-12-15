// 平台级登录状态。用 Vue3 reactive 的轻量 composable，
// 不引入额外状态库；token 持久化在公共 request 的 storage 里。
import { computed, reactive } from 'vue'
import { devLogin, fetchMe, persistProfile, wxLogin } from '@/modules/auth/api'
import { getToken } from '@/api/request'
import type { LoginResult, User } from '@/types/api'

const state = reactive<{
  user: User | null
  loading: boolean
  initialized: boolean
}>({
  user: null,
  loading: false,
  initialized: false,
})

// 平台差异用条件编译裁剪，单次赋值保证 vue-tsc 类型检查通过
// （条件编译注释在 TS 看来是普通注释，不能出现重复声明）。
async function doLogin(nickname: string): Promise<LoginResult> {
  let result: LoginResult
  // #ifdef MP-WEIXIN
  const { code } = await uni.login({ provider: 'weixin' })
  if (!code) throw new Error('未取得微信登录凭证，请重试')
  result = await wxLogin({ code, nickname })
  // #endif
  // #ifndef MP-WEIXIN
  result = await devLogin(nickname)
  // #endif
  return result
}

let initialization: Promise<void> | null = null
let loginPromise: Promise<User> | null = null

export function useAuth() {
  const isLoggedIn = computed(() => !!state.user || !!getToken())

  // 启动时若本地有 token，回查用户信息。
  async function init(): Promise<void> {
    if (initialization) return initialization
    if (state.initialized) return
    state.initialized = true
    initialization = (async () => {
      if (!getToken()) return
      try {
        state.user = await fetchMe()
      } catch {
        state.user = null
      }
    })()
    try {
      await initialization
    } finally {
      initialization = null
    }
  }

  // 优先恢复现有身份，并发页面共享一次登录，避免历史归属发生变化
  async function ensureLogin(nickname = ''): Promise<User> {
    await init()
    if (state.user && getToken()) return state.user
    if (loginPromise) return loginPromise
    loginPromise = (async () => {
      state.loading = true
      try {
        if (getToken()) state.user = await fetchMe()
        else state.user = (await doLogin(nickname)).user
        return state.user
      } finally {
        state.loading = false
      }
    })()
    try {
      return await loginPromise
    } finally {
      loginPromise = null
    }
  }

  async function updateProfile(nickname: string, avatarPath?: string): Promise<User> {
    await ensureLogin()
    // 仅在服务器保存成功后更新本地资料，上传失败时保留原头像昵称。
    const user = await persistProfile(nickname, avatarPath)
    state.user = user
    return user
  }

  return {
    state,
    isLoggedIn,
    init,
    ensureLogin,
    updateProfile,
  }
}
