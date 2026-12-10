// 扫码 scene 解析，规则与后端 platform.ParseScanScene 一致：
// scene 形如 "room=ABC234"，返回规范化房号，非法返回空串。
const VALID_CHARS = 'ABCDEFGHJKMNPQRSTUVWXYZ23456789'

export function parseScanScene(scene: string): string {
  if (!scene) return ''
  let raw = scene
  try {
    raw = decodeURIComponent(scene)
  } catch {
    // 非编码串，按原文处理
  }
  const parts = raw.split(/[&?]/)
  for (const part of parts) {
    const idx = part.indexOf('=')
    if (idx < 0) continue
    const key = part.slice(0, idx).trim()
    const value = part.slice(idx + 1).trim().toUpperCase()
    if (key === 'room' && isValidRoomCode(value)) {
      return value
    }
  }
  return ''
}

function isValidRoomCode(code: string): boolean {
  if (code.length !== 6) return false
  for (const ch of code) {
    if (!VALID_CHARS.includes(ch)) return false
  }
  return true
}
