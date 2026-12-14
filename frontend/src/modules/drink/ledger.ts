import type { DrinkRecord, MemberScore } from '@/types/api'

export interface LedgerEntry {
  id: number
  delta: number
  balance: number
  kind: 'score' | 'bottle'
}

export interface MemberLedger {
  member: MemberScore
  entries: LedgerEntry[]
}

// 从完整有效流水生成每个人的累计账单，保留划瓶分隔位置
export function buildLedger(
  members: MemberScore[],
  records: DrinkRecord[],
  initialScore: number,
): MemberLedger[] {
  const ledgers = members.map((member) => ({
    member,
    entries: [] as LedgerEntry[],
  }))
  const byMember = new Map(
    ledgers.map((ledger) => [ledger.member.userId, ledger]),
  )
  const balances = new Map(
    members.map((member) => [member.userId, initialScore]),
  )
  const ordered = [...records]
    .filter((record) => !record.revoked)
    .sort((a, b) => a.id - b.id)
  for (const record of ordered) {
    const ledger = byMember.get(record.targetUserId)
    if (!ledger) continue
    const balance =
      (balances.get(record.targetUserId) ?? initialScore) + record.delta
    balances.set(record.targetUserId, balance)
    ledger.entries.push({
      id: record.id,
      delta: record.delta,
      balance,
      kind: record.kind || 'score',
    })
  }
  return ledgers
}
