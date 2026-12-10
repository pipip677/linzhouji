// 云函数逻辑单测：注入内存版 uniCloud 数据库，验证 room 云函数真实行为
import { createRequire } from 'node:module'
const require = createRequire(import.meta.url)

const docs = new Map()
const db = {
  collection: name => ({
    doc: id => ({
      get: async () => (docs.has(id) ? { data: [docs.get(id)] } : { data: [] }),
      set: async v => {
        docs.set(id, JSON.parse(JSON.stringify(v)))
        return { id }
      },
    }),
  }),
}
globalThis.uniCloud = { database: () => db }

const mod = require('../.tmp/mj-room-cloud.cjs')
const call = (action, params = {}) => mod.main({ action, ...params })

let passed = 0
let failed = 0
function assert(cond, msg) {
  if (cond) passed++
  else {
    failed++
    console.error('  ✘', msg)
  }
}
function eq(a, b, msg) {
  assert(a === b, `${msg}：期望 ${b}，实际 ${a}`)
}
const zeroSum = room => room.order.reduce((s, id) => s + room.players[id].score, 0) === room.order.length * 100

// ---------- 创建 + 加入 ----------
const created = await call('create', { playerId: 'u_a', nickname: '东风', capacity: 4, startScore: 100 })
const roomId = created.data.room.roomId
eq(created.data.player.score, 100, '房主起始 100')
eq(created.data.room.startScore, 100, '房间起始分 100')
eq(created.data.room.order.length, 1, '1 人')

await call('join', { roomId, playerId: 'u_b', nickname: '南风' })
await call('join', { roomId, playerId: 'u_c', nickname: '西风' })
await call('join', { roomId, playerId: 'u_d', nickname: '北风' })
eq((await call('get', { roomId })).data.order.length, 4, '4 人')

let r = await call('join', { roomId, playerId: 'u_x', nickname: '挤' })
eq(r.code, -1, '满员拒绝加入')

// ---------- 开局 + 给分 ----------
await call('start', { roomId, hostId: 'u_a' })
let room = (await call('give', { roomId, fromId: 'u_a', toId: 'u_b', amount: 20, type: 'normal' })).data.room
eq(room.players.u_a.score, 80, 'A 给 20 → 80')
eq(room.players.u_b.score, 120, 'B 收 20 → 120')
assert(zeroSum(room), '零和')

room = (await call('give', { roomId, fromId: 'u_c', toId: 'u_d', amount: 50, type: 'dragon' })).data.room
eq(room.records[1].type, 'dragon', '龙记录')
eq(room.players.u_d.score, 150, 'D 收龙 50 → 150')

r = await call('give', { roomId, fromId: 'u_a', toId: 'u_b', amount: 3.5 })
eq(r.code, -1, '小数分被拒')
r = await call('give', { roomId, fromId: 'u_a', toId: 'u_a', amount: 10 })
eq(r.code, -1, '不能给自己转分')

// ---------- 冲正 ----------
room = (await call('reverse', { roomId, playerId: 'u_d', recordId: room.records[1].id })).data.room
eq(room.players.u_c.score, 100, '冲正后 C 回 100')
eq(room.players.u_d.score, 100, '冲正后 D 回 100')
eq(room.records[2].reverseOf, room.records[1].id, '冲正关联原记录')
assert(zeroSum(room), '冲正后零和')
r = await call('reverse', { roomId, playerId: 'u_d', recordId: room.records[1].id })
eq(r.code, -1, '已冲正不能再冲')
r = await call('reverse', { roomId, playerId: 'u_a', recordId: room.records[0].id })
eq(r.code, -1, '非原收款人不能冲')

// ---------- 改名权限 ----------
room = (await call('rename', { roomId, operatorId: 'u_b', playerId: 'u_b', nickname: '南风改' })).data
eq(room.players.u_b.nickname, '南风改', '成员可改自己昵称')
r = await call('rename', { roomId, operatorId: 'u_b', playerId: 'u_c', nickname: '乱改' })
eq(r.code, -1, '成员不能改他人昵称')
room = (await call('rename', { roomId, operatorId: 'u_a', playerId: 'u_b', nickname: '南风' })).data
eq(room.players.u_b.nickname, '南风', '房主可改他人昵称')
room = (await call('rename', { roomId, operatorId: 'u_b', playerId: 'u_b', nickname: '   ' })).data
eq(room.players.u_b.nickname, '南风', '空昵称不覆盖原昵称')

// ---------- 结算：房主发起 + 任意一名玩家确认 ----------
r = await call('requestSettle', { roomId, hostId: 'u_b' })
eq(r.code, -1, '非房主不能发起结算')
const requested = (await call('requestSettle', { roomId, hostId: 'u_a' })).data
assert(!!requested.pendingSettlement, '发起后进入待确认')
eq(requested.pendingSettlement.preview.pairs.length, 1, '预览含 1 笔转账')
r = await call('give', { roomId, fromId: 'u_a', toId: 'u_b', amount: 5 })
eq(r.code, -1, '待确认期间不能记分')
r = await call('confirmSettle', { roomId, playerId: 'u_a' })
eq(r.code, -1, '房主不能替玩家确认')
const deferred = (await call('cancelSettle', { roomId, playerId: 'u_b' })).data
eq(deferred.pendingSettlement, null, '玩家「稍后」撤回请求')
await call('requestSettle', { roomId, hostId: 'u_a' })
const cancelled = (await call('cancelSettle', { roomId, playerId: 'u_a' })).data
eq(cancelled.pendingSettlement, null, '房主可撤回结算')
await call('requestSettle', { roomId, hostId: 'u_a' })
const settled = (await call('confirmSettle', { roomId, playerId: 'u_b' })).data
const s = settled.settlement
eq(s.netSum, 0, '零和校验')
eq(settled.room.status, 'settled', '状态 settled')
eq(s.startScore, 100, '结算记录起始分')
eq(s.pairs.length, 1, '恰好一笔（东风→南风 20 分）')
eq(s.pairs[0].points, 20, '转账 20 分')
eq(s.pairs[0].payer.nickname, '东风', '付款人 = 净输家')
eq(s.pairs[0].payee.nickname, '南风', '收款人 = 净赢家')

// ---------- 再来一局 + 5 人自定义起始分 ----------
room = (await call('restart', { roomId, hostId: 'u_a' })).data
eq(room.status, 'playing', '再来一局 playing')
eq(room.records.length, 0, '流水清空')
assert(room.order.every(id => room.players[id].score === room.startScore), '分数重置到起始分')

const c5 = (await call('create', { playerId: 'u_a', nickname: '东东', capacity: 5, startScore: 50 })).data
const r5 = c5.room
eq(r5.startScore, 50, '自定义起始分 50')
await call('join', { roomId: r5.roomId, playerId: 'u_b', nickname: '南南' })
await call('join', { roomId: r5.roomId, playerId: 'u_c', nickname: '西西' })
await call('join', { roomId: r5.roomId, playerId: 'u_d', nickname: '北北' })
await call('join', { roomId: r5.roomId, playerId: 'u_e', nickname: '中中' })
eq((await call('get', { roomId: r5.roomId })).data.players.u_e.score, 50, '加入者起始分 50')
await call('start', { roomId: r5.roomId, hostId: 'u_a' })
await call('give', { roomId: r5.roomId, fromId: 'u_b', toId: 'u_a', amount: 33 })
await call('give', { roomId: r5.roomId, fromId: 'u_c', toId: 'u_a', amount: 28 })
await call('give', { roomId: r5.roomId, fromId: 'u_d', toId: 'u_b', amount: 41 })
await call('give', { roomId: r5.roomId, fromId: 'u_e', toId: 'u_d', amount: 12 })
await call('requestSettle', { roomId: r5.roomId, hostId: 'u_a' })
const s5 = (await call('confirmSettle', { roomId: r5.roomId, playerId: 'u_d' })).data.settlement
eq(s5.netSum, 0, '5 人局零和')
const a5 = s5.list.find(x => x.nickname === '东东')
eq(a5.net, 61, '东东净 +61')
eq(a5.score, 111, '东东最终分 111（起始 50）')

// ---------- 未知动作/异常 ----------
eq((await call('nope')).code, -1, '未知动作返回错误')

console.log(`\n[cloud] 结果：${passed} 项通过，${failed} 项失败`)
if (failed > 0) process.exit(1)
console.log('✅ 云函数全部通过')