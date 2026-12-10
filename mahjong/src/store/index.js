// 全局响应式状态：身份 + 当前房间快照 + 特效/通知事件
import { reactive } from 'vue'
import * as api from '@/api'

export const store = reactive({
  // 当前标签页玩家身份 { playerId, nickname }
  me: api.getIdentity(),
  // 当前打开的房间快照（由房间页轮询更新）
  room: null,
  // 最近收到一条「龙」转账时触发全屏特效
  dragon: null, // { fromName, amount }
  // 最近收到一笔普通转账（用于到账通知）
  notice: null, // { fromName, amount, isDragon, ts }
})

export function playDragon(e) {
  store.dragon = { fromName: e.fromName, amount: e.amount, ts: Date.now() }
}

export function pushNotice(e) {
  store.notice = { fromName: e.fromName, amount: e.amount, isDragon: e.type === 'dragon', ts: Date.now() }
}

// 调试用：暴露给测试脚本检查
// eslint-disable-next-line no-undef
if (typeof window !== 'undefined' && typeof window.__mjStore === 'undefined') {
  window.__mjStore = store
}