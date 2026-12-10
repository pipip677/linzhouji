'use strict'
// ============================================================
// 麻将记账 · uniCloud 云函数（腾讯云 TCB 环境）
// 动作与 client 端 src/api/mock.js 同名同参，客户端统一走
// uniCloud.callFunction({ name: 'room', data: { action, ... } })
// 数据模型：集合 mj_rooms，一房间一文档（_id = 房间号）
// 说明：2~6 人小桌低频写操作，单文档读改写即可；
//       若未来做针对大量房间的结算报表，再拆流水为子集合。
// ============================================================
const db = uniCloud.database()
const col = db.collection('mj_rooms')
const DEFAULT_START = 100
const ALPHABET = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789'

const ok = data => ({ code: 0, data })
const fail = msg => ({ code: -1, message: msg })

function normalizeStartScore(v) {
  const n = Math.round(Number(v))
  if (!Number.isInteger(n) || n <= 0 || n > 100000) throw new Error('起始分数必须是 1~100000 的整数')
  return n
}

function genCode(exists) {
  let c
  do {
    c = ''
    for (let i = 0; i < 4; i++) c += ALPHABET[Math.floor(Math.random() * ALPHABET.length)]
  } while (exists && exists(c))
  return c
}

async function loadRoom(roomId) {
  if (!roomId) return null
  const res = await col.doc(roomId).get().catch(() => ({ data: [] }))
  return res.data && res.data[0] ? res.data[0] : null
}

async function saveRoom(room) {
  await col.doc(room.roomId).set(room)
}

function assertRoom(room) {
  if (!room) throw new Error('房间不存在，请检查房间号')
  return room
}

function assertPlaying(room) {
  if (room.status === 'ended') throw new Error('该房间已结束')
  if (room.status === 'settled') throw new Error('本局已结算，请房主「再来一局」')
}

// 房主发起结算后，等任意一名玩家确认期间冻结记分
function assertNotSettling(room) {
  if (room.pendingSettlement) throw new Error('结算确认中，请先撤回或确认结算')
}

function playerOf(room, playerId) {
  const p = room.players[playerId]
  if (!p) throw new Error('你不是该房间成员')
  return p
}

function emptyRoom(roomId, host, capacity, startScore) {
  const now = Date.now()
  return {
    roomId,
    hostId: host.playerId,
    capacity,
    startScore,
    status: 'waiting',
    players: { [host.playerId]: host },
    order: [host.playerId],
    records: [],
    startedAt: null,
    settledAt: null,
    settlement: null,
    createdAt: now,
    updatedAt: now,
  }
}

function stampPlayer(playerId, nickname, avatar, startScore) {
  return {
    playerId,
    nickname: String(nickname || '').trim().slice(0, 8),
    avatar: String(avatar || '').slice(0, 500),
    score: startScore,
    joinedAt: Date.now(),
    isHost: false,
  }
}

// ---------- 动作实现 ----------
async function create({ playerId, nickname, capacity, startScore, avatar }) {
  const start = normalizeStartScore(startScore === undefined ? DEFAULT_START : startScore)
  const host = {
    playerId,
    nickname: String(nickname || '').trim().slice(0, 8),
    avatar: String(avatar || '').slice(0, 500),
    score: start,
    joinedAt: Date.now(),
    isHost: true,
  }
  let room = null
  for (let i = 0; i < 5; i++) {
    const roomId = genCode()
    if (await loadRoom(roomId)) continue
    room = emptyRoom(roomId, host, Math.min(6, Math.max(2, capacity || 4)), start)
    await saveRoom(room)
    break
  }
  if (!room) throw new Error('开房失败，请重试')
  return { room, player: host }
}

async function join({ roomId, playerId, nickname, avatar }) {
  const room = assertRoom(await loadRoom(roomId))
  assertPlaying(room)
  assertNotSettling(room)
  if (room.players[playerId]) {
    return { room, player: room.players[playerId] }
  }
  if (Object.keys(room.players).length >= room.capacity) {
    throw new Error(`房间已满（${Object.keys(room.players).length}/${room.capacity}）`)
  }
  const player = stampPlayer(playerId, nickname, avatar, room.startScore)
  room.players[playerId] = player
  room.order.push(playerId)
  room.updatedAt = Date.now()
  await saveRoom(room)
  return { room, player }
}

async function get({ roomId }) {
  return assertRoom(await loadRoom(roomId))
}

async function start({ roomId, hostId }) {
  const room = assertRoom(await loadRoom(roomId))
  playerOf(room, hostId)
  if (room.hostId !== hostId) throw new Error('只有房主能开局')
  if (room.status === 'playing') throw new Error('本局已开始')
  if (Object.keys(room.players).length < 2) throw new Error('至少需要 2 人才能开局')
  room.status = 'playing'
  room.startedAt = Date.now()
  room.records = []
  room.settlement = null
  room.updatedAt = Date.now()
  await saveRoom(room)
  return room
}

async function give({ roomId, fromId, toId, amount, type }) {
  const room = assertRoom(await loadRoom(roomId))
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
    id: 'r_' + Date.now().toString(36) + Math.random().toString(36).slice(2, 8),
    roomId,
    from: from.playerId,
    fromName: from.nickname,
    to: to.playerId,
    toName: to.nickname,
    amount: n,
    type: type === 'dragon' ? 'dragon' : 'normal',
    reverseOf: null,
    ts: Date.now(),
  }
  room.records.push(record)
  room.updatedAt = Date.now()
  await saveRoom(room)
  return { room, record }
}

async function reverse({ roomId, playerId, recordId }) {
  const room = assertRoom(await loadRoom(roomId))
  assertPlaying(room)
  const rec = room.records.find(r => r.id === recordId)
  if (!rec) throw new Error('该流水不存在')
  if (rec.reverseOf) throw new Error('冲正记录不能再冲正')
  if (room.records.some(r => r.reverseOf === rec.id)) throw new Error('该笔已经冲正过')
  if (rec.to !== playerId) throw new Error('只有原收款人才能冲正这笔')
  const res = await give({
    roomId,
    fromId: playerId,
    toId: rec.from,
    amount: rec.amount,
    type: 'normal',
  })
  res.record.reverseOf = rec.id
  await saveRoom(res.room)
  return res
}

async function updateStart({ roomId, hostId, startScore }) {
  const room = assertRoom(await loadRoom(roomId))
  if (room.hostId !== hostId) throw new Error('只有房主能改起始分数')
  assertNotSettling(room)
  room.startScore = normalizeStartScore(startScore)
  room.updatedAt = Date.now()
  await saveRoom(room)
  return room
}

async function rename({ roomId, operatorId, playerId, nickname }) {
  const room = assertRoom(await loadRoom(roomId))
  const op = playerOf(room, operatorId)
  if (playerId !== operatorId && room.hostId !== op.playerId) throw new Error('只能改自己的名字')
  const p = room.players[playerId]
  if (!p) throw new Error('该玩家不存在')
  p.nickname = String(nickname || '').trim().slice(0, 8) || p.nickname
  room.updatedAt = Date.now()
  await saveRoom(room)
  return room
}

async function kick({ roomId, hostId, targetId }) {
  const room = assertRoom(await loadRoom(roomId))
  if (room.hostId !== hostId) throw new Error('只有房主能踢人')
  assertNotSettling(room)
  const p = room.players[targetId]
  if (!p) throw new Error('该玩家不存在')
  if (targetId === hostId) throw new Error('不能踢自己')
  if (p.score !== room.startScore) throw new Error('该玩家已参与给分，请先结算再处理')
  delete room.players[targetId]
  room.order = room.order.filter(id => id !== targetId)
  room.updatedAt = Date.now()
  await saveRoom(room)
  return room
}

// 结算明细计算（同步）：按最终分差生成转账明细
function buildSettlement(room) {
  const base = room.startScore
  const players = room.order.map(id => room.players[id]).filter(Boolean)
  const netSum = players.reduce((s, p) => s + (p.score - base), 0)
  const list = players
    .map(p => ({ id: p.playerId, nickname: p.nickname, score: p.score, net: p.score - base }))
    .sort((a, b) => b.net - a.net)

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
    list,
    pairs,
    netSum,
    settledAt: now,
    duration: now - (room.startedAt || room.createdAt),
  }
}

// 发起结算（房主）：进入「待确认」，任意一名其他玩家确认后才真正结算
async function requestSettle({ roomId, hostId }) {
  const room = assertRoom(await loadRoom(roomId))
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
  room.updatedAt = Date.now()
  await saveRoom(room)
  return room
}

// 确认结算（任意一名非房主成员）：确认后立即结算
async function confirmSettle({ roomId, playerId }) {
  const room = assertRoom(await loadRoom(roomId))
  if (!room.pendingSettlement) throw new Error('房主还没发起结算')
  playerOf(room, playerId)
  if (playerId === room.hostId) throw new Error('需要其他玩家确认，房主不能自己确认')

  const settlement = buildSettlement(room)
  room.settlement = settlement
  room.status = 'settled'
  room.settledAt = settlement.settledAt
  room.pendingSettlement = null
  room.updatedAt = Date.now()
  await saveRoom(room)
  return { room, settlement }
}

// 撤回结算：房主撤回，或玩家点「稍后」撤回本次请求
async function cancelSettle({ roomId, playerId }) {
  const room = assertRoom(await loadRoom(roomId))
  playerOf(room, playerId)
  if (!room.pendingSettlement) throw new Error('当前没有待确认的结算')
  room.pendingSettlement = null
  room.updatedAt = Date.now()
  await saveRoom(room)
  return room
}

async function restart({ roomId, hostId }) {
  const room = assertRoom(await loadRoom(roomId))
  if (room.hostId !== hostId) throw new Error('只有房主能再来一局')
  room.order.forEach(id => {
    if (room.players[id]) room.players[id].score = room.startScore
  })
  room.status = 'playing'
  room.startedAt = Date.now()
  room.records = []
  room.settlement = null
  room.settledAt = null
  room.updatedAt = Date.now()
  await saveRoom(room)
  return room
}

async function leave({ roomId, playerId }) {
  const room = assertRoom(await loadRoom(roomId))
  if (!room.players[playerId]) throw new Error('你不是该房间成员')
  assertNotSettling(room)
  if (room.hostId === playerId) {
    if (room.status === 'playing') throw new Error('游戏进行中，请先结算再结束房间')
    room.status = 'ended'
    room.endedAt = Date.now()
  } else {
    const hasScore = Object.values(room.players).some(p => p.score !== room.startScore)
    if (hasScore) throw new Error('游戏中请让房主先结算')
    delete room.players[playerId]
    room.order = room.order.filter(id => id !== playerId)
  }
  room.updatedAt = Date.now()
  await saveRoom(room)
  return room
}

// ---------- 入口 ----------
exports.main = async (event = {}) => {
  const { action, ...params } = event
  try {
    const handlers = { create, join, get, start, give, reverse, updateStart, rename, kick, requestSettle, confirmSettle, cancelSettle, restart, leave }
    const fn = handlers[action]
    if (!fn) return fail('未知动作: ' + action)
    return ok(await fn(params))
  } catch (e) {
    return fail(e.message || '服务器错误')
  }
}