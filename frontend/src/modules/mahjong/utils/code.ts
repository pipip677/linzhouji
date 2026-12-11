// 麻将房号工具（4 位，去易混字符），规则与后端 domain 对齐。
const ALPHABET = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789'

// 规范化输入：去空格、大写、只保留合法字符、截断到 4 位。
export function normalizeCode(input: string): string {
  return String(input || '')
    .trim()
    .toUpperCase()
    .split('')
    .filter((c) => ALPHABET.includes(c))
    .slice(0, 4)
    .join('')
}
