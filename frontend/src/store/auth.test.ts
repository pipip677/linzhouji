import { beforeEach, describe, expect, it, vi } from 'vitest'
const mocks = vi.hoisted(() => ({
  getToken: vi.fn(),
  fetchMe: vi.fn(),
  devLogin: vi.fn(),
  wxLogin: vi.fn(),
}))
vi.mock('@/api/request', () => ({ getToken: mocks.getToken }))
vi.mock('@/modules/auth/api', () => ({
  fetchMe: mocks.fetchMe,
  devLogin: mocks.devLogin,
  wxLogin: mocks.wxLogin,
}))
beforeEach(() => {
  vi.resetModules()
  vi.clearAllMocks()
  mocks.getToken.mockReturnValue('existing-token')
})
describe('恢复历史房间的登录身份', () => {
  it('已有 token 时确保恢复原用户，不创建新临时账号', async () => {
    const user = { id: 42, nickname: '原用户', avatarUrl: '', createdAt: 1 }
    mocks.fetchMe.mockResolvedValue(user)
    const { useAuth } = await import('./auth')
    const auth = useAuth()
    expect((await auth.ensureLogin()).id).toBe(42)
    expect(mocks.devLogin).not.toHaveBeenCalled()
    expect(mocks.wxLogin).not.toHaveBeenCalled()
  })
  it('启动恢复与多个页面并发登录共用一次身份查询', async () => {
    let resolve!: (value: unknown) => void
    mocks.fetchMe.mockReturnValue(
      new Promise((r) => {
        resolve = r
      }),
    )
    const { useAuth } = await import('./auth')
    const auth = useAuth()
    const initialization = auth.init()
    const first = auth.ensureLogin()
    const second = auth.ensureLogin()
    resolve({ id: 7, nickname: '房主', avatarUrl: '', createdAt: 1 })
    await initialization
    expect((await first).id).toBe(7)
    expect((await second).id).toBe(7)
    expect(mocks.fetchMe).toHaveBeenCalledTimes(1)
    expect(mocks.devLogin).not.toHaveBeenCalled()
  })
  it('网络失败但原 token 仍存在时不静默切换为新身份', async () => {
    mocks.fetchMe.mockRejectedValue(new Error('网络失败'))
    const { useAuth } = await import('./auth')
    await expect(useAuth().ensureLogin()).rejects.toThrow('网络失败')
    expect(mocks.devLogin).not.toHaveBeenCalled()
  })
})
