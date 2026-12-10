// 测试环境垫片：用内存 Map 模拟 uni 存储（localStorage/sessionStorage）
// 必须先于 mock bundle import 执行
const mem = new Map()

globalThis.__uniStore = mem
globalThis.uni = {
  getStorageSync: k => (mem.has(k) ? mem.get(k) : ''),
  setStorageSync: (k, v) => mem.set(k, String(v)),
}