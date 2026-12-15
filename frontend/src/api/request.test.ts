import { beforeEach, describe, expect, it, vi } from 'vitest'

// node 环境没有 uni 运行时，按 uploadFile 的回调契约打桩。
const mocks = vi.hoisted(() => ({
  uploadFile: vi.fn(),
  getStorageSync: vi.fn(),
  setStorageSync: vi.fn(),
  removeStorageSync: vi.fn(),
}))

vi.stubGlobal('uni', {
  uploadFile: mocks.uploadFile,
  getStorageSync: mocks.getStorageSync,
  setStorageSync: mocks.setStorageSync,
  removeStorageSync: mocks.removeStorageSync,
})

import { ApiError, upload } from './request'

beforeEach(() => {
  vi.clearAllMocks()
  mocks.getStorageSync.mockReturnValue('jwt-token')
})

describe('upload 头像上传', () => {
  it('2xx 时解析 JSON 并带上 JWT 与 file 字段名', async () => {
    mocks.uploadFile.mockImplementation((opts: UniApp.UploadFileOption) => {
      expect(opts.url).toContain('/me/avatar')
      expect(opts.name).toBe('file')
      expect(opts.header).toMatchObject({ Authorization: 'Bearer jwt-token' })
      opts.success!({
        statusCode: 200,
        data: JSON.stringify({ avatarUrl: 'https://example.com/a.png' }),
      } as UniApp.UploadFileSuccessCallbackResult)
    })
    await expect(upload('/me/avatar', 'wxfile://tmp/a')).resolves.toEqual({
      avatarUrl: 'https://example.com/a.png',
    })
  })

  it('401 时拒绝并清掉本地 token', async () => {
    mocks.uploadFile.mockImplementation((opts: UniApp.UploadFileOption) => {
      opts.success!({
        statusCode: 401,
        data: JSON.stringify({ error: { code: 'UNAUTHORIZED', message: 'Unauthorized' } }),
      } as UniApp.UploadFileSuccessCallbackResult)
    })
    await expect(upload('/me/avatar', 'wxfile://tmp/a')).rejects.toMatchObject({
      code: 'UNAUTHORIZED',
      status: 401,
    })
    expect(mocks.removeStorageSync).toHaveBeenCalledTimes(1)
  })

  it('真机域名白名单未配置时给出可定位的文案', async () => {
    mocks.uploadFile.mockImplementation((opts: UniApp.UploadFileOption) => {
      opts.fail!({ errMsg: 'uploadFile:fail url not in domain list' } as UniApp.GeneralCallbackResult)
    })
    const err = await upload('/me/avatar', 'wxfile://tmp/a').catch((e) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect((err as ApiError).message).toContain('uploadFile 合法域名')
    expect((err as ApiError).status).toBe(0)
  })

  it('超时与普通断网区分提示', async () => {
    const cases: Array<{ errMsg: string; want: string }> = [
      { errMsg: 'uploadFile:fail timeout', want: '超时' },
      { errMsg: 'uploadFile:fail error', want: '请检查连接' },
    ]
    for (const tc of cases) {
      mocks.uploadFile.mockImplementation((opts: UniApp.UploadFileOption) => {
        opts.fail!({ errMsg: tc.errMsg } as UniApp.GeneralCallbackResult)
      })
      const err = await upload('/me/avatar', 'wxfile://tmp/a').catch((e) => e)
      expect((err as ApiError).message).toContain(tc.want)
    }
  })
})
