// 端到端冒烟：CDP 驱动无头 Chrome，验证 房间页渲染 / 龙特效触发 / 结算页渲染 / 无 JS 报错
// 运行：node tests/cdp-check.mjs（需 dev server 已在 http://localhost:5173 运行）
import { spawn } from 'node:child_process'
import { rmSync } from 'node:fs'

const CHROME = 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe'
const PORT = 9333
const APP = 'http://localhost:5173/'
const PROFILE = 'D:\\my\\mj\\.tmp\\cdp-profile-e2e'
let assertFail = 0

function check(cond, msg) {
  console.log((cond ? '  ✔' : '  ✘') + ' ' + msg)
  if (!cond) assertFail++
}
const sleep = ms => new Promise(r => setTimeout(r, ms))

// ---------- 启动 Chrome（先清空 profile，避免会话恢复污染） ----------
rmSync(PROFILE, { recursive: true, force: true })
async function waitFor(exprJs, timeoutMs, label) {
  const t0 = Date.now()
  while (Date.now() - t0 < timeoutMs) {
    const ok = await evalJs(exprJs)
    if (ok) return
    await sleep(250)
  }
  const diag = await evalJs(`JSON.stringify({
    hash: location.hash,
    pages: [...document.querySelectorAll('uni-page')].map(p => p.getAttribute('data-page')),
    loading: !!document.querySelector('.loading'),
    room: !!document.querySelector('.room'),
    sessionActive: sessionStorage.getItem('mj:v1:activeRoom'),
    sessionIdent: sessionStorage.getItem('mj:v1:identity'),
    localRooms: Object.keys(JSON.parse(localStorage.getItem('mj:v1:rooms') || '{}')),
    body: document.body.innerText.slice(0, 120)
  })`)
  console.log('  [timeout diag]', diag)
  if (logs.length) console.log('  [page logs]', logs.slice(0, 20).join(' | '))
  if (errors.length) console.log('  [page errors]', errors.slice(0, 8).join(' | '))
  throw new Error('等待超时: ' + label)
}

// ---------- 启动 Chrome ----------
const chrome = spawn(CHROME, [
  '--headless=new', '--disable-gpu', '--no-sandbox',
  `--remote-debugging-port=${PORT}`,
  `--user-data-dir=${PROFILE}`,
  'about:blank',
], { stdio: 'ignore' })

chrome.on('exit', code => console.log('chrome exited:', code))

async function getWs() {
  for (let i = 0; i < 60; i++) {
    try {
      const res = await fetch(`http://127.0.0.1:${PORT}/json/list`, { signal: AbortSignal.timeout(1500) })
      const list = await res.json()
      const page = list.find(x => x.type === 'page')
      if (page && page.webSocketDebuggerUrl) return page.webSocketDebuggerUrl
    } catch (e) {
      /* retry */
    }
    await sleep(400)
  }
  throw new Error('无法连接 Chrome CDP')
}

const wsUrl = await getWs()
const ws = new WebSocket(wsUrl)
await new Promise((onopen, onerr) => { ws.onopen = onopen; ws.onerror = onerr })

let msgId = 0
const pending = new Map()
const errors = []
const logs = []
ws.onmessage = ev => {
  const m = JSON.parse(ev.data)
  if (m.id && pending.has(m.id)) {
    pending.get(m.id)(m)
    pending.delete(m.id)
  } else if (m.method === 'Runtime.exceptionThrown') {
    errors.push('exception: ' + (m.params.exceptionDetails?.exception?.description || m.params.exceptionDetails?.text))
  } else if (m.method === 'Log.entryAdded' && m.params.entry.level === 'error' && m.params.entry.text.indexOf('Failed to load resource') < 0) {
    errors.push('console.error: ' + m.params.entry.text)
  } else if (m.method === 'Runtime.consoleAPICalled') {
    const type = m.params.type
    const txt = (m.params.args || []).map(a => a.value ?? a.description ?? '').join(' ').slice(0, 300)
    if (type === 'error') errors.push('console.error: ' + txt)
    else if (type === 'log' || type === 'info') logs.push(type + ': ' + txt)
  }
}

function cmd(method, params = {}) {
  return new Promise(resolve => {
    const id = ++msgId
    pending.set(id, resolve)
    ws.send(JSON.stringify({ id, method, params }))
  })
}
async function evalJs(expr, awaitPromise = false) {
  const r = await cmd('Runtime.evaluate', { expression: expr, returnByValue: true, awaitPromise })
  if (r.result?.exceptionDetails) throw new Error('evaluate 失败: ' + JSON.stringify(r.result.exceptionDetails.exception?.description || r.result.exceptionDetails.text))
  return r.result?.result?.value
}
async function nav(url) {
  await cmd('Page.navigate', { url })
  await sleep(1600)
}

try {
  await cmd('Runtime.enable')
  await cmd('Log.enable')
  await cmd('Page.enable')

  // ---------- 准备数据：4 人局，已有两笔流水（含一笔龙） ----------
  const seed = `
    (function () {
      const now = Date.now()
      const room = {
        roomId: 'TEST', hostId: 'u_a', capacity: 4, startScore: 100, status: 'playing',
        players: {
          u_a: { playerId: 'u_a', nickname: '东风', score: 170, joinedAt: now, isHost: true },
          u_b: { playerId: 'u_b', nickname: '南风', score: 80, joinedAt: now, isHost: false },
          u_c: { playerId: 'u_c', nickname: '西风', score: 100, joinedAt: now, isHost: false },
          u_d: { playerId: 'u_d', nickname: '北风', score: 50, joinedAt: now, isHost: false }
        },
        order: ['u_a', 'u_b', 'u_c', 'u_d'],
        records: [
          { id: 'r_asdf1', roomId: 'TEST', from: 'u_b', fromName: '南风', to: 'u_a', toName: '东风', amount: 20, type: 'normal', reverseOf: null, ts: now - 300000 },
          { id: 'r_asdf2', roomId: 'TEST', from: 'u_c', fromName: '西风', to: 'u_a', toName: '东风', amount: 50, type: 'dragon', reverseOf: null, ts: now - 120000 }
        ],
        startedAt: now - 3600000, settledAt: null, settlement: null, createdAt: now - 3600000
      }
      sessionStorage.setItem('mj:v1:identity', JSON.stringify({ playerId: 'u_a', nickname: '东风' }))
      sessionStorage.setItem('mj:v1:activeRoom', 'TEST')
      localStorage.setItem('mj:v1:rooms', JSON.stringify({ TEST: room }))
      if (window.__mjStore) window.__mjStore.me = { playerId: 'u_a', nickname: '东风' }
      return 'seeded'
    })()
  `
  await cmd('Page.navigate', { url: APP })
  await waitFor(`!!document.querySelector('#app .home')`, 30000, '等待应用挂载/首页渲染')

  await evalJs(seed)
  await evalJs(`uni.navigateTo({ url: '/pages/room/index' }); true`)
  await waitFor(`!!document.querySelector('.room')`, 20000, '进入房间页')

  const body1 = await evalJs('document.body.innerText')
  check(body1.includes('房间 TEST') || body1.includes('TEST'), '房间页显示房间号')
  check(body1.includes('东风') && body1.includes('南风') && body1.includes('西风') && body1.includes('北风'), '房间页显示 4 名玩家')
  check((await evalJs(`(document.querySelector('.score-bar .score-val') || {}).innerText`)) === '170', '卡片上方显示我的 170 分')
  check(!(await evalJs(`[...document.querySelectorAll('.pcard')].some(e => e.innerText.includes('170'))`)), '玩家卡片上不再显示分数')
  check(body1.includes('流水') && body1.includes('2 笔'), '流水区显示 2 笔')
  check(body1.includes('🐉') || body1.includes('龙'), '流水里龙标记可见')
  check(!(await evalJs(`!!document.querySelector('.fab')`)), '右下角给分键已移除')

  // ---------- 模拟另一标签页给我转「龙」分，应触发全屏特效 ----------
  const transfer = `
    (function () {
      const rooms = JSON.parse(localStorage.getItem('mj:v1:rooms'))
      const room = rooms.TEST
      room.players.u_a.score = 180
      room.players.u_d.score = 40
      room.records.push({ id: 'r_new_dragon', roomId: 'TEST', from: 'u_d', fromName: '北风', to: 'u_a', toName: '东风', amount: 10, type: 'dragon', reverseOf: null, ts: Date.now() })
      localStorage.setItem('mj:v1:rooms', JSON.stringify(rooms))
      return 'transferred'
    })()
  `
  await evalJs(transfer)
  await sleep(2400) // 等待 1.5s 轮询 + 特效播放
  const body2 = await evalJs('document.body.innerText')
  check(body2.includes('龍'), '收到龙分后全屏特效出现（龍）')
  check(body2.includes('+10'), '特效显示 +10 分')

  // ---------- 结算页 ----------
  const settle = `
    (function () {
      const rooms = JSON.parse(localStorage.getItem('mj:v1:rooms'))
      const room = rooms.TEST
      room.status = 'settled'
      room.settledAt = Date.now()
      room.settlement = {
        roomId: 'TEST', startScore: 100,
        list: [
          { id: 'u_a', nickname: '东风', score: 180, net: 80 },
          { id: 'u_b', nickname: '南风', score: 80, net: -20 },
          { id: 'u_c', nickname: '西风', score: 100, net: 0 },
          { id: 'u_d', nickname: '北风', score: 40, net: -60 }
        ],
        pairs: [
          { payer: { id: 'u_d', nickname: '北风' }, payee: { id: 'u_a', nickname: '东风' }, points: 60 },
          { payer: { id: 'u_b', nickname: '南风' }, payee: { id: 'u_a', nickname: '东风' }, points: 20 }
        ],
        netSum: 0, settledAt: Date.now(), duration: 3600000
      }
      localStorage.setItem('mj:v1:rooms', JSON.stringify(rooms))
      uni.navigateTo({ url: '/pages/settle/index' })
      return 'settled'
    })()
  `
  await evalJs(settle)
  await waitFor(`!!document.querySelector('.settle')`, 15000, '进入结算页')
  const body3 = await evalJs('document.body.innerText')
  check(body3.includes('本局结算'), '结算页标题')
  check(body3.includes('转账明细'), '结算页转账明细区')
  check(body3.includes('60 分'), '结算转账明细显示 60 分')
  check(body3.includes('零和校验'), '零和校验显示')

  // ---------- 报错汇总 ----------
  console.log('\nJS 报错：' + (errors.length ? errors.join('\n') : '无'))
  if (errors.length) assertFail++
  console.log(assertFail === 0 ? '\n✅ 端到端冒烟全部通过' : `\n❌ ${assertFail} 项失败`)
} finally {
  try {
    await cmd('Browser.close')
  } catch (e) {
    /* ignore */
  }
  setTimeout(() => chrome.kill(), 300)
  ws.close()
  // 延迟退出，确保 stdout 缓冲刷完
  setTimeout(() => process.exit(assertFail === 0 ? 0 : 1), 200)
}