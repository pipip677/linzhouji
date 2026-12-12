// 麻将前端视图模型（沿用原 uniCloud 版字段命名，降低页面迁移改动）。
// 由 api 适配层把后端 Go 的 camelCase 结构转换而来。

export interface MjPlayer {
  playerId: number
  nickname: string
  avatar: string
  score: number
  joinedAt: number
  isHost: boolean
}

// 转账确认状态：pending=待收款方确认（未改分）；confirmed=已确认；rejected=已拒收。
export type MjTransferStatus = 'pending' | 'confirmed' | 'rejected'

export interface MjRecord {
  id: number
  roomId: string
  from: number
  fromName: string
  to: number
  toName: string
  amount: number
  type: string
  reverseOf: number | null
  status: MjTransferStatus
  ts: number
}

export interface MjSettlementItem {
  id: number
  nickname: string
  score: number
  net: number
}

export interface MjSettlementPair {
  payer: { id: number; nickname: string }
  payee: { id: number; nickname: string }
  points: number
}

export interface MjSettlement {
  roomId: string
  startScore: number
  list: MjSettlementItem[]
  pairs: MjSettlementPair[]
  netSum: number
  settledAt: number
  duration?: number
}

export interface MjPending {
  requestedBy: number
  requestedAt: number
  preview: Omit<MjSettlement, 'roomId' | 'settledAt'>
}

export interface MjRoom {
  roomId: string
  hostId: number
  capacity: number
  startScore: number
  status: string
  players: Record<number, MjPlayer>
  order: number[]
  records: MjRecord[]
  pendingSettlement: MjPending | null
  settlement: MjSettlement | null
  startedAt: number
  settledAt: number
  endedAt: number
  createdAt: number
  updatedAt: number
}

export interface MjIdentity {
  playerId: number
  nickname: string
  avatar: string
}
