// 分数/时间格式化（原 money.js，麻将以「分」计，保留同名工具）。

// 分数格式化：带正负号。
export function fmtNet(n: number): string {
  const v = Math.round(n)
  return v > 0 ? `+${v}` : String(v)
}

// 时长格式化：毫秒 → "x小时y分钟"。
export function fmtDuration(ms: number): string {
  if (!ms || ms <= 0) return '—'
  const min = Math.floor(ms / 60000)
  if (min < 1) return '不足1分钟'
  const h = Math.floor(min / 60)
  const m = min % 60
  return h > 0 ? `${h}小时${m ? m + '分钟' : ''}` : `${min}分钟`
}

// 时间格式化：毫秒时间戳 → "HH:MM"。
export function fmtTime(ts: number): string {
  const d = new Date(ts)
  const p = (n: number) => String(n).padStart(2, '0')
  return `${p(d.getHours())}:${p(d.getMinutes())}`
}
