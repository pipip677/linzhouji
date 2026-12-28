// 领域纯函数测试，规则对齐后端 drink/domain_test.go。
// 用 vitest 风格断言；前端测试运行器在后续 CI 分支接入，当前保证逻辑可独立审查。
import { describe, expect, it } from 'vitest'
import {
  buildPodiumSlots,
  formatBalance,
  formatBottleUnits,
  formatUnitsText,
} from './domain'
import type { MemberScore } from '@/types/api'

describe('formatBottleUnits', () => {
  it('正数换算', () => {
    expect(formatBottleUnits(23, 20)).toEqual({ bottles: 1, units: 3, inDebt: false })
    expect(formatBottleUnits(40, 20)).toEqual({ bottles: 2, units: 0, inDebt: false })
  })

  it('欠账换算存绝对值并标记', () => {
    expect(formatBottleUnits(-23, 20)).toEqual({ bottles: 1, units: 3, inDebt: true })
    expect(formatBottleUnits(-5, 20)).toEqual({ bottles: 0, units: 5, inDebt: true })
  })

  it('非法换算率抛错', () => {
    expect(() => formatBottleUnits(10, 0)).toThrow()
  })
})

describe('formatUnitsText / formatBalance', () => {
  it('文案', () => {
    expect(formatUnitsText(23, 20)).toBe('1 瓶 3 个')
    expect(formatUnitsText(40, 20)).toBe('2 瓶')
    expect(formatBalance(-23, 20)).toBe('欠 1 瓶 3 个')
    expect(formatBalance(0, 20)).toBe('0 个')
  })
})

describe('buildPodiumSlots', () => {
  const member = (
    userId: number,
    nickname: string,
    clearedBottles: number,
  ) =>
    ({
      userId,
      nickname,
      clearedBottles,
    }) as MemberScore

  it('按划瓶数排名并固定输出 2-1-3 槽位', () => {
    const slots = buildPodiumSlots([
      member(1, '第三', 1),
      member(2, '第一', 4),
      member(3, '第二', 2),
      member(4, '第四', 0),
    ])
    expect(slots.map((slot) => [slot.rank, slot.member?.nickname])).toEqual([
      [2, '第二'],
      [1, '第一'],
      [3, '第三'],
    ])
  })

  it('不足三人时保留空位且不展示零划瓶成员', () => {
    const slots = buildPodiumSlots([
      member(1, '未划瓶', 0),
      member(2, '已完成', 1),
    ])
    expect(slots.map((slot) => slot.member?.nickname || null)).toEqual([
      null,
      '已完成',
      null,
    ])
  })
})
