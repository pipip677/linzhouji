import { describe, expect, it } from 'vitest'
import {
  DEFAULT_CUP_SKIN,
  DEFAULT_DICE_COUNT,
  hasPip,
  isRedPips,
  normalizeCupSkin,
  normalizeDiceCount,
  rollDice,
} from './dice'

describe('吹牛骰子纯逻辑', () => {
  it('按数量摇出 1–6 点，随机数落在边界时也不越界', () => {
    expect(rollDice(5, () => 0)).toEqual([1, 1, 1, 1, 1])
    expect(rollDice(3, () => 0.999999)).toEqual([6, 6, 6])
    const values = rollDice(6)
    expect(values).toHaveLength(6)
    for (const value of values) {
      expect(Number.isInteger(value)).toBe(true)
      expect(value).toBeGreaterThanOrEqual(1)
      expect(value).toBeLessThanOrEqual(6)
    }
  })

  it('拒绝 1–6 之外的骰子数量', () => {
    expect(() => rollDice(0)).toThrow(RangeError)
    expect(() => rollDice(7)).toThrow(RangeError)
    expect(() => rollDice(2.5)).toThrow(RangeError)
  })

  it('脏缓存回落默认 5 颗，合法字符串数字也兼容', () => {
    expect(normalizeDiceCount(3)).toBe(3)
    expect(normalizeDiceCount('4')).toBe(4)
    expect(normalizeDiceCount('')).toBe(DEFAULT_DICE_COUNT)
    expect(normalizeDiceCount('abc')).toBe(DEFAULT_DICE_COUNT)
    expect(normalizeDiceCount(99)).toBe(DEFAULT_DICE_COUNT)
    expect(normalizeDiceCount(undefined)).toBe(DEFAULT_DICE_COUNT)
  })

  it('骰盅皮肤只接受内置款式，脏值回落流金', () => {
    expect(normalizeCupSkin('jade')).toBe('jade')
    expect(normalizeCupSkin('cinnabar')).toBe('cinnabar')
    expect(normalizeCupSkin('gold')).toBe('gold')
    expect(normalizeCupSkin('hack')).toBe(DEFAULT_CUP_SKIN)
    expect(normalizeCupSkin(undefined)).toBe(DEFAULT_CUP_SKIN)
  })

  it('点位与红骰配色符合中式骰子布局', () => {
    expect([0, 1, 2, 3, 4, 5, 6, 7, 8].filter((i) => hasPip(1, i))).toEqual([4])
    expect([0, 1, 2, 3, 4, 5, 6, 7, 8].filter((i) => hasPip(6, i))).toEqual([0, 2, 3, 5, 6, 8])
    expect(isRedPips(1)).toBe(true)
    expect(isRedPips(4)).toBe(true)
    expect(isRedPips(5)).toBe(false)
  })
})
