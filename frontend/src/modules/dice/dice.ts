// 吹牛骰子的纯逻辑：点数范围与骰子数量校验。
// 随机在每台手机本地完成，骰子不经过服务器，天然保证各玩家点数互不可见。

export const MIN_DICE_COUNT = 1
export const MAX_DICE_COUNT = 6
export const DEFAULT_DICE_COUNT = 5
export const DICE_COUNT_KEY = 'linzhouji_dice_count'
export const DICE_SKIN_KEY = 'linzhouji_dice_skin'

export const CUP_SKINS = [
  { id: 'gold', name: '流金' },
  { id: 'jade', name: '翡翠' },
  { id: 'cinnabar', name: '朱漆' },
  { id: 'midnight', name: '玄铁' },
] as const

export type CupSkin = (typeof CUP_SKINS)[number]['id']
export const DEFAULT_CUP_SKIN: CupSkin = 'gold'

export function normalizeCupSkin(raw: unknown): CupSkin {
  return CUP_SKINS.some((skin) => skin.id === raw) ? (raw as CupSkin) : DEFAULT_CUP_SKIN
}

export function isValidDiceCount(value: unknown): value is number {
  return (
    typeof value === 'number' &&
    Number.isInteger(value) &&
    value >= MIN_DICE_COUNT &&
    value <= MAX_DICE_COUNT
  )
}

// 本地缓存可能是空串/字符串/脏数据，统一回落到默认 5 颗。
export function normalizeDiceCount(raw: unknown): number {
  const numeric = typeof raw === 'string' && raw.trim() !== '' ? Number(raw) : raw
  return isValidDiceCount(numeric) ? numeric : DEFAULT_DICE_COUNT
}

export function rollDice(
  count: number,
  random: () => number = Math.random,
): number[] {
  if (!isValidDiceCount(count)) {
    throw new RangeError(`骰子数量必须是 ${MIN_DICE_COUNT}–${MAX_DICE_COUNT}`)
  }
  return Array.from({ length: count }, () => {
    const value = Math.floor(random() * 6) + 1
    // 防御注入的随机函数返回 1 或越界值。
    return Math.min(6, Math.max(1, value))
  })
}

const PIP_POSITIONS: Record<number, number[]> = {
  1: [4],
  2: [0, 8],
  3: [0, 4, 8],
  4: [0, 2, 6, 8],
  5: [0, 2, 4, 6, 8],
  6: [0, 2, 3, 5, 6, 8],
}

// 3×3 点位网格中第 i 格（0–8）是否有点；1、4 点使用中式红骰配色。
export function hasPip(value: number, cell: number): boolean {
  return PIP_POSITIONS[value]?.includes(cell) ?? false
}

export function isRedPips(value: number): boolean {
  return value === 1 || value === 4
}
