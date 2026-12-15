import { beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({ put: vi.fn(), postPublic: vi.fn(), upload: vi.fn(), setToken: vi.fn() }))
vi.mock('@/api/request', () => ({ http: { put: mocks.put, postPublic: mocks.postPublic }, upload: mocks.upload, setToken: mocks.setToken }))
import { persistProfile, wxLogin } from './api'

beforeEach(() => vi.clearAllMocks())

describe('微信身份与资料持久化', () => {
  it('临时头像先上传，再用永久 URL 保存昵称头像', async () => {
    mocks.upload.mockResolvedValue({ avatarUrl: 'https://example.com/api/v1/avatars/1.png' })
    mocks.put.mockResolvedValue({ id: 1 })
    await persistProfile('好友', 'wxfile://temp')
    expect(mocks.upload).toHaveBeenCalledWith('/me/avatar', 'wxfile://temp')
    expect(mocks.put).toHaveBeenCalledWith('/me', { nickname: '好友', avatarUrl: 'https://example.com/api/v1/avatars/1.png' })
    expect(mocks.upload.mock.invocationCallOrder[0]).toBeLessThan(mocks.put.mock.invocationCallOrder[0])
  })
  it('上传失败时不把临时路径写入资料接口', async () => {
    mocks.upload.mockRejectedValueOnce(new Error('上传失败'))
    await expect(persistProfile('好友', 'wxfile://temp')).rejects.toThrow('上传失败')
    expect(mocks.put).not.toHaveBeenCalled()
  })
  it('仅修改昵称时省略 avatarUrl，保留服务器原头像', async () => {
    await persistProfile('新昵称')
    expect(mocks.upload).not.toHaveBeenCalled()
    expect(mocks.put).toHaveBeenCalledWith('/me', { nickname: '新昵称' })
  })
  it('微信登录只提交 code 和可选昵称，并保存自家 token', async () => {
    const result = { token: 'server-jwt', user: { id: 1 }, isNewUser: true }
    mocks.postPublic.mockResolvedValue(result)
    expect(await wxLogin({ code: 'wx-code' })).toEqual(result)
    expect(mocks.postPublic).toHaveBeenCalledWith('/auth/wx-login', { code: 'wx-code' })
    expect(mocks.setToken).toHaveBeenCalledWith('server-jwt')
  })
})
