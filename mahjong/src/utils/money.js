// 金额/分数计算：全部按“分”为单位（1 元 = 100 分），避免浮点误差
export function yuanToCents(yuan) {
  const n = Number(yuan)
  if (!isFinite(n)) return 0
  return Math.round(n * 100)
}

export function centsToYuan(cents) {
  return cents / 100
}

// 金额格式化：123.5 -> "123.50"
export function fmtMoney(cents) {
  return (cents / 100).toFixed(2)
}

// 分数格式化：带正负号
export function fmtNet(n) {
  const v = Math.round(n)
  return v > 0 ? '+' + v : String(v)
}

// 时长格式化：分钟 -> "x小时y分钟"
export function fmtDuration(ms) {
  if (!ms || ms <= 0) return '—'
  const min = Math.floor(ms / 60000)
  if (min < 1) return '不足1分钟'
  const h = Math.floor(min / 60)
  const m = min % 60
  return h > 0 ? `${h}小时${m ? m + '分钟' : ''}` : `${min}分钟`
}

// 时间格式化：ts -> "HH:MM"
export function fmtTime(ts) {
  const d = new Date(ts)
  const p = n => String(n).padStart(2, '0')
  return `${p(d.getHours())}:${p(d.getMinutes())}`
}