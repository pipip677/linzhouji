// 麻将记账 · 核心逻辑自测（Node 环境跑 mock 服务）
// 运行：tests/run.sh 或手动执行 esbuild 打包后 node 本文件
import './setup-uni.mjs'
const api = await import('../.tmp/mock-bundle.mjs')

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
// 切换"当前设备身份"（原 mock 每次调用都读 storage，无缓存）
function setIdentity(id, nickname) {
  globalThis.__uniStore.set('mj:v1:identity', JSON.stringify({ playerId: id, nickname }))
}
const zeroSum = room => room.order.reduce((s, id) => s + room.players[id].score, 0) === room.order.length * 100

// ---------- 1. 创建房间 ----------
setIdentity('u_a', '东风')
const host = await api.createRoom({ nickname: '东风', capacity: 4, startScore: 100 })
const roomId = host.room.roomId
eq(host.player.score, 100, '房主起始 100 分')
eq(Object.keys(host.room.players).length, 1, '创建后 1 人')
eq(host.room.status, 'waiting', '状态 waiting')

// ---------- 2. 加入 ----------
setIdentity('u_b', '南风')
let room = (await api.joinRoom({ roomId, nickname: '南风' })).room
eq(room.order.length, 2, '2 人')
setIdentity('u_c', '西风')
await api.joinRoom({ roomId, nickname: '西风' })
setIdentity('u_d', '北风')
room = (await api.joinRoom({ roomId, nickname: '北风' })).room
eq(room.order.length, 4, '4 人')
eq(room.players.u_d.score, 100, '新成员起始 100 分')

let threw = false
try {
  setIdentity('u_x', '多一人')
  await api.joinRoom({ roomId, nickname: '多一人' })
} catch (e) {
  threw = true
}
assert(threw, '满员不能加入')

// ---------- 3. 开局 ----------
await api.startRoom({ roomId, hostId: 'u_a' })
room = await api.getRoom(roomId)
eq(room.status, 'playing', '开局后 playing')

// ---------- 4. 给分 ----------
room = (await api.givePoints({ roomId, fromId: 'u_a', toId: 'u_b', amount: 20, type: 'normal' })).room
eq(room.players.u_a.score, 80, 'A 给 20 后 80')
eq(room.players.u_b.score, 120, 'B 收 20 后 120')
assert(zeroSum(room), '给分后零和')
eq(room.records.length, 1, '流水 1 笔')

room = (await api.givePoints({ roomId, fromId: 'u_c', toId: 'u_d', amount: 50, type: 'dragon' })).room
eq(room.records[1].type, 'dragon', '龙记录类型')
eq(room.players.u_c.score, 50, 'C 龙给 50 后 50')
eq(room.players.u_d.score, 150, 'D 龙收 50 后 150')
assert(zeroSum(room), '龙给分后仍零和')

threw = false
try { await api.givePoints({ roomId, fromId: 'u_a', toId: 'u_a', amount: 10 }) } catch (e) { threw = true }
assert(threw, '不能给自己转分')
threw = false
try { await api.givePoints({ roomId, fromId: 'u_a', toId: 'u_b', amount: 0 }) } catch (e) { threw = true }
assert(threw, '0 分非法')
threw = false
try { await api.givePoints({ roomId, fromId: 'u_a', toId: 'u_b', amount: 3.5 }) } catch (e) { threw = true }
assert(threw, '小数分非法')
eq(room.records.length, 2, '非法操作不产生流水')

// ---------- 5. 反向冲正 ----------
room = (await api.reverseTransfer({ roomId, playerId: 'u_d', recordId: room.records[1].id })).room
eq(room.players.u_c.score, 100, '冲正后 C 回 100')
eq(room.players.u_d.score, 100, '冲正后 D 回 100')
eq(room.records[2].reverseOf, room.records[1].id, '冲正记录关联原记录')
assert(zeroSum(room), '冲正后零和')

threw = false
try { await api.reverseTransfer({ roomId, playerId: 'u_d', recordId: room.records[1].id }) } catch (e) { threw = true }
assert(threw, '已冲正的记录不能再冲')
threw = false
try { await api.reverseTransfer({ roomId, playerId: 'u_a', recordId: room.records[0].id }) } catch (e) { threw = true }
assert(threw, '非原收款人不能冲正')

// ---------- 6. 踢人 ----------
threw = false
try { await api.kickPlayer({ roomId, hostId: 'u_a', targetId: 'u_b' }) } catch (e) { threw = true }
assert(threw, '已参与给分不能被踢')

// ---------- 7. 改名：成员只能改自己，房主可改他人 ----------
room = await api.renamePlayer({ roomId, operatorId: 'u_b', playerId: 'u_b', nickname: '南风改' })
eq(room.players.u_b.nickname, '南风改', '成员可以改自己的昵称')
threw = false
try { await api.renamePlayer({ roomId, operatorId: 'u_b', playerId: 'u_c', nickname: '乱改' }) } catch (e) { threw = true }
assert(threw, '成员不能改别人的昵称')
room = await api.renamePlayer({ roomId, operatorId: 'u_a', playerId: 'u_b', nickname: '南风' })
eq(room.players.u_b.nickname, '南风', '房主可以把成员昵称改回来')
room = await api.renamePlayer({ roomId, operatorId: 'u_b', playerId: 'u_b', nickname: '   ' })
eq(room.players.u_b.nickname, '南风', '空昵称不覆盖原昵称')

// ---------- 8. 结算：房主发起 + 任意一名玩家确认 ----------
threw = false
try { await api.requestSettle({ roomId, hostId: 'u_b' }) } catch (e) { threw = true }
assert(threw, '非房主不能发起结算')

room = await api.requestSettle({ roomId, hostId: 'u_a' })
assert(!!room.pendingSettlement, '发起后进入待确认状态')
eq(room.pendingSettlement.preview.pairs.length, 1, '待确认预览含 1 笔转账')

threw = false
try { await api.givePoints({ roomId, fromId: 'u_a', toId: 'u_b', amount: 5 }) } catch (e) { threw = true }
assert(threw, '待确认期间不能记分')
threw = false
try { await api.kickPlayer({ roomId, hostId: 'u_a', targetId: 'u_c' }) } catch (e) { threw = true }
assert(threw, '待确认期间不能踢人')
threw = false
try { await api.confirmSettle({ roomId, playerId: 'u_a' }) } catch (e) { threw = true }
assert(threw, '房主不能替玩家确认')

room = await api.cancelSettle({ roomId, playerId: 'u_b' })
eq(room.pendingSettlement, null, '玩家点「稍后」撤回请求，回到记账')
room = await api.requestSettle({ roomId, hostId: 'u_a' })
room = await api.cancelSettle({ roomId, playerId: 'u_a' })
eq(room.pendingSettlement, null, '房主可撤回结算')
room = await api.requestSettle({ roomId, hostId: 'u_a' })
const confirmed = await api.confirmSettle({ roomId, playerId: 'u_b' })
room = confirmed.room
const s = confirmed.settlement
eq(room.status, 'settled', '玩家确认后结算生效')
eq(s.netSum, 0, '零和校验通过')
eq(s.startScore, 100, '结算记录起始分 100')
let pos = 0
let neg = 0
s.list.forEach(x => (x.net > 0 ? (pos += x.net) : (neg += x.net)))
eq(pos, -neg, '总赢 = 总输')
// 此时 A=80 B=120 C=100 D=100 → 唯一一笔：东风(输 20) → 南风(赢 20)
if (s.pairs.length === 1) {
  eq(s.pairs[0].points, 20, '唯一转账 20 分')
  eq(s.pairs[0].payer.nickname, '东风', '付款人 = 净输家')
  eq(s.pairs[0].payee.nickname, '南风', '收款人 = 净赢家')
} else {
  assert(false, '本场景应恰好 1 笔转账')
}

// ---------- 9. 再来一局 ----------
room = await api.restartRoom({ roomId, hostId: 'u_a' })
eq(room.status, 'playing', '再来一局后 playing')
eq(room.records.length, 0, '流水清空')
assert(room.order.every(id => room.players[id].score === room.startScore), '分数重置到起始分')
eq(room.settlement, null, '结算数据清空')

// ---------- 10. 5 人局 + 自定义起始分 ----------
setIdentity('u_a', '东东')
const r5 = (await api.createRoom({ nickname: '东东', capacity: 5, startScore: 50 })).room
eq(r5.startScore, 50, '自定义起始分 50')
eq(r5.players.u_a.score, 50, '房主起始分也为 50')
setIdentity('u_b', '南南')
const j5 = await api.joinRoom({ roomId: r5.roomId, nickname: '南南' })
eq(j5.room.players.u_b.score, 50, '加入者起始分 50')
setIdentity('u_c', '西西')
await api.joinRoom({ roomId: r5.roomId, nickname: '西西' })
setIdentity('u_d', '北北')
await api.joinRoom({ roomId: r5.roomId, nickname: '北北' })
setIdentity('u_e', '中中')
await api.joinRoom({ roomId: r5.roomId, nickname: '中中' })
await api.startRoom({ roomId: r5.roomId, hostId: 'u_a' })
await api.givePoints({ roomId: r5.roomId, fromId: 'u_b', toId: 'u_a', amount: 33 })
await api.givePoints({ roomId: r5.roomId, fromId: 'u_c', toId: 'u_a', amount: 28 })
await api.givePoints({ roomId: r5.roomId, fromId: 'u_d', toId: 'u_b', amount: 41 })
await api.givePoints({ roomId: r5.roomId, fromId: 'u_e', toId: 'u_d', amount: 12 })
await api.requestSettle({ roomId: r5.roomId, hostId: 'u_a' })
const s5 = (await api.confirmSettle({ roomId: r5.roomId, playerId: 'u_e' })).settlement
eq(s5.netSum, 0, '5 人局零和')
let p5points = 0
s5.pairs.forEach(p => {
  p5points += p.points
  assert(Number.isInteger(p.points), `转账分为整数：${p.points}`)
})
const totalNeg = s5.list.filter(x => x.net < 0).reduce((a, x) => a - x.net, 0)
eq(p5points, totalNeg, '5 人局转账分总额 = 输家净输合计')
const a5 = s5.list.find(x => x.nickname === '东东')
eq(a5.net, 61, '东东净值 +61（33+28 收到）')
eq(a5.score, 111, '东东最终分 111（起始 50）')

console.log(`\n结果：${passed} 项通过，${failed} 项失败`)
if (failed > 0) process.exit(1)
console.log('✅ 全部通过')