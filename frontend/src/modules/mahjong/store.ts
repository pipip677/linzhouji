// 麻将模块全局响应式状态：当前身份 + 房间快照 + 全屏特效/通知。
// 身份来自统一 JWT（异步 ensureLogin），不再用本地随机 uid。
import { reactive } from 'vue'
import { getIdentity } from './api'
import type { MjIdentity, MjRoom } from './types'

export type { MjIdentity, MjRoom } from './types'

// 带全屏特效的流水类型；normal 是普通给分（只弹到账确认）。
export const EFFECT_TYPES = ['dragon', 'persimmon', 'bomb', 'wealth'] as const

export interface EffectEvent {
  type: string
  fromName: string
  amount: number
  ts: number
}
interface NoticeEvent {
  fromName: string
  amount: number
  isDragon: boolean
  ts: number
}

export const store = reactive<{
  me: MjIdentity | null
  room: MjRoom | null
  effect: EffectEvent | null
  notice: NoticeEvent | null
}>({
  me: null,
  room: null,
  effect: null,
  notice: null,
})

// 应用/页面进入时调用，确保 JWT 身份就绪并填充 store.me。
let ready: Promise<MjIdentity> | null = null
export function ensureMe(): Promise<MjIdentity> {
  if (store.me) return Promise.resolve(store.me)
  if (!ready) {
    ready = getIdentity().then((me) => {
      store.me = me
      return me
    })
  }
  return ready
}

export function playEffect(e: Omit<EffectEvent, 'ts'>): void {
  store.effect = { ...e, ts: Date.now() }
}

export function pushNotice(e: {
  fromName: string
  amount: number
  type?: string
  isDragon?: boolean
}): void {
  store.notice = {
    fromName: e.fromName,
    amount: e.amount,
    isDragon: !!e.isDragon || e.type === 'dragon',
    ts: Date.now(),
  }
}
