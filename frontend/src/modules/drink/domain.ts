// 喝酒记分领域纯函数，规则与后端 drink/domain.go 保持一致，
// 前端用于本地展示换算；以后端返回为准，这里只做无网络的展示层计算。
import type { BottleUnits, MemberScore } from '@/types/api'

// 把「个」余额换算成瓶+零头。欠账时 inDebt=true，瓶/个存绝对值。
export function formatBottleUnits(total: number, bottleSize: number): BottleUnits {
  if (bottleSize <= 0) {
    throw new Error(`非法换算率: ${bottleSize}`)
  }
  if (total < 0) {
    const abs = -total
    return { bottles: Math.trunc(abs / bottleSize), units: abs % bottleSize, inDebt: true }
  }
  return {
    bottles: Math.trunc(total / bottleSize),
    units: total % bottleSize,
    inDebt: false,
  }
}

// 预格式化文案，如「1 瓶 3 个」；欠账由调用方加「欠」前缀。
export function formatUnitsText(total: number, bottleSize: number, unitName = '个'): string {
  const bu = formatBottleUnits(total, bottleSize)
  if (bu.bottles > 0 && bu.units > 0) return `${bu.bottles} 瓶 ${bu.units} ${unitName}`
  if (bu.bottles > 0) return `${bu.bottles} 瓶`
  return `${bu.units} ${unitName}`
}

// 余额的完整展示：负数显示「欠 X」。
export function formatBalance(total: number, bottleSize: number, unitName = '个'): string {
  if (total < 0) return `欠 ${formatUnitsText(-total, bottleSize, unitName)}`
  return formatUnitsText(total, bottleSize, unitName)
}

export type PodiumRank = 1 | 2 | 3

export interface PodiumSlot {
  rank: PodiumRank
  member: MemberScore | null
}

// 领奖台固定按 2-1-3 的领奖顺序返回槽位；不足三人时保留空位。
export function buildPodiumSlots(members: MemberScore[]): PodiumSlot[] {
  const leaders = [...members]
    .filter((member) => member.clearedBottles > 0)
    .sort((a, b) => b.clearedBottles - a.clearedBottles)
    .slice(0, 3)
  return ([2, 1, 3] as const).map((rank) => ({
    rank,
    member: leaders[rank - 1] ?? null,
  }))
}
