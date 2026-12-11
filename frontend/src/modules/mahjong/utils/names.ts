// 麻将风味昵称与座位标识。
const POOL = [
  '东风', '南风', '西风', '北风', '红中', '发财',
  '白板', '一筒', '二条', '三万', '碰', '杠', '自摸', '胡了', '听牌',
]

export function randomNickname(): string {
  return POOL[Math.floor(Math.random() * POOL.length)]
}

// 座位字符（按加入顺序分）。
export const SEAT_CHARS = ['东', '南', '西', '北', '中', '發']
export const SEAT_COLORS = ['#d94b4b', '#2f9e63', '#4772d9', '#e8942f', '#7a5cc4', '#b8860b']
