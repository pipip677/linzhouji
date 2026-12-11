// 极简事件总线（跨组件通信，Vue3 下稳定，不依赖 uni.$on）。
type Handler = (...args: unknown[]) => void
const map = new Map<string, Handler[]>()

export const bus = {
  on(evt: string, fn: Handler): () => void {
    if (!map.has(evt)) map.set(evt, [])
    map.get(evt)!.push(fn)
    return () => bus.off(evt, fn)
  },
  off(evt: string, fn: Handler): void {
    const list = map.get(evt)
    if (!list) return
    const i = list.indexOf(fn)
    if (i > -1) list.splice(i, 1)
  },
  emit(evt: string, ...args: unknown[]): void {
    const list = map.get(evt)
    if (list) list.slice().forEach((fn) => fn(...args))
  },
}
