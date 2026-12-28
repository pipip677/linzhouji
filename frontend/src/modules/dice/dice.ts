// 吹牛骰子的纯逻辑：点数范围与骰子数量校验。
// 随机在每台手机本地完成，骰子不经过服务器，天然保证各玩家点数互不可见。

export const MIN_DICE_COUNT = 1
export const MAX_DICE_COUNT = 6
export const DEFAULT_DICE_COUNT = 5
export const DICE_COUNT_KEY = 'linzhouji_dice_count'
export const DICE_SKIN_KEY = 'linzhouji_dice_skin'
export const SHAKE_THRESHOLD_G = 1.65
export const SHAKE_COOLDOWN_MS = 1000
export const CUP_OPEN_RATIO = 0.34

const GRAVITY_MS2 = 9.80665

export const CUP_LIFT_RPX = 226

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

// 手机传感器在不同平台分别返回 g 或 m/s²，先统一成 g 再判断晃动强度。
export function shakeMagnitudeG(x: number, y: number, z: number): number {
  const magnitude = Math.hypot(x, y, z)
  if (!Number.isFinite(magnitude)) return 0
  return magnitude > 4 ? magnitude / GRAVITY_MS2 : magnitude
}

export function isShakeGesture(
  x: number,
  y: number,
  z: number,
  lastTriggeredAt: number,
  now: number,
): boolean {
  return (
    shakeMagnitudeG(x, y, z) >= SHAKE_THRESHOLD_G &&
    now - lastTriggeredAt >= SHAKE_COOLDOWN_MS
  )
}

export function clampCupOffset(
  startOffset: number,
  fingerDelta: number,
  maxLift: number,
): number {
  return Math.max(-maxLift, Math.min(0, startOffset + fingerDelta))
}

export function shouldOpenCup(offset: number, maxLift: number): boolean {
  return maxLift > 0 && offset <= -maxLift * CUP_OPEN_RATIO
}

export interface DiePlacement {
  x: number
  y: number
  rotate: number
}

// 骰子停在正面微俯视桌面上，按数量错落摆放，避免排成一条直线。
const DIE_PLACEMENTS: Record<number, readonly DiePlacement[]> = {
  1: [{ x: 0, y: 30, rotate: -5 }],
  2: [
    { x: -52, y: 26, rotate: -8 },
    { x: 52, y: 18, rotate: 6 },
  ],
  3: [
    { x: -98, y: 22, rotate: -8 },
    { x: 0, y: 10, rotate: 5 },
    { x: 98, y: 26, rotate: -4 },
  ],
  4: [
    { x: -52, y: -10, rotate: -8 },
    { x: 52, y: -6, rotate: 6 },
    { x: -48, y: 80, rotate: 5 },
    { x: 54, y: 84, rotate: -6 },
  ],
  5: [
    { x: -98, y: -10, rotate: -8 },
    { x: 0, y: -14, rotate: 4 },
    { x: 98, y: -4, rotate: -4 },
    { x: -50, y: 80, rotate: 5 },
    { x: 52, y: 84, rotate: -6 },
  ],
  6: [
    { x: -98, y: -12, rotate: -8 },
    { x: 0, y: -14, rotate: 4 },
    { x: 98, y: -6, rotate: -4 },
    { x: -98, y: 80, rotate: 5 },
    { x: 0, y: 76, rotate: -5 },
    { x: 98, y: 84, rotate: 6 },
  ],
}

export function diePlacements(count: number): readonly DiePlacement[] {
  if (!isValidDiceCount(count)) return DIE_PLACEMENTS[DEFAULT_DICE_COUNT]
  return DIE_PLACEMENTS[count]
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
