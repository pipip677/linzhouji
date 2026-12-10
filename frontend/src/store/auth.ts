// 平台级登录状态。用 Vue3 reactive 的轻量 composable，
// 不引入额外状态库；token 持久化在公共 request 的 storage 里。
import { computed, reactive } from 'vue'
import { devLogin, fetchMe, wxLogin } from '@/modules/auth/api'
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
  result = await wxLogin({ code, nickname })
  // #endif
  // #ifndef MP-WEIXIN
  result = await devLogin(nickname)
  // #endif
  return result
}

export function useAuth() {
  const isLoggedIn = computed(() => !!getToken())

  // 启动时若本地有 token，回查用户信息。
  async function init(): Promise<void> {
    if (state.initialized) return
    state.initialized = true
    if (!getToken()) return
    try {
      state.user = await fetchMe()
    } catch {
      state.user = null
    }
  }

  // 小程序走 wx.login；H5/开发期降级 devLogin。
  async function ensureLogin(nickname = '酒友'): Promise<User> {
    if (state.user) return state.user
    state.loading = true
    try {
      const res = await doLogin(nickname)
      state.user = res.user
      return res.user
    } finally {
      state.loading = false
    }
  }

  return {
    state,
    isLoggedIn,
    init,
    ensureLogin,
  }
}
