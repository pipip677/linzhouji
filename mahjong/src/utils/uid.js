// 生成 playerId（每标签页/设备一个身份）
export function uid() {
  return 'u_' + Math.random().toString(36).slice(2, 10) + Date.now().toString(36).slice(-4)
}

// 记录 id
export function recId() {
  return 'r_' + Date.now().toString(36) + Math.random().toString(36).slice(2, 8)
}