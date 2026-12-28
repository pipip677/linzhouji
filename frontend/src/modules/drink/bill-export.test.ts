import { describe, expect, it } from 'vitest'
import type { DrinkRecord, MemberScore } from '@/types/api'
import {
  buildBillExportData,
  buildLedgerTokens,
  formatExportBalance,
  formatExportTime,
} from './bill-export'

const member = (
  userId: number,
  nickname: string,
  clearedBottles: number,
): MemberScore =>
  ({
    userId,
    nickname,
    avatarUrl: '',
    role: 'member',
    balance: 0,
    drunkTotal: 0,
    clearedBottles,
    isGuest: false,
    display: { bottles: 0, units: 0, inDebt: false },
  }) as MemberScore

const record = (
  id: number,
  targetUserId: number,
  delta: number,
  kind: 'score' | 'bottle' = 'score',
  revoked = false,
): DrinkRecord => ({
  id,
  roomCode: 'ABC234',
  targetUserId,
  targetNickname: '',
  delta,
  operatorUserId: 1,
  operatorNickname: '房主',
  remark: '',
  revoked,
  createdAt: id,
  kind,
})

describe('账单导出数据', () => {
  it('带出 2-1-3 酒王台并保留完整未撤销累计账单', () => {
    const data = buildBillExportData({
      title: '周末酒局',
      roomCode: 'ABC234',
      statusText: '进行中',
      bottleSize: 20,
      unitName: '个',
      initialScore: 0,
      members: [member(1, '张三', 2), member(2, '李四', 1)],
      records: [
        record(1, 1, 20),
        record(2, 1, -20, 'bottle'),
        record(3, 1, 5),
        record(4, 2, 20),
        record(5, 2, -20, 'bottle'),
        record(6, 2, 8),
        record(7, 1, -20, 'bottle', true),
      ],
      generatedAt: new Date(2026, 11, 28, 9, 8),
    })
    expect(data.podium.map((slot) => slot.member?.nickname || null)).toEqual([
      '李四',
      '张三',
      null,
    ])
    expect(data.generatedAt).toBe('2026.12.28 09:08')
    const zhang = data.ledgers.find(
      (ledger) => ledger.member.nickname === '张三',
    )
    expect(zhang).toBeDefined()
    expect(buildLedgerTokens(zhang!, 0)).toEqual([
      '20',
      '划1瓶→0',
      '5',
    ])
  })

  it('初始余额作为账单起点且不会单独生成清酒排名', () => {
    const data = buildBillExportData({
      title: '续局',
      roomCode: 'ABC234',
      statusText: '已结束',
      bottleSize: 30,
      unitName: '个',
      initialScore: 10,
      members: [member(1, '张三', 0)],
      records: [],
    })
    expect(data.ledgers[0].entries).toHaveLength(0)
    expect(buildLedgerTokens(data.ledgers[0], data.initialScore)).toEqual([
      '初始 10',
    ])
    expect(data.podium.every((slot) => !slot.member)).toBe(true)
  })

  it('图片里的剩余和欠酒都使用这桌设置的单位', () => {
    const player = member(1, '张三', 0)
    expect(formatExportBalance({ ...player, balance: 23 }, 20, '口')).toBe('1 瓶 3 口')
    expect(formatExportBalance({ ...player, balance: -3 }, 20, '盅')).toBe('欠 3 盅')
  })

  it('时间格式补齐前导零', () => {
    expect(formatExportTime(new Date(2026, 0, 2, 3, 4))).toBe(
      '2026.01.02 03:04',
    )
  })
})
