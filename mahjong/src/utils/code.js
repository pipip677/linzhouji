// 生成 4 位房间号：去掉易混淆字符 0/O/1/I
const ALPHABET = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789'

export function genRoomCode(exists, len = 4) {
  let code = ''
  do {
    code = ''
    for (let i = 0; i < len; i++) {
      code += ALPHABET[Math.floor(Math.random() * ALPHABET.length)]
    }
  } while (exists && exists(code))
  return code
}

// 规范化输入：去空格、大写
export function normalizeCode(input) {
  return String(input || '').trim().toUpperCase()
}