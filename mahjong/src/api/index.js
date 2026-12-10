// ============================================================
// API 适配层：页面只 import 本文件的 api，不关心底层是 mock 还是 uniCloud
// 目前开发阶段使用 mock（本地多标签页实时同步）；
// 接入 uniCloud 后把 USE_CLOUD 改为 true 即可（cloud.js 已留好实现骨架）。
// ============================================================
import * as mock from './mock'
import * as cloud from './cloud'

export const USE_CLOUD = false
export const isCloud = USE_CLOUD

// 选中的实现：页面统一通过 api.xxx 调用
export const api = USE_CLOUD ? cloud : mock

// 透传具名导出（供 import * as api 的用法，切换实现时自动跟随）
export const getIdentity = api.getIdentity
export const setNickname = api.setNickname
export const getActiveRoomId = api.getActiveRoomId
export const setActiveRoomId = api.setActiveRoomId
export const createRoom = api.createRoom
export const joinRoom = api.joinRoom
export const getRoom = api.getRoom
export const startRoom = api.startRoom
export const givePoints = api.givePoints
export const reverseTransfer = api.reverseTransfer
export const updateStartScore = api.updateStartScore
export const renamePlayer = api.renamePlayer
export const kickPlayer = api.kickPlayer
export const requestSettle = api.requestSettle
export const confirmSettle = api.confirmSettle
export const cancelSettle = api.cancelSettle
export const restartRoom = api.restartRoom
export const leaveRoom = api.leaveRoom
export const archiveRoom = api.archiveRoom
export const pollInterval = api.pollInterval