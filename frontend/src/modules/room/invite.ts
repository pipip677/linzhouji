import qrcode from 'qrcode-generator'
import { PUBLIC_WEB_BASE_URL } from '@/config'

export interface QrMatrix {
  size: number
  modules: boolean[][]
}

// 生成普通二维码所使用的 H5 进房地址
export function buildRoomJoinUrl(code: string, base = PUBLIC_WEB_BASE_URL): string {
  const roomCode = code.trim().toUpperCase()
  const root = base.replace(/#.*$/, '').replace(/\/+$/, '')
  return `${root}/#/pages/room/join?room=${encodeURIComponent(roomCode)}`
}

// 生成二维码模块矩阵，由公共组件负责绘制，避免绑定到单一平台
export function createQrMatrix(value: string): QrMatrix {
  const code = qrcode(0, 'M')
  code.addData(value)
  code.make()

  const size = code.getModuleCount()
  const modules = Array.from({ length: size }, (_, row) =>
    Array.from({ length: size }, (_, col) => code.isDark(row, col)),
  )
  return { size, modules }
}
