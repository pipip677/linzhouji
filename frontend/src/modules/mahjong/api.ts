// 麻将模块 API 适配层：调用 Go 后端 /v1/mahjong/*，并把 camelCase 结构
// 转换为页面沿用的视图模型（MjRoom/MjRecord...），身份走统一 JWT。
import { http } from '@/api/request'
import { useAuth } from '@/store/auth'
import type {
  MjIdentity,
  MjPlayer,
  MjRecord,
  MjRoom,
  MjSettlement,
  MjSettlementItem,
  MjSettlementPair,
  MjPending,
} from './types'

const BASE = '/mahjong'
const ACTIVE_KEY = 'mj:active-room'
// 开发期（H5）当前房间也按标签页隔离，配合 token 的同页签存储做多开联调
const perTabActive = import.meta.env.DEV && typeof window !== 'undefined'

// ---------- 后端 DTO（与 Go json tag 对齐）----------
interface GoPlayer {
  userId: number
  nickname: string
  avatarUrl: string
  score: number
  seat: number
  isHost: boolean
  joinedAt: number
}
interface GoTransfer {
  id: number
  fromUserId: number
  toUserId: number
  amount: number
  type: string
  reverseOfId: number
  status: 'pending' | 'confirmed' | 'rejected'
  createdAt: number
}
interface GoSettlementItem {
  userId: number
  nickname: string
  score: number
  net: number
}
interface GoSettlementPair {
  payerUserId: number
  payerNickname: string
  payeeUserId: number
  payeeNickname: string
  points: number
}
interface GoSettlement {
  startScore: number
  items: GoSettlementItem[]
  pairs: GoSettlementPair[]
  netSum: number
}
interface GoPending {
  requestedBy: number
  requestedAt: number
  settlement: GoSettlement
}
interface GoRoom {
  code: string
  hostUserId: number
  capacity: number
  startScore: number
  status: string
  players: GoPlayer[]
  pendingSettlement?: GoPending
  settlement?: GoSettlement
  version: number
  createdAt: number
  startedAt: number
  settledAt: number
  endedAt: number
}

interface GoRoomHistory {
  code: string
  status: string
  myRole: string
  capacity: number
  memberCount: number
  startScore: number
  myScore: number
  createdAt: number
  closedAt: number
}

function toPlayer(p: GoPlayer): MjPlayer {
  return {
    playerId: p.userId,
    nickname: p.nickname,
    avatar: p.avatarUrl,
    score: p.score,
    joinedAt: p.joinedAt,
    isHost: p.isHost,
  }
}

function toRecord(r: GoTransfer, roomCode: string): MjRecord {
  return {
    id: r.id,
    roomId: roomCode,
    from: r.fromUserId,
    fromName: '', // 房间页有玩家表，展示时按 id 映射昵称
    to: r.toUserId,
    toName: '',
    amount: r.amount,
    type: r.type,
    reverseOf: r.reverseOfId || null,
    status: r.status || 'confirmed', // 旧数据/异常回退按已确认处理
    ts: r.createdAt,
  }
}

function toSettlementItem(it: GoSettlementItem): MjSettlementItem {
  return { id: it.userId, nickname: it.nickname, score: it.score, net: it.net }
}

function toSettlementPair(p: GoSettlementPair): MjSettlementPair {
  return {
    payer: { id: p.payerUserId, nickname: p.payerNickname },
    payee: { id: p.payeeUserId, nickname: p.payeeNickname },
    points: p.points,
  }
}

function toSettlement(code: string, s: GoSettlement): MjSettlement {
  return {
    roomId: code,
    startScore: s.startScore,
    list: s.items.map(toSettlementItem),
    pairs: s.pairs.map(toSettlementPair),
    netSum: s.netSum,
    settledAt: 0,
  }
}

// Go 房间 → 旧视图模型；records 由调用方并行拉取后注入。
function toRoom(r: GoRoom, records: MjRecord[]): MjRoom {
  const players: Record<number, MjPlayer> = {}
  const order: number[] = []
  for (const p of r.players) {
    players[p.userId] = toPlayer(p)
    order.push(p.userId)
  }
  // 后端流水只给 userId，用玩家表补 fromName/toName，兼容旧页面字段。
  const nameOf = (uid: number): string => players[uid]?.nickname ?? `#${uid}`
  for (const rec of records) {
    rec.fromName = nameOf(rec.from)
    rec.toName = nameOf(rec.to)
  }
  const room: MjRoom = {
    roomId: r.code,
    hostId: r.hostUserId,
    capacity: r.capacity,
    startScore: r.startScore,
    status: r.status,
    players,
    order,
    records,
    pendingSettlement: null,
    settlement: null,
    startedAt: r.startedAt,
    settledAt: r.settledAt,
    endedAt: r.endedAt,
    createdAt: r.createdAt,
    updatedAt: r.version,
  }
  if (r.pendingSettlement) {
    const ps = r.pendingSettlement
    const preview = toSettlement(r.code, ps.settlement)
    room.pendingSettlement = {
      requestedBy: ps.requestedBy,
      requestedAt: ps.requestedAt,
      preview: {
        startScore: preview.startScore,
        list: preview.list,
        pairs: preview.pairs,
        netSum: preview.netSum,
      },
    }
  }
  if (r.settlement) {
    const st = toSettlement(r.code, r.settlement)
    st.settledAt = r.settledAt
    room.settlement = st
  }
  return room
}

// ---------- 身份（JWT，替代旧本地 uid）----------

async function identity(): Promise<MjIdentity> {
  const { ensureLogin, state } = useAuth()
  const user = await ensureLogin()
  void state
  return { playerId: user.id, nickname: user.nickname, avatar: user.avatarUrl }
}

export async function getIdentity(): Promise<MjIdentity> {
  return identity()
}

export function getActiveRoomId(): string {
  if (perTabActive) return window.sessionStorage.getItem(ACTIVE_KEY) || ''
  return uni.getStorageSync(ACTIVE_KEY) || ''
}

export function setActiveRoomId(code: string): void {
  if (perTabActive) {
    if (code) window.sessionStorage.setItem(ACTIVE_KEY, code)
    else window.sessionStorage.removeItem(ACTIVE_KEY)
    return
  }
  if (code) uni.setStorageSync(ACTIVE_KEY, code)
  else uni.removeStorageSync(ACTIVE_KEY)
}

// 个人资料统一保存到 users，房间内昵称仍可独立修改。
export async function setNickname(nickname: string): Promise<MjIdentity> {
  const user = await useAuth().updateProfile(nickname)
  return { playerId: user.id, nickname: user.nickname, avatar: user.avatarUrl }
}

export async function setAvatar(avatarPath: string): Promise<MjIdentity> {
  const current = await identity()
  const user = await useAuth().updateProfile(current.nickname, avatarPath)
  return { playerId: user.id, nickname: user.nickname, avatar: user.avatarUrl }
}

// ---------- 房间动作 ----------

export interface MahjongRoomHistory {
  code: string
  status: string
  myRole: string
  capacity: number
  memberCount: number
  startScore: number
  myScore: number
  createdAt: number
  closedAt: number
}

export async function listMyMahjongRooms(
  cursor = 0,
  limit = 20,
): Promise<{ rooms: MahjongRoomHistory[]; nextCursor: number }> {
  const res = await http.get<{ rooms: GoRoomHistory[]; nextCursor: number }>(
    `${BASE}/rooms?cursor=${cursor}&limit=${limit}`,
  )
  return {
    rooms: res.rooms.map((room) => ({ ...room })),
    nextCursor: res.nextCursor,
  }
}

export async function createRoom(opts: {
  nickname?: string
  capacity?: number
  startScore?: number
}): Promise<{ room: MjRoom; player: MjPlayer }> {
  const me = await identity()
  const go = await http.post<GoRoom>(`${BASE}/rooms`, {
    capacity: opts.capacity ?? 4,
    startScore: opts.startScore ?? 100,
  })
  let room = toRoom(go, [])
  room = await applyNickname(room, me, opts.nickname)
  setActiveRoomId(room.roomId)
  const player = room.players[me.playerId] ?? room.players[room.hostId]
  return { room, player }
}

export async function joinRoom(opts: { roomId: string; nickname?: string }): Promise<{ room: MjRoom; player: MjPlayer }> {
  const me = await identity()
  const go = await http.post<GoRoom>(`${BASE}/rooms/${opts.roomId}/join`)
  const records = await fetchRecords(go.code)
  let room = toRoom(go, records)
  const renamed = await applyNickname(room, me, opts.nickname)
  // 改名接口只返回房间快照，流水沿用进房时拉到的列表
  room = { ...renamed, records }
  setActiveRoomId(room.roomId)
  return { room, player: room.players[me.playerId] }
}

// 首页输入的昵称写进本房间：后端 users 还没开放改名接口，
// 但房间内改名（房主/本人）已支持，这里复用它，避免进房后全员都叫「酒友」。
async function applyNickname(room: MjRoom, me: MjIdentity, raw?: string): Promise<MjRoom> {
  const nickname = (raw || '').trim().slice(0, 8)
  if (!nickname || nickname === me.nickname) return room
  const renamed = await renamePlayer({
    roomId: room.roomId,
    operatorId: me.playerId,
    playerId: me.playerId,
    nickname,
  })
  return { ...room, players: renamed.players }
}

async function fetchRecords(code: string): Promise<MjRecord[]> {
  try {
    const res = await http.get<{ records: GoTransfer[] }>(`${BASE}/rooms/${code}/records?limit=100`)
    return res.records.map((r) => toRecord(r, code))
  } catch {
    return []
  }
}

export async function getRoom(code: string): Promise<MjRoom> {
  const go = await http.get<GoRoom>(`${BASE}/rooms/${code}`)
  const records = await fetchRecords(code)
  return toRoom(go, records)
}

export async function startRoom(opts: { roomId: string; hostId: number }): Promise<MjRoom> {
  const go = await http.post<GoRoom>(`${BASE}/rooms/${opts.roomId}/start`)
  return toRoom(go, [])
}

export async function givePoints(opts: {
  roomId: string
  fromId: number
  toId: number
  amount: number
  type?: string
}): Promise<{ room: MjRoom; record: MjRecord }> {
  const res = await http.post<{ room: GoRoom; transfer: GoTransfer }>(
    `${BASE}/rooms/${opts.roomId}/transfers`,
    {
      fromUserId: opts.fromId,
      toUserId: opts.toId,
      amount: opts.amount,
      type: opts.type ?? 'normal',
    },
  )
  const room = toRoom(res.room, [])
  return { room, record: toRecord(res.transfer, opts.roomId) }
}

// 收款方确认一笔 pending 转账，分数真正落账。
export async function confirmTransfer(opts: {
  roomId: string
  transferId: number
}): Promise<{ room: MjRoom; record: MjRecord }> {
  const res = await http.post<{ room: GoRoom; transfer: GoTransfer }>(
    `${BASE}/rooms/${opts.roomId}/transfers/${opts.transferId}/confirm`,
  )
  return { room: toRoom(res.room, []), record: toRecord(res.transfer, opts.roomId) }
}

// 收款方拒收一笔 pending 转账，双方分数不变。
export async function rejectTransfer(opts: {
  roomId: string
  transferId: number
}): Promise<MjRoom> {
  const go = await http.post<GoRoom>(
    `${BASE}/rooms/${opts.roomId}/transfers/${opts.transferId}/reject`,
  )
  return toRoom(go, [])
}

// 当前用户作为收款方、待确认的转账列表。
export async function listPendingTransfers(roomId: string): Promise<MjRecord[]> {
  const res = await http.get<{ pending: GoTransfer[] }>(
    `${BASE}/rooms/${roomId}/transfers/pending`,
  )
  return res.pending.map((r) => toRecord(r, roomId))
}

export async function reverseTransfer(opts: {
  roomId: string
  playerId: number
  recordId: number
}): Promise<MjRoom> {
  const go = await http.post<GoRoom>(
    `${BASE}/rooms/${opts.roomId}/transfers/${opts.recordId}/reverse`,
  )
  return toRoom(go, [])
}

export async function updateStartScore(opts: {
  roomId: string
  hostId: number
  startScore: number
}): Promise<MjRoom> {
  const go = await http.put<GoRoom>(`${BASE}/rooms/${opts.roomId}/start-score`, {
    startScore: opts.startScore,
  })
  return toRoom(go, [])
}

export async function renamePlayer(opts: {
  roomId: string
  operatorId: number
  playerId: number
  nickname: string
}): Promise<MjRoom> {
  const go = await http.put<GoRoom>(
    `${BASE}/rooms/${opts.roomId}/players/${opts.playerId}/nickname`,
    { nickname: opts.nickname },
  )
  return toRoom(go, [])
}

export async function kickPlayer(opts: {
  roomId: string
  hostId: number
  targetId: number
}): Promise<MjRoom> {
  const go = await http.del<GoRoom>(`${BASE}/rooms/${opts.roomId}/players/${opts.targetId}`)
  return toRoom(go, [])
}

export async function requestSettle(opts: { roomId: string; hostId: number }): Promise<MjRoom> {
  const go = await http.post<GoRoom>(`${BASE}/rooms/${opts.roomId}/settlement/request`)
  return toRoom(go, [])
}

export async function confirmSettle(opts: {
  roomId: string
  playerId: number
}): Promise<{ room: MjRoom; settlement: MjSettlement }> {
  const res = await http.post<{ room: GoRoom; settlement: GoSettlement }>(
    `${BASE}/rooms/${opts.roomId}/settlement/confirm`,
  )
  const room = toRoom(res.room, [])
  const st = toSettlement(opts.roomId, res.settlement)
  st.settledAt = res.room.settledAt
  return { room, settlement: st }
}

export async function cancelSettle(opts: {
  roomId: string
  playerId: number
}): Promise<MjRoom> {
  const go = await http.post<GoRoom>(`${BASE}/rooms/${opts.roomId}/settlement/cancel`)
  return toRoom(go, [])
}

export async function restartRoom(opts: { roomId: string; hostId: number }): Promise<MjRoom> {
  const go = await http.post<GoRoom>(`${BASE}/rooms/${opts.roomId}/restart`)
  return toRoom(go, [])
}

export async function leaveRoom(opts: { roomId: string; playerId: number }): Promise<MjRoom | null> {
  await http.post(`${BASE}/rooms/${opts.roomId}/leave`)
  setActiveRoomId('')
  return null
}

export async function archiveRoom(): Promise<void> {
  // 房间持久化在后端，无需本地归档。
}

// 轮询间隔（毫秒），与旧版一致，WS 上线后替换。
export const pollInterval = 1500
