// ============================================================
// Mock 实时服务（H5 开发测试用）
// - 身份：sessionStorage，每个标签页一个玩家（可开两个标签页模拟两人）
// - 房间：localStorage 共享，跨标签页通过 storage 事件 + 轮询同步
// - 未来接入 uniCloud 时，本文件所有函数签名保持不变，替换实现即可
// ============================================================
import { uid, recId } from '@/utils/uid'
import { genRoomCode, normalizeCode } from '@/utils/code'
import { randomNickname } from '@/utils/names'
import { bus } from '@/utils/bus'

const PREFIX = 'mj:v1:'
const KEY_ROOMS = PREFIX + 'rooms' // H5: localStorage（跨标签页共享，实现实时同步）
const KEY_IDENTITY = PREFIX + 'identity' // H5: sessionStorage（每标签页一个玩家）
const KEY_ACTIVE = PREFIX + 'activeRoom' // H5: sessionStorage（每标签页）
const DEFAULT_START = 100

// H5 下身份/活动房间按“标签页”隔离（sessionStorage），其他平台回退 uni 存储。
// 注意：uni.getStorageSync 在 H5 上层是 localStorage，标签页之间共享，
// 直接用 sessionStorage 才能让浏览器开两个标签页模拟两位玩家。
function tabGet(key) {
  if (typeof window !== 'undefined' && window.sessionStorage) return window.sessionStorage.getItem(key)
  return uni.getStorageSync(key)
}
function tabSet(key, value) {
  if (typeof window !== 'undefined' && window.sessionStorage) {
    window.sessionStorage.setItem(key, value)
  } else {
    uni.setStorageSync(key, value)
  }
}

// ---------- 持久化 ----------
function loadRooms() {
  try {
    return JSON.parse(uni.getStorageSync(KEY_ROOMS) || '{}')
  } catch (e) {
    return {}
  }
}

function saveRooms(rooms) {
  uni.setStorageSync(KEY_ROOMS, JSON.stringify(rooms))
}

function saveRoom(room) {
  const rooms = loadRooms()
  rooms[room.roomId] = room
  saveRooms(rooms)
  notifyTab(room) // 通知同页签的订阅者
}

// 广播房间变更（storage 事件会自动让其他标签页监听者刷新）
function notifyTab(room) {
  bus.emit('room:change', room)
}

// ---------- 身份（每标签页一个玩家） ----------
export function getIdentity() {
  let me = null
  try {
    me = JSON.parse(tabGet(KEY_IDENTITY) || 'null')
  } catch (e) {
    me = null
  }
  if (!me) {
    me = { playerId: uid(), nickname: randomNickname(), avatar: '' }
    tabSet(KEY_IDENTITY, JSON.stringify(me))
  } else {
    if (!me.avatar) me.avatar = ''
    if (me.avatar !== undefined) tabSet(KEY_IDENTITY, JSON.stringify(me))
  }
  return me
}

export function setNickname(nickname) {
  const me = getIdentity()
  me.nickname = String(nickname).trim().slice(0, 8) || me.nickname
  tabSet(KEY_IDENTITY, JSON.stringify(me))
  return me
}

// 保存微信头像（小程序 chooseAvatar 选择后调用；H5 下为空则用座位色块兜底）
export function setAvatar(avatar) {
  const me = getIdentity()
  me.avatar = String(avatar || '').slice(0, 500)
  tabSet(KEY_IDENTITY, JSON.stringify(me))
  return me
}

export function getActiveRoomId() {
  return tabGet(KEY_ACTIVE) || ''
}

export function setActiveRoomId(roomId) {
  tabSet(KEY_ACTIVE, roomId || '')
}

// ---------- 房间状态 ----------
function emptyRoom(roomId, host, capacity, startScore) {
  const now = Date.now()
  return {
    roomId,
    hostId: host.playerId,
    capacity,
    startScore, // 每人起始分数（可调，不固定 100）
    status: 'waiting', // waiting | playing | settled
    players: { [host.playerId]: host },
    order: [host.playerId], // 座位顺序
    records: [],
    startedAt: null,
    settledAt: null,
    settlement: null,
    createdAt: now,
  }
}

function stampPlayer(nickname, startScore) {
  const me = getIdentity()
  return {
    playerId: me.playerId,
    nickname: String(nickname || '').trim().slice(0, 8) || me.nickname,
    avatar: me.avatar || '',
    score: startScore,
    joinedAt: Date.now(),
    isHost: false,
  }
}

// 起始分数规范化为正整数（1 ~ 100000）
function normalizeStartScore(v) {
  const n = Math.round(Number(v))
  if (!Number.isInteger(n) || n <= 0 || n > 100000) throw new Error('起始分数必须是 1~100000 的整数')
  return n
}

// ---------- 校验 ----------
function assertRoom(roomId) {
  const rooms = loadRooms()
  const room = rooms[normalizeCode(roomId)]
  if (!room) throw new Error('房间不存在，请检查房间号')
  return room
}

function assertPlaying(room) {
  if (room.status === 'ended') throw new Error('该房间已结束')
  if (room.status === 'settled') throw new Error('本局已结算，请房主「再来一局」')
}

// 房主发起结算后，等任意一名玩家确认期间冻结记分，避免确认的明细和最终账对不上
function assertNotSettling(room) {
  if (room.pendingSettlement) throw new Error('结算确认中，请先撤回或确认结算')
}

function playerOf(room, playerId) {
  const p = room.players[playerId]
  if (!p) throw new Error('你不是该房间成员')
  return p
}

// ---------- 对外 API（签名固定，供页面调用） ----------
export async function createRoom({ nickname, capacity = 4, startScore = DEFAULT_START }) {
  const rooms = loadRooms()
  const me = getIdentity()
  const start = normalizeStartScore(startScore)
  const host = {
    playerId: me.playerId,
    nickname: String(nickname || '').trim().slice(0, 8) || me.nickname,
    avatar: me.avatar || '',
    score: start,
    joinedAt: Date.now(),
    isHost: true,
  }
  const roomId = genRoomCode(code => !!rooms[code])
  const room = emptyRoom(roomId, host, Math.min(6, Math.max(2, capacity)), start)
  rooms[roomId] = room
  saveRooms(rooms)
  setActiveRoomId(roomId)
  bus.emit('room:create', room)
  return { room, player: host }
}

export async function joinRoom({ roomId, nickname }) {
  const room = assertRoom(roomId)
  assertPlaying(room)
  assertNotSettling(room)
  const ids = Object.keys(room.players)
  if (ids.length >= room.capacity) throw new Error(`房间已满（${ids.length}/${room.capacity}）`)
  const me = getIdentity()
  if (ids.includes(me.playerId)) {
    // 已在房间里：重新进入
    setActiveRoomId(room.roomId)
    return { room, player: room.players[me.playerId] }
  }
  const player = stampPlayer(nickname, room.startScore)
  room.players[player.playerId] = player
  room.order.push(player.playerId)
  saveRoom(room)
  setActiveRoomId(room.roomId)
  return { room, player }
}

export async function getRoom(roomId) {
  return assertRoom(roomId)
}

// 开局（房主）
export async function startRoom({ roomId, hostId }) {
  const room = assertRoom(roomId)
  playerOf(room, hostId)
  if (room.hostId !== hostId) throw new Error('只有房主能开局')
  if (room.status === 'playing') throw new Error('本局已开始')
  if (Object.keys(room.players).length < 2) throw new Error('至少需要 2 人才能开局')
  room.status = 'playing'
  room.startedAt = Date.now()
  room.records = []
  room.settlement = null
  saveRoom(room)
  return room
}

// 给分（核心）：from 给 to 转 amount 分，类型 normal | dragon
export async function givePoints({ roomId, fromId, toId, amount, type = 'normal', reverseOf = null }) {
  const room = assertRoom(roomId)
  assertPlaying(room)
  assertNotSettling(room)
  const from = playerOf(room, fromId)
  const to = playerOf(room, toId)
  if (fromId === toId) throw new Error('不能给自己转分')
  const n = Number(amount)
  if (!Number.isInteger(n) || n <= 0) throw new Error('分数必须是正整数')
  if (n > 10000) throw new Error('单次最多转 10000 分')

  from.score -= n
  to.score += n
  const record = {
    id: recId(),
    roomId: room.roomId,
    from: from.playerId,
    fromName: from.nickname,
    to: to.playerId,
    toName: to.nickname,
    amount: n,
    type: type === 'dragon' ? 'dragon' : 'normal',
    reverseOf,
    ts: Date.now(),
  }
  room.records.push(record)
  saveRoom(room)
  return { room, record }
}

// 反向冲正：只能由原收款人发起一笔方向相反的转账（金额相同）
export async function reverseTransfer({ roomId, playerId, recordId }) {
  const room = assertRoom(roomId)
  assertPlaying(room)
  const rec = room.records.find(r => r.id === recordId)
  if (!rec) throw new Error('该流水不存在')
  if (rec.reverseOf) throw new Error('冲正记录不能再冲正')
  if (room.records.some(r => r.reverseOf === rec.id)) throw new Error('该笔已经冲正过')
  if (rec.to !== playerId) throw new Error('只有原收款人才能冲正这笔')
  // 再转一笔方向相反：原收款人（现在作为给分人）转回原给分人
  return givePoints({
    roomId,
    fromId: playerId,
    toId: rec.from,
    amount: rec.amount,
    type: 'normal',
    reverseOf: rec.id,
  })
}

// 修改起始分数（房主）
export async function updateStartScore({ roomId, hostId, startScore }) {
  const room = assertRoom(roomId)
  if (room.hostId !== hostId) throw new Error('只有房主能改起始分数')
  assertNotSettling(room)
  room.startScore = normalizeStartScore(startScore)
  saveRoom(room)
  return room
}

// 改名（房主可改任意人，玩家只能改自己）
export async function renamePlayer({ roomId, operatorId, playerId, nickname }) {
  const room = assertRoom(roomId)
  const op = playerOf(room, operatorId)
  if (playerId !== operatorId && room.hostId !== op.playerId) throw new Error('只能改自己的名字')
  const p = room.players[playerId]
  if (!p) throw new Error('该玩家不存在')
  p.nickname = String(nickname || '').trim().slice(0, 8) || p.nickname
  saveRoom(room)
  return room
}

// 踢人（房主）：仅限该玩家尚未参与给分（分数仍为起始分）
export async function kickPlayer({ roomId, hostId, targetId }) {
  const room = assertRoom(roomId)
  if (room.hostId !== hostId) throw new Error('只有房主能踢人')
  assertNotSettling(room)
  const p = room.players[targetId]
  if (!p) throw new Error('该玩家不存在')
  if (targetId === hostId) throw new Error('不能踢自己')
  if (p.score !== room.startScore) throw new Error('该玩家已参与给分，请先结算再处理')
  delete room.players[targetId]
  room.order = room.order.filter(id => id !== targetId)
  saveRoom(room)
  return room
}

// 结算明细计算：按最终分差（相对起始分）生成转账明细（单位：分）
function buildSettlement(room) {
  const base = room.startScore
  const players = room.order.map(id => room.players[id]).filter(Boolean)

  // 零和校验
  const netSum = players.reduce((s, p) => s + (p.score - base), 0)
  const list = players.map(p => ({ id: p.playerId, nickname: p.nickname, score: p.score, net: p.score - base }))
    .sort((a, b) => b.net - a.net)

  // 贪心配对：最大输家给最大赢家，直至归零（转账笔数最少、分数精确）
  const wins = list.filter(x => x.net > 0).map(x => ({ ...x, rest: x.net }))
  const losses = list.filter(x => x.net < 0).map(x => ({ ...x, rest: -x.net })).sort((a, b) => b.rest - a.rest)
  const pairs = []
  while (wins.length && losses.length) {
    wins.sort((a, b) => b.rest - a.rest)
    const w = wins[0]
    const l = losses[0]
    const amt = Math.min(w.rest, l.rest)
    if (amt > 0) {
      pairs.push({
        payer: { id: l.id, nickname: l.nickname },
        payee: { id: w.id, nickname: w.nickname },
        points: amt,
      })
    }
    w.rest -= amt
    l.rest -= amt
    if (w.rest === 0) wins.shift()
    if (l.rest === 0) losses.shift()
  }

  const now = Date.now()
  return {
    roomId: room.roomId,
    startScore: base,
    list, // 按净输赢降序（排名）
    pairs,
    netSum, // 应为 0
    settledAt: now,
    duration: now - (room.startedAt || room.createdAt),
  }
}

// 发起结算（房主）：进入「待确认」，任意一名其他玩家确认后才真正结算
export async function requestSettle({ roomId, hostId }) {
  const room = assertRoom(roomId)
  if (room.hostId !== hostId) throw new Error('只有房主能发起结算')
  assertPlaying(room)
  if (room.pendingSettlement) throw new Error('已发起结算，正在等待玩家确认')
  if (room.order.filter(id => room.players[id]).length < 2) throw new Error('至少需要 2 人才能结算')

  const preview = buildSettlement(room)
  room.pendingSettlement = {
    requestedBy: hostId,
    requestedAt: Date.now(),
    preview: { startScore: preview.startScore, list: preview.list, pairs: preview.pairs, netSum: preview.netSum },
  }
  saveRoom(room)
  return room
}

// 确认结算（任意一名非房主成员）：确认后立即结算，按当前分数生成结算单
export async function confirmSettle({ roomId, playerId }) {
  const room = assertRoom(roomId)
  if (!room.pendingSettlement) throw new Error('房主还没发起结算')
  playerOf(room, playerId)
  if (playerId === room.hostId) throw new Error('需要其他玩家确认，房主不能自己确认')

  const settlement = buildSettlement(room)
  room.settlement = settlement
  room.status = 'settled'
  room.settledAt = settlement.settledAt
  room.pendingSettlement = null
  saveRoom(room)
  return { room, settlement }
}

// 撤回结算：房主撤回，或玩家点「稍后」撤回本次请求，房间回到正常记账
export async function cancelSettle({ roomId, playerId }) {
  const room = assertRoom(roomId)
  playerOf(room, playerId)
  if (!room.pendingSettlement) throw new Error('当前没有待确认的结算')
  room.pendingSettlement = null
  saveRoom(room)
  return room
}

// 再来一局（房主）：重置分数与流水
export async function restartRoom({ roomId, hostId }) {
  const room = assertRoom(roomId)
  if (room.hostId !== hostId) throw new Error('只有房主能再来一局')
  room.order.forEach(id => {
    if (room.players[id]) {
      room.players[id].score = room.startScore
      room.players[id].isHost = room.players[id].playerId === hostId
    }
  })
  room.status = 'playing'
  room.startedAt = Date.now()
  room.records = []
  room.settlement = null
  room.settledAt = null
  saveRoom(room)
  return room
}

// 离开房间（房主离开 = 结束房间）
export async function leaveRoom({ roomId, playerId }) {
  const room = assertRoom(roomId)
  const me = room.players[playerId]
  if (!me) throw new Error('你不是该房间成员')
  assertNotSettling(room)

  if (room.hostId === playerId) {
    if (room.status === 'playing' || room.status === 'settled') {
      // 需要结算后结束
      if (room.status === 'playing') throw new Error('游戏进行中，请先结算再结束房间')
    }
    room.status = 'ended'
    room.endedAt = Date.now()
  } else {
    const hasScore = Object.values(room.players).some(p => p.score !== room.startScore)
    if (hasScore) throw new Error('游戏中请让房主先结算')
    delete room.players[playerId]
    room.order = room.order.filter(id => id !== playerId)
  }
  saveRoom(room)
  setActiveRoomId('')
  return room
}

// 删除房间记录（房主结束房间后清理，保留 7 天内的归档）
export async function archiveRoom(room) {
  const rooms = loadRooms()
  if (rooms[room.roomId]) {
    rooms[room.roomId].status = 'ended'
    saveRooms(rooms)
  }
}

// 轮询接口（H5 跨标签页/未来云端轮询共用同一个 getRoom）
export const pollInterval = 1500

// 供测试使用的同步订阅（页面无需直接用，room 页通过 getRoom + bus 更新）
export function onRoomChange(fn) {
  return bus.on('room:change', fn)
}