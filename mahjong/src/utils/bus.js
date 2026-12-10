// 极简事件总线（跨页面通信，不依赖 uni.$on，Vue3 下稳定）
const map = new Map()

export const bus = {
  on(evt, fn) {
    if (!map.has(evt)) map.set(evt, [])
    map.get(evt).push(fn)
    return function off() {
      bus.off(evt, fn)
    }
  },
  off(evt, fn) {
    const list = map.get(evt)
    if (!list) return
    const i = list.indexOf(fn)
    if (i > -1) list.splice(i, 1)
  },
  emit(evt, ...args) {
    const list = map.get(evt)
    if (list) list.slice().forEach(fn => fn(...args))
  },
}