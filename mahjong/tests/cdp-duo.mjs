// 双标签页真实 UI 流程：A 建房 → B 输房间号加入 → A 开局 → A 给 B 转分(龙) → B 特效+到账 → A 结算
// 与 cdp-check 的区别：全程走真实点击/输入，无 seed 数据
import { spawn } from 'node:child_process'
import { rmSync } from 'node:fs'

const CHROME = 'C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe'
const PORT = 9555
const APP = 'http://localhost:5173/'
const PROFILE = 'D:\\my\\mj\\.tmp\\cdp-profile-duo'
let fail = 0

const check = (cond, msg) => {
  console.log((cond ? '  ✔' : '  ✘') + ' ' + msg)
  if (!cond) fail++
}
const sleep = ms => new Promise(r => setTimeout(r, ms))

rmSync(PROFILE, { recursive: true, force: true })
const chrome = spawn(CHROME, [
  '--headless=new', '--disable-gpu', '--no-sandbox',
  `--remote-debugging-port=${PORT}`,
  `--user-data-dir=${PROFILE}`,
  'about:blank',
], { stdio: 'ignore' })

async function listTargets() {
  const res = await fetch(`http://127.0.0.1:${PORT}/json/list`)
  return res.json()
}

// ---------- 连接两个标签页 ----------
async function attach(wsUrl) {
  const ws = new WebSocket(wsUrl)
  await new Promise((onopen, onerr) => {
    ws.onopen = onopen
    ws.onerror = onerr
  })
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
    } else if (m.method === 'Runtime.consoleAPICalled') {
      const type = m.params.type
      const txt = (m.params.args || []).map(a => a.value ?? a.description ?? '').join(' ').slice(0, 260)
      if (type === 'error') errors.push('console.error: ' + txt)
      else if (type === 'log' || type === 'info') logs.push(type + ': ' + txt)
    }
  }
  const command = (method, params = {}) => new Promise(resolve => {
    const id = ++msgId
    pending.set(id, resolve)
    ws.send(JSON.stringify({ id, method, params }))
  })
  const evalJs = async (expression, awaitPromise = false) => {
    const r = await command('Runtime.evaluate', { expression, returnByValue: true, awaitPromise })
    if (r.result?.exceptionDetails) throw new Error('eval 失败: ' + JSON.stringify(r.result.exceptionDetails.exception?.description || r.result.exceptionDetails.text))
    return r.result?.result?.value
  }
  const waitFor = async (expr, ms, label) => {
    const t0 = Date.now()
    while (Date.now() - t0 < ms) {
      if (await evalJs(expr)) return
      await sleep(250)
    }
    throw new Error('等待超时: ' + label + ' | body=' + JSON.stringify((await evalJs('document.body.innerText')).slice(0, 100)))
  }
  return {
    ws, command, evalJs, waitFor, errors, logs,
    async nav(url) {
      await command('Page.navigate', { url })
    },
  }
}

async function setInput(pg, selector, value) {
  // 原生 setter + input 事件，触发 uni-input 的 v-model
  const ok = await pg.evalJs(`(() => {
    const el = document.querySelector(${JSON.stringify(selector + ' input')})
    if (!el) return 'no-input'
    const setter = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value').set
    setter.call(el, ${JSON.stringify(value)})
    el.dispatchEvent(new Event('input', { bubbles: true }))
    return 'ok:' + el.value
  })()`)
  return ok
}

// 弹窗里的 textarea（uni.showModal 的 editable 模式在 H5 渲染为 uni-modal__textarea）
async function setTextarea(pg, selector, value) {
  const ok = await pg.evalJs(`(() => {
    const el = document.querySelector(${JSON.stringify(selector)})
    if (!el) return 'no-textarea'
    const setter = Object.getOwnPropertyDescriptor(window.HTMLTextAreaElement.prototype, 'value').set
    setter.call(el, ${JSON.stringify(value)})
    el.dispatchEvent(new Event('input', { bubbles: true }))
    return 'ok:' + el.value
  })()`)
  return ok
}

try {
  // 连接初始页（标签页 A），并给它开一个兄弟标签页 B
  await sleep(1500)
  const targets = await listTargets()
  const pageA = targets.find(t => t.type === 'page')
  const A = await attach(pageA.webSocketDebuggerUrl)
  await A.command('Runtime.enable')

  // 打开标签页 B
  let created = null
  try {
    const res = await fetch(`http://127.0.0.1:${PORT}/json/new?about:blank`, { method: 'PUT' })
    created = await res.json()
  } catch (e) {
    const res = await fetch(`http://127.0.0.1:${PORT}/json/new?about:blank`, { method: 'POST' })
    created = await res.json()
  }
  const B = await attach(created.webSocketDebuggerUrl)
  await B.command('Runtime.enable')
  console.log('[duo] 两个标签页已连接')

  // ---------- A：建房 ----------
  await A.nav(APP)
  await A.waitFor(`!!document.querySelector('.home')`, 30000, 'A 首页')
  await setInput(A, '.nick-input', '东风')
  await A.evalJs(`document.querySelector('.mj-btn-gold').click(); true`)
  await A.waitFor(`!!document.querySelector('.room')`, 20000, 'A 进入房间页')
  const roomId = await A.evalJs(`document.querySelector('.rid').innerText.replace(/房间\\s*/, '')`)
  console.log('[duo] 房间号 =', roomId)
  check(/^[A-Z2-9]{4}$/.test(roomId), '生成 4 位房间号')

  // ---------- B：输房间号加入 ----------
  await B.nav(APP)
  await B.waitFor(`!!document.querySelector('.home')`, 30000, 'B 首页')
  await setInput(B, '.nick-input', '阿北')
  await setInput(B, '.join-input', roomId)
  await B.evalJs(`document.querySelector('.join-btn').click(); true`)
  await B.waitFor(`!!document.querySelector('.room')`, 20000, 'B 进入房间页')

  // ---------- A：开局 ----------
  await A.waitFor(`document.querySelector('.waiting') && document.body.innerText.includes('2/4')`, 15000, 'A 看到 2 人')
  await A.evalJs(`document.querySelector('.waiting .mj-btn').click(); true`)
  await A.waitFor(`!!document.querySelector('.pcard')`, 12000, 'A 开局后出现分数面板')
  await B.waitFor(`!!document.querySelector('.pcard')`, 15000, 'B 同步看到分数面板')

  // ---------- A：给 B 转 10 分（龙） ----------
  await A.evalJs(`document.querySelectorAll('.pcard')[1].click(); true`) // 点 B 的卡 → 弹层预选 B
  await A.waitFor(`!!document.querySelector('.sheet')`, 8000, 'A 给分弹层')
  await setInput(A, '.amount-input', '10')
  await A.evalJs(`document.querySelector('.dragon-row').click(); true`) // 勾选龙
  await A.evalJs(`document.querySelector('.confirm').click(); true`)
  await A.waitFor(`!document.querySelector('.sheet')`, 8000, 'A 弹层关闭')
  await sleep(800)
  const aScore = await A.evalJs(`(document.querySelector('.score-bar .score-val') || {}).innerText || ''`)
  console.log('[duo] A 分数 =', aScore)
  check(aScore === '90', 'A 转出后，卡片上方显示自己的分数 90')
  const aCards = await A.evalJs(`[...document.querySelectorAll('.pcard')].map(e => e.innerText).join(' ')`)
  check(!aCards.includes('90'), '玩家卡片上不再显示分数')

  // ---------- B：收龙 → 特效 + 分数（B 视角自己永远在第一位） ----------
  await B.waitFor(`document.body.innerText.includes('龍')`, 15000, 'B 收到龙特效')
  await sleep(500)
  const bScore = await B.evalJs(`(document.querySelector('.score-bar .score-val') || {}).innerText || ''`)
  console.log('[duo] B 视角自己的分数 =', bScore)
  check(bScore === '110', 'B 眼中自己在第一位，收到后 110 分')

  // 别人的分数不显示（B 页面上不应出现 A 的 90 分）
  const bBody = await B.evalJs('document.body.innerText')
  check(!bBody.includes('90'), 'B 的界面看不到 A 的分数')

  // ---------- B：自己改昵称（不是房主也能改） ----------
  await B.evalJs(`document.querySelectorAll('.pcard')[0].click(); true`) // B 视角第一张是自己
  await B.waitFor(`(() => { const el = document.querySelector('.uni-modal__textarea'); return !!el && el.offsetParent !== null })()`, 8000, 'B 打开改名弹窗')
  await setTextarea(B, '.uni-modal__textarea', '阿北北')
  await B.evalJs(`document.querySelector('.uni-modal__btn_primary').click(); true`)
  await B.waitFor(`(() => { const el = document.querySelector('.uni-modal__textarea'); return !el || el.offsetParent === null })()`, 8000, '改名弹窗关闭')
  await B.waitFor(`document.body.innerText.includes('阿北北')`, 8000, 'B 端昵称已更新')
  const bName = await B.evalJs(`document.querySelector('.pcard.me .pname').innerText`)
  check(bName === '阿北北', 'B（成员）可以改自己的昵称')
  await A.waitFor(`document.body.innerText.includes('阿北北')`, 12000, 'A 端同步新昵称')
  const aNames = await A.evalJs(`[...document.querySelectorAll('.pcard .pname')].map(e => e.innerText).join(',')`)
  check(aNames.includes('阿北北'), 'A 端同步到 B 的新昵称')

  // ---------- A：发起结算（需 B 确认） ----------
  await A.evalJs(`document.querySelector('.settle-btn').click(); true`)
  await A.waitFor(`(() => { const el = document.querySelector('.uni-modal__btn_primary'); return !!el && el.offsetParent !== null })()`, 8000, 'A 发起结算弹窗')
  await A.evalJs(`(() => { const btns = [...document.querySelectorAll('.uni-modal__btn_primary')].filter(el => el.offsetParent !== null); btns[btns.length - 1].click(); return true })()`)
  await A.waitFor(`!!document.querySelector('.pending-bar')`, 12000, 'A 看到待确认横幅')
  check(await A.evalJs(`document.body.innerText.includes('结算待确认')`), '房主发起后进入「结算待确认」')

  // ---------- B：先点「稍后」→ 撤回请求，回到记账 ----------
  await B.waitFor(`!!document.querySelector('.later-btn')`, 12000, 'B 看到稍后/确认按钮')
  const bDetail = await B.evalJs(`document.querySelector('.pb-detail').innerText`)
  check(bDetail.includes('10 分'), '待确认横幅显示转账明细 10 分')
  const bOrder = await B.evalJs(`document.querySelector('.settle-actions').innerText.replace(/\\s+/g, ' ').trim()`)
  check(bOrder.indexOf('稍后') === 0 && bOrder.includes('确认结算'), '稍后按钮在确认结算左边')
  await B.evalJs(`document.querySelector('.later-btn').click(); true`)
  await B.waitFor(`!document.querySelector('.pending-bar')`, 12000, 'B 稍后后回到记账')
  check(await B.evalJs(`!document.querySelector('.pending-bar')`), '点「稍后」撤回结算，直接回到记账页面')

  // ---------- A：重新发起结算 ----------
  await A.waitFor(`!document.querySelector('.pending-bar')`, 12000, 'A 端请求已被稍后撤回')
  await A.waitFor(`document.querySelector('.settle-btn').innerText.indexOf('发起结算') >= 0`, 8000, 'A 按钮恢复「发起结算」')
  await A.evalJs(`document.querySelector('.settle-btn').click(); true`)
  await A.waitFor(`(() => { const el = document.querySelector('.uni-modal__btn_primary'); return !!el && el.offsetParent !== null })()`, 8000, 'A 再次发起结算弹窗')
  await A.evalJs(`(() => { const btns = [...document.querySelectorAll('.uni-modal__btn_primary')].filter(el => el.offsetParent !== null); btns[btns.length - 1].click(); return true })()`)
  await A.waitFor(`!!document.querySelector('.pending-bar')`, 12000, 'A 重新发起待确认')

  // ---------- B：确认结算 → 进结算页（直接生效，无二次弹窗） ----------
  await B.waitFor(`!!document.querySelector('.confirm-btn')`, 12000, 'B 再次看到确认按钮')
  await B.evalJs(`document.querySelector('.confirm-btn').click(); true`)
  await B.waitFor(`!!document.querySelector('.settle')`, 15000, 'B 确认后进入结算页')
  check(await B.evalJs(`document.body.innerText.includes('本局结算')`), '确认结算直接生效，无需二次弹窗')

  // ---------- A：看到已结算 → 查看结算页 ----------
  await A.waitFor(`!!document.querySelector('.settled-bar')`, 15000, 'A 看到已结算横幅')
  await A.evalJs(`document.querySelector('.settle-btn').click(); true`)
  await A.waitFor(`!!document.querySelector('.settle')`, 15000, 'A 进入结算页')
  const settleBody = await A.evalJs('document.body.innerText')
  check(settleBody.includes('10 分'), '结算转账明细显示 10 分')
  check(settleBody.includes('零和校验'), '零和校验显示')

  // ---------- 报错汇总 ----------
  const allErrors = [...A.errors, ...B.errors]
  console.log('\nJS 报错：' + (allErrors.length ? allErrors.join('\n') : '无'))
  if (allErrors.length) fail++
  console.log(fail === 0 ? '\n✅ 双标签页全流程通过' : `\n❌ ${fail} 项失败`)
} finally {
  try {
    await A.command('Browser.close')
  } catch (e) {
    /* ignore */
  }
  setTimeout(() => chrome.kill(), 300)
  setTimeout(() => process.exit(fail === 0 ? 0 : 1), 200)
}