import { describe, expect, it, vi } from 'vitest'
import type { DrinkRecord, MemberScore } from '@/types/api'
import { buildLedger } from './ledger'
vi.mock('@/api/request', () => ({ http: { get: vi.fn() } }))
import { http } from '@/api/request'
import { listAllRecords } from './api'
const member = { userId: 1 } as MemberScore
const record = (
  id: number,
  delta: number,
  kind: 'score' | 'bottle' = 'score',
  revoked = false,
) => ({ id, delta, kind, revoked, targetUserId: 1 }) as DrinkRecord

describe('累计总账单', () => {
  it('按时间累加，划瓶保留分隔位置后接着累计', () => {
    const records = [
      record(5, 3),
      record(4, -20, 'bottle'),
      record(3, 8),
      record(2, 8),
      record(1, 8),
    ]
    const [ledger] = buildLedger([member], records, 0)
    expect(ledger.entries.map((entry) => entry.balance)).toEqual([
      8, 16, 24, 4, 7,
    ])
    expect(ledger.entries[3].kind).toBe('bottle')
    expect(records[0].id).toBe(5)
  })
  it('初始分只加一次，成员之间独立累计，撤销划瓶后横线也消失', () => {
    const second = { userId: 2 } as MemberScore
    const records = [
      record(1, 8),
      record(2, -20, 'bottle', true),
      { ...record(3, 5), targetUserId: 2 },
      record(4, -3),
    ]
    const ledgers = buildLedger([member, second], records, 10)
    expect(ledgers[0].entries.map((entry) => entry.balance)).toEqual([18, 15])
    expect(ledgers[0].entries.every((entry) => entry.kind === 'score')).toBe(
      true,
    )
    expect(ledgers[1].entries[0].balance).toBe(15)
  })
  it('支持欠账、普通负数与旧流水，不将普通冲减误标为划瓶', () => {
    const legacy = {
      ...record(1, -3),
      kind: undefined,
    } as unknown as DrinkRecord
    const [ledger] = buildLedger(
      [member],
      [legacy, record(2, -20, 'bottle')],
      0,
    )
    expect(ledger.entries.map((entry) => [entry.balance, entry.kind])).toEqual([
      [-3, 'score'],
      [-23, 'bottle'],
    ])
  })
})

describe('完整历史分页', () => {
  it('超过一页时拉取全部流水，不能只计算最近一页', async () => {
    vi.mocked(http.get)
      .mockResolvedValueOnce({
        records: Array.from({ length: 100 }, (_, index) =>
          record(101 - index, 1),
        ),
        nextCursor: 2,
      })
      .mockResolvedValueOnce({ records: [record(1, 8)], nextCursor: 0 })
    const records = await listAllRecords('ABC234')
    expect(records).toHaveLength(101)
    expect(http.get).toHaveBeenLastCalledWith(
      '/rooms/ABC234/drink/records?cursor=2&limit=100',
    )
    const [ledger] = buildLedger([member], records, 0)
    expect(ledger.entries[100].balance).toBe(108)
  })
  it('分页接口失败时拒绝展示不完整总账', async () => {
    vi.mocked(http.get)
      .mockResolvedValueOnce({ records: [record(2, 3)], nextCursor: 2 })
      .mockRejectedValueOnce(new Error('网络异常'))
    await expect(listAllRecords('ABC234')).rejects.toThrow('网络异常')
  })
})
