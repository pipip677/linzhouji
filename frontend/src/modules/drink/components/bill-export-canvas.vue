<template>
  <canvas
    v-if="active"
    :id="canvasId"
    :canvas-id="canvasId"
    class="export-canvas"
    :style="{
      width: `${POSTER_WIDTH}px`,
      height: `${canvasHeight}px`,
    }"
  />
</template>
<script setup lang="ts">
import { getCurrentInstance, nextTick, ref } from 'vue'
import {
  buildLedgerTokens,
  formatExportBalance,
  type BillExportData,
} from '@/modules/drink/bill-export'
import type { PodiumSlot } from '@/modules/drink/domain'
import type { MemberLedger } from '@/modules/drink/ledger'

const POSTER_WIDTH = 750
const PAGE_PADDING = 36
const CONTENT_WIDTH = POSTER_WIDTH - PAGE_PADDING * 2
const HEADER_HEIGHT = 246
const CARD_RADIUS = 18
const DETAIL_FONT = 21
const DETAIL_LINE_HEIGHT = 30

const instance = getCurrentInstance()
const canvasId = `bill-export-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 8)}`
const active = ref(false)
const canvasHeight = ref(1800)
let busy = false

interface MemberPosterLayout {
  ledger: MemberLedger
  lines: string[]
  top: number
  height: number
}

interface PosterLayout {
  height: number
  podiumTop: number
  memberSectionTop: number
  members: MemberPosterLayout[]
  footerTop: number
}

function hasPodium(data: BillExportData) {
  return data.podium.some((slot) => slot.member)
}

function textWidth(text: string, fontSize: number): number {
  return Array.from(text).reduce((width, char) => {
    const code = char.codePointAt(0) || 0
    return width + (code > 0xff ? fontSize : fontSize * 0.56)
  }, 0)
}

function fitText(text: string, maxWidth: number, fontSize: number): string {
  if (textWidth(text, fontSize) <= maxWidth) return text
  const chars = Array.from(text)
  let out = ''
  for (const char of chars) {
    if (textWidth(`${out}${char}…`, fontSize) > maxWidth) break
    out += char
  }
  return `${out}…`
}

function splitByWidth(text: string, maxWidth: number, fontSize: number) {
  const parts: string[] = []
  let current = ''
  for (const char of Array.from(text)) {
    if (current && textWidth(`${current}${char}`, fontSize) > maxWidth) {
      parts.push(current)
      current = char
    } else {
      current += char
    }
  }
  if (current) parts.push(current)
  return parts
}

function wrapTokens(
  tokens: string[],
  maxWidth: number,
  fontSize: number,
): string[] {
  const separator = ' · '
  const lines: string[] = []
  let current = ''
  const add = (part: string) => {
    if (!current) {
      current = part
      return
    }
    const candidate = `${current}${separator}${part}`
    if (textWidth(candidate, fontSize) <= maxWidth) {
      current = candidate
      return
    }
    lines.push(current)
    current = part
  }
  for (const token of tokens) {
    const parts =
      textWidth(token, fontSize) > maxWidth
        ? splitByWidth(token, maxWidth, fontSize)
        : [token]
    for (const part of parts) add(part)
  }
  if (current) lines.push(current)
  return lines
}

function buildLayout(data: BillExportData): PosterLayout {
  const podiumVisible = hasPodium(data)
  const podiumTop = HEADER_HEIGHT + 28
  const memberSectionTop = podiumTop + (podiumVisible ? 376 : 0)
  const firstCardTop = memberSectionTop + 66
  let cursor = firstCardTop
  const members = data.ledgers.map((ledger) => {
    const tokens = buildLedgerTokens(ledger, data.initialScore)
    const lines = wrapTokens(tokens, CONTENT_WIDTH - 56, DETAIL_FONT)
    const height = 112 + lines.length * DETAIL_LINE_HEIGHT + 18
    const item = {
      ledger,
      lines,
      top: cursor,
      height,
    }
    cursor += height + 16
    return item
  })
  const footerTop = Math.max(cursor + 22, 820)
  return {
    height: footerTop + 60,
    podiumTop,
    memberSectionTop,
    members,
    footerTop,
  }
}

function roundedRect(
  ctx: ReturnType<typeof uni.createCanvasContext>,
  x: number,
  y: number,
  width: number,
  height: number,
  radius: number,
) {
  const r = Math.min(radius, width / 2, height / 2)
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.lineTo(x + width - r, y)
  ctx.arc(x + width - r, y + r, r, -Math.PI / 2, 0)
  ctx.lineTo(x + width, y + height - r)
  ctx.arc(x + width - r, y + height - r, r, 0, Math.PI / 2)
  ctx.lineTo(x + r, y + height)
  ctx.arc(x + r, y + height - r, r, Math.PI / 2, Math.PI)
  ctx.lineTo(x, y + r)
  ctx.arc(x + r, y + r, r, Math.PI, Math.PI * 1.5)
  ctx.closePath()
}

function podiumBlock(
  ctx: ReturnType<typeof uni.createCanvasContext>,
  x: number,
  top: number,
  width: number,
  height: number,
  color: string,
) {
  const radius = 14
  const bottom = top + height
  ctx.beginPath()
  ctx.moveTo(x, bottom)
  ctx.lineTo(x, top + radius)
  ctx.arc(x + radius, top + radius, radius, Math.PI, Math.PI * 1.5)
  ctx.lineTo(x + width - radius, top)
  ctx.arc(x + width - radius, top + radius, radius, -Math.PI / 2, 0)
  ctx.lineTo(x + width, bottom)
  ctx.closePath()
  ctx.setFillStyle(color)
  ctx.fill()
  ctx.setStrokeStyle('rgba(255,255,255,0.36)')
  ctx.setLineWidth(1)
  ctx.stroke()
}

function drawAvatar(
  ctx: ReturnType<typeof uni.createCanvasContext>,
  cx: number,
  cy: number,
  radius: number,
  name: string,
  ringColor: string,
) {
  ctx.beginPath()
  ctx.arc(cx, cy, radius + 4, 0, Math.PI * 2)
  ctx.setFillStyle(ringColor)
  ctx.fill()
  ctx.beginPath()
  ctx.arc(cx, cy, radius, 0, Math.PI * 2)
  ctx.setFillStyle('#e2f0e7')
  ctx.fill()
  const initial = Array.from(name.trim())[0] || '人'
  ctx.setFillStyle('#1c5945')
  ctx.setFontSize(Math.round(radius * 0.9))
  ctx.setTextAlign('center')
  ctx.fillText(initial, cx, cy + Math.round(radius * 0.3))
}

function drawPodium(
  ctx: ReturnType<typeof uni.createCanvasContext>,
  data: BillExportData,
  top: number,
) {
  ctx.setTextAlign('left')
  ctx.setFillStyle('#1c5945')
  ctx.setFontSize(29)
  ctx.fillText('酒王领奖台', PAGE_PADDING, top + 28)
  ctx.setTextAlign('right')
  ctx.setFillStyle('#6f8178')
  ctx.setFontSize(20)
  ctx.fillText('手动划掉一瓶，才计 1 瓶', POSTER_WIDTH - PAGE_PADDING, top + 27)

  const baseY = top + 330
  const definitions = [
    { rank: 2, x: 52, width: 206, height: 116, color: '#689681' },
    { rank: 1, x: 270, width: 210, height: 158, color: '#1d5945' },
    { rank: 3, x: 492, width: 206, height: 84, color: '#a97b58' },
  ]
  for (const definition of definitions) {
    const slot = data.podium.find((item) => item.rank === definition.rank) as
      | PodiumSlot
      | undefined
    const member = slot?.member ?? null
    if (!member) {
      roundedRect(
        ctx,
        definition.x,
        baseY - 32,
        definition.width,
        32,
        10,
      )
      ctx.setFillStyle('rgba(111,129,120,0.08)')
      ctx.fill()
      ctx.setStrokeStyle('rgba(111,129,120,0.2)')
      ctx.setLineWidth(1)
      ctx.stroke()
      continue
    }
    const blockTop = baseY - definition.height
    const centerX = definition.x + definition.width / 2
    drawAvatar(
      ctx,
      centerX,
      blockTop - 58,
      24,
      member.nickname,
      definition.rank === 1
        ? '#dfbd6a'
        : definition.rank === 2
          ? '#c2d9cd'
          : '#d4ad8b',
    )
    ctx.setTextAlign('center')
    ctx.setFillStyle('#1c3028')
    ctx.setFontSize(22)
    ctx.fillText(
      fitText(member.nickname, definition.width - 8, 22),
      centerX,
      blockTop - 18,
    )
    podiumBlock(
      ctx,
      definition.x,
      blockTop,
      definition.width,
      definition.height,
      definition.color,
    )
    ctx.setFillStyle('rgba(255,255,255,0.72)')
    ctx.setFontSize(17)
    ctx.fillText(`NO.${definition.rank}`, centerX, blockTop + 29)
    ctx.setFillStyle('#ffffff')
    ctx.setFontSize(35)
    ctx.fillText(
      `${member.clearedBottles} 瓶`,
      centerX,
      blockTop + Math.min(definition.height - 18, 82),
    )
  }
  ctx.beginPath()
  ctx.moveTo(PAGE_PADDING, baseY)
  ctx.lineTo(POSTER_WIDTH - PAGE_PADDING, baseY)
  ctx.setStrokeStyle('rgba(83,121,101,0.18)')
  ctx.setLineWidth(2)
  ctx.stroke()
}

function drawMemberCard(
  ctx: ReturnType<typeof uni.createCanvasContext>,
  data: BillExportData,
  layout: MemberPosterLayout,
) {
  const { ledger, lines, top, height } = layout
  const member = ledger.member
  roundedRect(ctx, PAGE_PADDING, top, CONTENT_WIDTH, height, CARD_RADIUS)
  ctx.setFillStyle('#ffffff')
  ctx.fill()
  ctx.setStrokeStyle('rgba(122,154,135,0.24)')
  ctx.setLineWidth(1)
  ctx.stroke()

  drawAvatar(ctx, PAGE_PADDING + 37, top + 42, 22, member.nickname, '#eef6f0')
  ctx.setTextAlign('left')
  ctx.setFillStyle('#1c3028')
  ctx.setFontSize(27)
  ctx.fillText(
    fitText(member.nickname, 300, 27),
    PAGE_PADDING + 72,
    top + 40,
  )
  ctx.setFillStyle('#1c5945')
  ctx.setFontSize(19)
  ctx.fillText(`已划 ${member.clearedBottles} 瓶`, PAGE_PADDING + 72, top + 69)

  ctx.setTextAlign('right')
  ctx.setFillStyle('#6f8178')
  ctx.setFontSize(18)
  ctx.fillText('当前结余', POSTER_WIDTH - PAGE_PADDING - 28, top + 36)
  ctx.setFillStyle(member.balance < 0 ? '#c45555' : '#1c5945')
  ctx.setFontSize(27)
  ctx.fillText(
    formatExportBalance(member, data.bottleSize),
    POSTER_WIDTH - PAGE_PADDING - 28,
    top + 69,
  )

  ctx.setTextAlign('left')
  ctx.setFillStyle('#7b8c83')
  ctx.setFontSize(DETAIL_FONT)
  lines.forEach((line, index) => {
    ctx.fillText(
      line,
      PAGE_PADDING + 28,
      top + 111 + index * DETAIL_LINE_HEIGHT,
    )
  })
}

function drawPoster(
  ctx: ReturnType<typeof uni.createCanvasContext>,
  data: BillExportData,
  layout: PosterLayout,
) {
  ctx.setFillStyle('#f3f7f3')
  ctx.fillRect(0, 0, POSTER_WIDTH, layout.height)

  ctx.setFillStyle('#194c3a')
  ctx.fillRect(0, 0, POSTER_WIDTH, HEADER_HEIGHT)
  ctx.beginPath()
  ctx.arc(704, 42, 144, 0, Math.PI * 2)
  ctx.setFillStyle('rgba(255,255,255,0.055)')
  ctx.fill()
  ctx.beginPath()
  ctx.arc(52, 248, 116, 0, Math.PI * 2)
  ctx.setFillStyle('rgba(220,239,224,0.05)')
  ctx.fill()

  ctx.setTextAlign('left')
  ctx.setFillStyle('#cde3d5')
  ctx.setFontSize(21)
  ctx.fillText('麟州集 · 喝酒记分', PAGE_PADDING, 54)
  ctx.setTextAlign('right')
  ctx.fillText(data.statusText, POSTER_WIDTH - PAGE_PADDING, 54)

  ctx.setTextAlign('left')
  ctx.setFillStyle('#ffffff')
  ctx.setFontSize(40)
  ctx.fillText(
    fitText(data.title || '好友酒局', POSTER_WIDTH - PAGE_PADDING * 2, 40),
    PAGE_PADDING,
    121,
  )
  ctx.setFillStyle('#d9eadd')
  ctx.setFontSize(23)
  ctx.fillText(
    `房间 ${data.roomCode} · ${data.generatedAt}`,
    PAGE_PADDING,
    166,
  )
  ctx.setFillStyle('#a9c9b7')
  ctx.setFontSize(20)
  ctx.fillText(
    `${data.bottleSize} ${data.unitName} = 1 瓶 · 仅统计未撤销记录`,
    PAGE_PADDING,
    205,
  )

  if (hasPodium(data)) {
    drawPodium(ctx, data, layout.podiumTop)
  }

  ctx.setTextAlign('left')
  ctx.setFillStyle('#1c5945')
  ctx.setFontSize(29)
  ctx.fillText('成员账单', PAGE_PADDING, layout.memberSectionTop + 31)
  ctx.setTextAlign('right')
  ctx.setFillStyle('#6f8178')
  ctx.setFontSize(20)
  ctx.fillText('按流水先后累计', POSTER_WIDTH - PAGE_PADDING, layout.memberSectionTop + 30)

  layout.members.forEach((item) => drawMemberCard(ctx, data, item))

  ctx.beginPath()
  ctx.moveTo(PAGE_PADDING, layout.footerTop - 14)
  ctx.lineTo(POSTER_WIDTH - PAGE_PADDING, layout.footerTop - 14)
  ctx.setStrokeStyle('rgba(111,129,120,0.2)')
  ctx.setLineWidth(1)
  ctx.stroke()
  ctx.setTextAlign('center')
  ctx.setFillStyle('#7c8c83')
  ctx.setFontSize(19)
  ctx.fillText(
    `麟州集 · 导出时间 ${data.generatedAt}`,
    POSTER_WIDTH / 2,
    layout.footerTop + 16,
  )
}

function canvasToImage(height: number): Promise<string> {
  return new Promise((resolve, reject) => {
    uni.canvasToTempFilePath(
      {
        canvasId,
        x: 0,
        y: 0,
        width: POSTER_WIDTH,
        height,
        destWidth: POSTER_WIDTH,
        destHeight: height,
        fileType: 'png',
        quality: 1,
        success: (response) => resolve(response.tempFilePath),
        fail: (error) =>
          reject(new Error(error.errMsg || '生成账单图片失败')),
      },
      instance?.proxy,
    )
  })
}

async function deliverImage(filePath: string, filename: string) {
  // #ifdef H5
  const link = document.createElement('a')
  link.href = filePath
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  uni.showToast({ icon: 'success', title: '账单已下载' })
  return
  // #endif
  // #ifndef H5
  try {
    await new Promise<void>((resolve, reject) => {
      uni.saveImageToPhotosAlbum({
        filePath,
        success: () => resolve(),
        fail: (error) => reject(new Error(error.errMsg || '保存账单失败')),
      })
    })
    uni.showToast({ icon: 'success', title: '账单已保存到相册' })
  } catch {
    uni.showModal({
      title: '请允许保存到相册',
      content: '开启相册权限后，再次点击导出账单即可保存。',
      confirmText: '去设置',
      success: (result) => {
        if (result.confirm) uni.openSetting({})
      },
    })
  }
  // #endif
}

async function exportImage(data: BillExportData) {
  if (busy) return
  busy = true
  const layout = buildLayout(data)
  canvasHeight.value = layout.height
  active.value = true
  try {
    await nextTick()
    const ctx = uni.createCanvasContext(canvasId, instance?.proxy)
    await new Promise<void>((resolve, reject) => {
      try {
        drawPoster(ctx, data, layout)
        ctx.draw(false, () => resolve())
      } catch (error) {
        reject(error)
      }
    })
    const filePath = await canvasToImage(layout.height)
    const date = data.generatedAt.slice(0, 10).replace(/\./g, '')
    await deliverImage(
      filePath,
      `linzhouji-bill-${data.roomCode}-${date}.png`,
    )
  } catch (error) {
    uni.showToast({
      icon: 'none',
      title: (error as Error).message || '导出账单失败',
    })
  } finally {
    active.value = false
    busy = false
  }
}

defineExpose({ exportImage })
</script>
<style scoped>
.export-canvas {
  position: fixed;
  top: 0;
  left: -10000px;
  z-index: -1;
  opacity: 0;
  pointer-events: none;
}
</style>
