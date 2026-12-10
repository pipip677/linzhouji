// ============================================================
// uniCloud 适配器（真后端）
// 与 mock 完全同名同参，页面无需感知切换：
//   api/index.js 中把 USE_CLOUD 改为 true 后全局生效。
// 前置条件（见 README「接入 uniCloud」）：
//   1. HBuilderX 关联 uniCloud 云空间（腾讯云 TCB）
//   2. 创建集合 mj_rooms（或用 database/db_init.json 初始化）
//   3. 上传/部署云函数 room
// ============================================================
import { uid } from '@/utils/uid'
import { randomNickname } from '@/utils/names'

const FUNC = 'room'
const PREFIX = 'mj:v1:'
const KEY_IDENTITY = PREFIX + 'identity'
const KEY_ACTIVE = PREFIX + 'activeRoom'

// H5 下身份/活动房间按标签页隔离（sessionStorage），其他平台回退 uni 存储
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

// ---------- 身份 ----------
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

// ---------- 云函数调用 ----------
async function call(action, params = {}) {
  if (typeof uniCloud === 'undefined') {
    throw new Error('uniCloud 未配置：请按 README 关联云空间并部署云函数 room')
  }
  const res = await uniCloud.callFunction({ name: FUNC, data: { action, ...params } })
  const r = res && res.result
  if (!r || r.code !== 0) throw new Error((r && r.message) || '云函数调用失败')
  return r.data
}

// ---------- 业务动作（签名与 mock 一致） ----------
export async function createRoom({ nickname, capacity = 4, startScore = 100 }) {
  const me = getIdentity()
  const data = await call('create', { playerId: me.playerId, nickname, capacity, startScore, avatar: me.avatar || '' })
  setActiveRoomId(data.room.roomId)
  return data
}

export async function joinRoom({ roomId, nickname }) {
  const me = getIdentity()
  const data = await call('join', { roomId, playerId: me.playerId, nickname, avatar: me.avatar || '' })
  setActiveRoomId(data.room.roomId)
  return data
}

export async function getRoom(roomId) {
  return call('get', { roomId })
}

export async function startRoom({ roomId, hostId }) {
  return call('start', { roomId, hostId })
}

export async function givePoints({ roomId, fromId, toId, amount, type = 'normal' }) {
  return call('give', { roomId, fromId, toId, amount, type })
}

export async function reverseTransfer({ roomId, playerId, recordId }) {
  return call('reverse', { roomId, playerId, recordId })
}

export async function updateStartScore({ roomId, hostId, startScore }) {
  return call('updateStart', { roomId, hostId, startScore })
}

export async function renamePlayer({ roomId, operatorId, playerId, nickname }) {
  return call('rename', { roomId, operatorId, playerId, nickname })
}

export async function kickPlayer({ roomId, hostId, targetId }) {
  return call('kick', { roomId, hostId, targetId })
}

export async function requestSettle({ roomId, hostId }) {
  return call('requestSettle', { roomId, hostId })
}

export async function confirmSettle({ roomId, playerId }) {
  return call('confirmSettle', { roomId, playerId })
}

export async function cancelSettle({ roomId, playerId }) {
  return call('cancelSettle', { roomId, playerId })
}

export async function restartRoom({ roomId, hostId }) {
  return call('restart', { roomId, hostId })
}

export async function leaveRoom({ roomId, playerId }) {
  const data = await call('leave', { roomId, playerId })
  setActiveRoomId('')
  return data
}

export async function archiveRoom() {
  // 云端房间保留在数据库中，无需本地归档
}

// 轮询间隔（云端同样采用短轮询，简单可靠）
export const pollInterval = 1500