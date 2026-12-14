import { describe, expect, it, vi } from 'vitest'
import { matchesRoomStatus } from './history'
vi.mock('@/api/request', () => ({ http: { get: vi.fn() } }))
import { http } from '@/api/request'
import { listAllMyRooms } from './api'
describe('房间状态筛选', () => {
  it('进行中只包含活动房间，已结束包含关房与已结算', () => {
    expect(
      ['active', 'closed', 'waiting', 'playing', 'settled', 'ended'].filter(
        (status) => matchesRoomStatus(status, 'active'),
      ),
    ).toEqual(['active', 'waiting', 'playing'])
    expect(
      ['active', 'closed', 'waiting', 'playing', 'settled', 'ended'].filter(
        (status) => matchesRoomStatus(status, 'closed'),
      ),
    ).toEqual(['closed', 'settled', 'ended'])
  })
  it('全部筛选保留历史账单入口', () => {
    expect(matchesRoomStatus('closed', 'all')).toBe(true)
    expect(matchesRoomStatus('active', 'all')).toBe(true)
  })
})

describe('完整历史房间', () => {
  it('超过100间继续加载旧房间，不丢失旧账单入口', async () => {
    vi.mocked(http.get)
      .mockResolvedValueOnce({
        rooms: Array.from({ length: 100 }, (_, i) => ({ code: `ROOM${i}` })),
        nextCursor: 2,
      })
      .mockResolvedValueOnce({ rooms: [{ code: 'OLDEST' }], nextCursor: 0 })
    const rooms = await listAllMyRooms()
    expect(rooms).toHaveLength(101)
    expect(rooms[100].code).toBe('OLDEST')
    expect(http.get).toHaveBeenLastCalledWith(
      '/me/rooms?status=&cursor=2&limit=100',
    )
  })
})
