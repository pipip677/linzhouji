import type { DrinkRecord, MemberScore } from '@/types/api'
import { buildPodiumSlots, formatBalance, type PodiumSlot } from './domain'
import { buildLedger, type MemberLedger } from './ledger'

export interface BillExportData {
  title: string
  roomCode: string
  statusText: string
  generatedAt: string
  initialScore: number
  bottleSize: number
  unitName: string
  podium: PodiumSlot[]
  ledgers: MemberLedger[]
}

export function formatExportTime(date = new Date()): string {
  const pad = (value: number) => String(value).padStart(2, '0')
  return `${date.getFullYear()}.${pad(date.getMonth() + 1)}.${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function buildBillExportData(input: {
  title: string
  roomCode: string
  statusText: string
  bottleSize: number
  unitName: string
  initialScore: number
  members: MemberScore[]
  records: DrinkRecord[]
  generatedAt?: Date
}): BillExportData {
  return {
    title: input.title,
    roomCode: input.roomCode,
    statusText: input.statusText,
    generatedAt: formatExportTime(input.generatedAt),
    initialScore: input.initialScore,
    bottleSize: input.bottleSize,
    unitName: input.unitName,
    podium: buildPodiumSlots(input.members),
    ledgers: buildLedger(input.members, input.records, input.initialScore),
  }
}

export function buildLedgerTokens(
  ledger: MemberLedger,
  initialScore: number,
): string[] {
  const tokens: string[] = []
  if (initialScore) tokens.push(`初始 ${initialScore}`)
  for (const entry of ledger.entries) {
    tokens.push(
      entry.kind === 'bottle'
        ? `划1瓶→${entry.balance}`
        : String(entry.balance),
    )
  }
  return tokens.length ? tokens : ['还没记账']
}

export function formatExportBalance(
  member: MemberScore,
  bottleSize: number,
  unitName: string,
): string {
  return formatBalance(member.balance, bottleSize, unitName)
}
