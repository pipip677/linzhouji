<template>
  <view class="page-root">
    <view v-if="room" class="room">
    <!-- 顶部信息栏 -->
    <view class="topbar">
      <view class="top-left">
        <text class="rid">房间 {{ room.roomId }}</text>
        <text class="copy" @click="copyId">复制</text>
      </view>
      <view class="invite" @click="shareRoom">🔗 邀请好友</view>
    </view>
    <view class="meta">
      <text>{{ playerCount }}/{{ room.capacity }} 人</text>
      <text class="dot">·</text>
      <text>起始 {{ startScore }} 分</text>
      <text class="dot">·</text>
      <text>{{ statusText }}</text>
      <text v-if="isHost" class="host-tag">房主</text>
    </view>

    <!-- 等待开局 -->
    <view v-if="room.status === 'waiting'" class="mj-card waiting">
      <text class="w-title">🀄 等朋友来…</text>
      <view
        v-if="isHost"
        class="mj-btn"
        :class="{ dim: playerCount < 2 }"
        @click="start"
      >
        开局
      </view>
      <view v-else class="w-wait">等待房主开局…</view>
    </view>

    <!-- 我的分数：只在自己界面可见，放在玩家卡片上方 -->
    <view v-if="room.status !== 'waiting'" class="score-bar mj-card">
      <view class="score-left">
        <text class="score-label">我的分数</text>
        <text class="score-sub">起始 {{ startScore }} 分</text>
      </view>
      <view class="score-right">
        <text class="score-val">{{ myScore }}</text>
        <text class="score-net" :class="netTone">{{ netText }}</text>
      </view>
    </view>

    <!-- 分数面板：卡片背景为头像，只显示名字；自己的卡片可点击改昵称 -->
    <view v-if="room.status !== 'waiting'" class="grid" :class="'n' + gridCols">
      <view
        v-for="p in seatedPlayers"
        :key="p.playerId"
        class="pcard mj-card"
        :class="{ me: p.playerId === me.playerId }"
        @click="openGive(p.playerId)"
      >
        <image v-if="p.avatar" class="card-bg" :src="p.avatar" mode="aspectFill" />
        <view class="card-body">
          <view
            v-if="isHost && p.playerId !== me.playerId && room.status === 'playing'"
            class="ops"
            @click.stop="playerOps(p)"
          >···</view>
          <view class="pname-row">
            <text class="pname">{{ p.nickname }}</text>
            <text v-if="p.playerId === me.playerId" class="pname-edit">✎</text>
          </view>
        </view>
      </view>
    </view>

    <!-- 结算待确认：房主发起后，任意一名其他玩家确认才生效 -->
    <view v-if="pendingSettle" class="mj-card pending-bar">
      <view class="pb-left">
        <text class="pb-title">⏳ 等人确认结算</text>
        <text class="pb-sub">{{ isHost ? '等一位牌友确认就能结算' : '房主想结算，核对一下，没问题就点确认' }}</text>
        <text class="pb-detail">{{ pendingDetail }}</text>
      </view>
    </view>

    <!-- 待我确认的收款：A 给分后 B 在这里确认/拒收，确认前不改分 -->
    <view v-if="pendingIncoming.length" class="mj-card pending-transfer">
      <view class="pt-head">
        <text class="pt-title">🔔 有人给你分（{{ pendingIncoming.length }} 笔）</text>
      </view>
      <view v-for="r in pendingIncoming" :key="r.id" class="pt-item">
        <view class="pt-info">
          <text class="pt-from">{{ r.fromName }}</text>
          <text class="pt-amount">给你 {{ r.amount }} 分<text v-if="r.type === 'dragon'" class="pt-dragon"> 🐉</text></text>
        </view>
        <view class="pt-actions">
          <view class="mj-btn pt-confirm" @click="confirmOne(r)">收下</view>
          <view class="pt-reject" @click="rejectOne(r)">拒收</view>
        </view>
      </view>
    </view>

    <!-- 流水 -->
    <view class="records">
      <view class="rec-head">
        <text class="rec-title">📒 记分记录</text>
        <text class="rec-count">{{ room.records.length }} 笔</text>
      </view>
      <view
        v-for="r in recordsDesc"
        :key="r.id"
        class="rec mj-card"
        :class="{ 'rec-fx': r.type !== 'normal', reverse: r.reverseOf, dim: r.status === 'pending' || r.status === 'rejected' }"
        @click="tapRecord(r)"
      >
        <view class="rec-top">
          <text class="rec-sub">{{ r.fromName }} → {{ r.toName }}</text>
          <text class="rec-amt" :class="{ 'rec-fx': r.type !== 'normal' }">{{ r.amount }} 分</text>
        </view>
        <view class="rec-bottom">
          <text v-if="r.type !== 'normal'" class="fx-badge" :class="'fx-badge-' + r.type">{{ fxLabel(r.type) }}</text>
          <text v-else class="rec-kind">普通</text>
          <text v-if="r.reverseOf" class="reverse-badge">↩ 退回</text>
          <text v-if="r.status === 'pending'" class="status-badge pending">待确认</text>
          <text v-else-if="r.status === 'rejected'" class="status-badge rejected">已拒收</text>
          <text class="rec-time">{{ fmtTime(r.ts) }}</text>
        </view>
      </view>
    </view>

    <!-- 已结算横幅 -->
    <view v-if="room.status === 'settled'" class="mj-card settled-bar">
      <text class="sb-text">本局已结算</text>
      <view class="go-settle" @click="goSettle">查看结算 →</view>
    </view>

    <!-- 底部 -->
    <view class="foot safe-bottom">
      <view
        v-if="isHost"
        class="mj-btn mj-btn-gold settle-btn"
        @click="settle"
        :class="{ dim: room.status === 'waiting' }"
      >
        {{ room.status === 'settled' ? '查看结算' : pendingSettle ? '撤回结算' : '发起结算' }}
      </view>
      <view v-else-if="pendingSettle" class="settle-actions">
        <view class="later-btn" @click="deferSettle">稍后</view>
        <view class="mj-btn mj-btn-gold settle-btn confirm-btn" @click="confirmSettle">确认结算</view>
      </view>
      <view class="foot-links">
        <text v-if="isHost" class="fl" @click="hostPanel">房主操作</text>
        <text v-if="isHost" class="fl sep">|</text>
        <text class="fl" @click="editMyName">改昵称</text>
        <text class="fl sep">|</text>
        <text class="fl" @click="leaveConfirm">{{ isHost ? '结束房间' : '退出房间' }}</text>
      </view>
    </view>

    <!-- 弹层 -->
    <GiveSheet
      v-if="sheet.show"
      :room="room"
      :me="me"
      :preselect-id="sheet.toId"
      @close="sheet.show = false"
      @give="doGive"
    />
    <EffectOverlay />
  </view>

  <!-- 房间数据加载中 -->
  <view v-else class="loading">
    <text class="loading-txt">房间加载中…</text>
  </view>
  </view>
</template>

<script lang="ts">
import {
  getRoom,
  getActiveRoomId,
  setActiveRoomId,
  givePoints,
  confirmTransfer,
  rejectTransfer,
  reverseTransfer,
  startRoom,
  renamePlayer,
  kickPlayer,
  updateStartScore,
  requestSettle,
  confirmSettle,
  cancelSettle,
  restartRoom,
  leaveRoom,
  pollInterval,
} from '@/modules/mahjong/api'
import { store, ensureMe, playEffect, pushNotice, EFFECT_TYPES } from '@/modules/mahjong/store'
import type { MjPlayer, MjRecord, MjPending, MjRoom } from '@/modules/mahjong/types'
import { bus } from '@/modules/mahjong/utils/bus'
import { fmtTime } from '@/modules/mahjong/utils/format'
import GiveSheet from '@/modules/mahjong/components/give-sheet.vue'
import EffectOverlay from '@/modules/mahjong/components/effect-overlay.vue'

const DEFAULT_START = 100

export default {
  components: { GiveSheet, EffectOverlay },
  data() {
    return {
      roomId: '',
      pollTimer: null as ReturnType<typeof setInterval> | null,
      storageHandler: null as ((e: StorageEvent) => void) | null,
      offBus: null as (() => void) | null,
      sheet: { show: false, toId: '' as string | number },
      seen: {} as Record<number, boolean>, // recordId -> true，用于识别"新到账"
      seeded: false,
      ackQueue: [] as Array<{ fromName: string; amount: number }>,
      acknowledging: false,
    }
  },
  computed: {
    me(): { playerId: number; nickname: string; avatar: string } {
      // store.me 异步就绪前用空占位，避免模板访问崩溃。
      return store.me || { playerId: 0, nickname: '', avatar: '' }
    },
    room(): MjRoom | null {
      return store.room
    },
    players(): MjPlayer[] {
      if (!this.room) return []
      return this.room.order
        .map((id: number) => this.room!.players[id])
        .filter(Boolean) as MjPlayer[]
    },
    // 显示顺序：自己永远在左上角（第一位），其余按原座位顺序排列
    seatedPlayers(): MjPlayer[] {
      const players = this.players
      const i = players.findIndex((p) => p.playerId === this.me.playerId)
      if (i <= 0) return players
      return [...players.slice(i), ...players.slice(0, i)]
    },
    playerCount(): number {
      return this.players.length
    },
    gridCols(): number {
      const n = this.playerCount
      return n >= 5 ? 3 : 2
    },
    isHost(): boolean {
      return !!(this.room && this.room.hostId === this.me.playerId)
    },
    // 房主发起、等待任意一名玩家确认的结算请求
    pendingSettle(): MjPending | null {
      return this.room ? this.room.pendingSettlement || null : null
    },
    // 待「我」确认的收款（我是收款方且状态 pending）。
    pendingIncoming(): MjRecord[] {
      if (!this.room) return []
      return this.room.records.filter(
        (r: MjRecord) => r.status === 'pending' && r.to === this.me.playerId,
      )
    },
    // 待确认的转账明细，直接展示在横幅上，玩家不用再弹窗核对
    pendingDetail(): string {
      const preview = this.pendingSettle && this.pendingSettle.preview
      const pairs = (preview && preview.pairs) || []
      if (!pairs.length) return '打平了，大家都不用给分'
      return pairs
        .map((p) => `${p.payer.nickname} → ${p.payee.nickname} ${p.points} 分`)
        .join('；')
    },
    recordsDesc(): MjRecord[] {
      if (!this.room) return []
      return this.room.records.slice().reverse()
    },
    statusText(): string {
      const s = this.room && this.room.status
      return s === 'waiting' ? '等待开局' : s === 'playing' ? '进行中' : '已结算'
    },
    startScore(): number {
      return this.room ? this.room.startScore : DEFAULT_START
    },
    myScore(): number {
      if (!this.room) return this.startScore
      const p = this.room.players[this.me.playerId]
      return p ? p.score : this.startScore
    },
    net(): number {
      return this.myScore - this.startScore
    },
    netText(): string {
      const n = this.net
      return n === 0 ? '净 0' : n > 0 ? `净 +${n}` : `净 ${n}`
    },
    netTone(): string {
      return this.net > 0 ? 'up' : this.net < 0 ? 'down' : 'flat'
    },
  },
  async onLoad() {
    // 先确保 JWT 身份就绪（替代旧本地 uid）。
    await ensureMe()
    const id = getActiveRoomId()
    if (!id) {
      uni.reLaunch({ url: '/pages/mahjong/index' })
      return
    }
    this.roomId = id
    store.room = null
    // #ifdef H5
    this.storageHandler = (e: StorageEvent) => {
      if (e.key && e.key.indexOf('mj:') === 0 && e.newValue) this.refresh()
    }
    window.addEventListener('storage', this.storageHandler)
    // #endif
    const off = bus.on('room:change', () => this.refresh())
    this.offBus = off
    // 关键：onLoad 是 async，onShow 不会等 ensureMe 完成，首次触发时 roomId
    // 仍为空会跳过 refresh。这里在 roomId 就绪后主动做首次加载并启动轮询，
    // 不依赖 onShow；startPoll 内部先 stop，重复调用幂等。
    await this.refresh()
    this.startPoll()
  },
  onShow() {
    // 页面重新可见时刷新（首次进入时 onLoad 已加载，此处 roomId 可能尚空，判空跳过）。
    if (this.roomId) {
      this.refresh().then(() => this.startPoll())
    }
  },
  onHide() {
    this.stopPoll()
  },
  onUnload() {
    this.stopPoll()
    if (this.offBus) this.offBus()
    // #ifdef H5
    if (this.storageHandler) window.removeEventListener('storage', this.storageHandler)
    // #endif
  },
  // #ifdef MP-WEIXIN
  // 微信小程序：右上角「···」转发卡片，点卡片进入首页并携带房间号自动进房
  onShareAppMessage() {
    const room = this.room
    return {
      title: room ? `🎴 麻将记账 · 房间 ${room.roomId}` : '🎴 麻将记账',
      path: `/pages/mahjong/index?room=${room ? room.roomId : ''}`,
    }
  },
  // #endif
  methods: {
    fmtTime,
    startPoll() {
      this.stopPoll()
      this.pollTimer = setInterval(() => this.refresh(), pollInterval || 1500)
    },
    stopPoll() {
      if (this.pollTimer) {
        clearInterval(this.pollTimer)
        this.pollTimer = null
      }
    },
    async refresh() {
      if (!this.roomId) return
      let room: MjRoom
      try {
        room = await getRoom(this.roomId)
      } catch (e) {
        uni.showToast({ title: (e as Error).message || '房间不可用', icon: 'none' })
        setTimeout(() => uni.reLaunch({ url: '/pages/mahjong/index' }), 1200)
        return
      }
      if (room.status === 'ended') {
        setActiveRoomId('')
        uni.showToast({ title: '房间已结束', icon: 'none' })
        setTimeout(() => uni.reLaunch({ url: '/pages/mahjong/index' }), 1200)
        return
      }
      store.room = room
      this.detectIncoming(room)
    },
    detectIncoming(room: MjRoom) {
      if (!this.seeded) {
        // 首次进入：把历史流水全部标记为已读，只识别"之后新到"的账
        room.records.forEach((r) => (this.seen[r.id] = true))
        this.seeded = true
        return
      }
      room.records.forEach((r: MjRecord) => {
        if (this.seen[r.id]) return
        this.seen[r.id] = true
        // 只有已确认落账的收款才弹到账/龙特效；pending 待确认不触发。
        if (r.status !== 'confirmed') return
        if (r.to === this.me.playerId && r.from !== this.me.playerId) {
          if (EFFECT_TYPES.includes(r.type as (typeof EFFECT_TYPES)[number])) {
            playEffect({ type: r.type, fromName: r.fromName, amount: r.amount })
          } else {
            pushNotice({ fromName: r.fromName, amount: r.amount, type: r.type })
            // 到账提示：需要手动点「确定」关闭，而不是短暂 toast
            this.ackQueue.push({ fromName: r.fromName, amount: r.amount })
            this.drainAck()
          }
        }
      })
    },
    drainAck() {
      if (this.acknowledging || !this.ackQueue.length) return
      this.acknowledging = true
      const item = this.ackQueue.shift()
      if (!item) {
        this.acknowledging = false
        return
      }
      uni.showModal({
        title: '收到分了',
        content: `${item.fromName} 给你 +${item.amount} 分`,
        showCancel: false,
        confirmText: '确定',
        success: () => {
          this.acknowledging = false
          this.drainAck()
        },
        fail: () => {
          this.acknowledging = false
          this.drainAck()
        },
      })
    },
    seatOf(_id: number) {
      return ''
    },
    // 流水徽标：带特效的流水用对应文案/图标
    fxLabel(type: string): string {
      const map: Record<string, string> = {
        dragon: '🐉 龙',
        persimmon: '🍊 柿子',
        bomb: '💣 炸弹',
        wealth: '🧧 恭喜发财',
      }
      return map[type] || '✨ 特效'
    },
    openGive(toId: number) {
      if (toId === this.me.playerId) return this.editMyName() // 点自己的卡 = 改昵称
      if (this.pendingSettle) return uni.showToast({ title: '结算确认中，暂停记分', icon: 'none' })
      if (!this.room || this.room.status !== 'playing') return
      this.sheet = { show: true, toId }
    },
    async doGive({ toId, amount, type }: { toId: number; amount: number; type: string }) {
      try {
        const { room } = await givePoints({
          roomId: this.roomId,
          fromId: this.me.playerId,
          toId,
          amount,
          type,
        })
        store.room = room
        room.records.forEach(r => (this.seen[r.id] = true))
        this.sheet.show = false
        // 新模型：只生成待确认转账，分数等对方确认后才变动。
        const t = type === 'dragon' ? '🐉 已给分，等对方收下' : '已给分，等对方收下'
        uni.showToast({ title: t, icon: 'none' })
      } catch (e) {
        uni.showToast({ title: (e as Error).message || '给分失败', icon: 'none' })
      }
    },
    async confirmOne(r: MjRecord) {
      try {
        const { room } = await confirmTransfer({ roomId: this.roomId, transferId: r.id })
        store.room = room
        uni.showToast({ title: `已收下 ${r.amount} 分`, icon: 'success' })
      } catch (e) {
        uni.showToast({ title: (e as Error).message || '确认失败', icon: 'none' })
      }
    },
    rejectOne(r: MjRecord) {
      uni.showModal({
        title: '这笔分不收？',
        content: `拒收 ${r.fromName} 的 ${r.amount} 分？双方分数不变。`,
        confirmText: '拒收',
        confirmColor: '#d94b4b',
        success: async (res) => {
          if (!res.confirm) return
          try {
            const room = await rejectTransfer({ roomId: this.roomId, transferId: r.id })
            store.room = room
            uni.showToast({ title: '已拒收', icon: 'none' })
          } catch (e) {
            uni.showToast({ title: (e as Error).message || '拒收失败', icon: 'none' })
          }
        },
      })
    },
    tapRecord(r: MjRecord) {
      const returnLabel = `退回这笔分（${r.amount} 分）`
      const copyLabel = '复制这笔记录'
      const ops: string[] = []
      // 只有已确认落账的收款才能冲正；pending/rejected 不提供该操作。
      if (
        this.room && this.room.status === 'playing' && !this.pendingSettle &&
        r.status === 'confirmed' && r.to === this.me.playerId && !r.reverseOf
      ) {
        ops.push(returnLabel)
      }
      ops.push(copyLabel)
      ops.push('取消')
      uni.showActionSheet({
        itemList: ops,
        success: (res) => {
          const pick = ops[res.tapIndex]
          if (pick === returnLabel) this.reverseConfirm(r)
          else if (pick === copyLabel) this.copyRecord(r)
        },
      })
    },
    reverseConfirm(r: MjRecord) {
      uni.showModal({
        title: '退回这笔分？',
        content: `把 ${r.amount} 分退给 ${r.fromName}。原来的给分和这次退回都会记下来。`,
        confirmText: '退回',
        success: async (res) => {
          if (!res.confirm) return
          try {
            const room = await reverseTransfer({
              roomId: this.roomId,
              playerId: this.me.playerId,
              recordId: r.id,
            })
            store.room = room
            room.records.forEach((x: MjRecord) => (this.seen[x.id] = true))
            uni.showToast({ title: '这笔分已退回', icon: 'none' })
          } catch (e) {
            uni.showToast({ title: (e as Error).message || '没退成，再试一次', icon: 'none' })
          }
        },
      })
    },
    copyRecord(r: MjRecord) {
      const kind = r.type === 'dragon' ? '🐉龙 ' : ''
      uni.setClipboardData({
        data: `${kind}${r.fromName} 给 ${r.toName} 转 ${r.amount} 分（${fmtTime(r.ts)}）`,
      })
    },
    async start() {
      if (this.playerCount < 2) {
        uni.showToast({ title: `至少 2 人才能开局，当前 ${this.playerCount} 人`, icon: 'none' })
        return
      }
      try {
        const room = await startRoom({ roomId: this.roomId, hostId: this.me.playerId })
        store.room = room
        uni.showToast({ title: `开局！每人 ${this.startScore} 分`, icon: 'success' })
      } catch (e) {
        uni.showToast({ title: (e as Error).message || '开局失败', icon: 'none' })
      }
    },
    playerOps(p: MjPlayer) {
      uni.showActionSheet({
        itemList: ['改名', '踢出房间', '取消'],
        success: res => {
          const pick = ['改名', '踢出房间', '取消'][res.tapIndex]
          if (pick === '改名') this.renamePrompt(p)
          else if (pick === '踢出房间') this.kickConfirm(p)
        },
      })
    },
    // 每位玩家都能改自己的昵称（房主还能通过卡片上的「···」改别人）
    editMyName() {
      uni.showModal({
        title: '修改我的昵称',
        editable: true,
        placeholderText: this.me.nickname,
        confirmText: '保存',
        success: async res => {
          if (!res.confirm) return
          const name = String(res.content || '').trim()
          if (!name) return uni.showToast({ title: '昵称不能为空', icon: 'none' })
          if (name.length > 8) return uni.showToast({ title: '昵称最多 8 个字', icon: 'none' })
          try {
            const room = await renamePlayer({
              roomId: this.roomId,
              operatorId: this.me.playerId,
              playerId: this.me.playerId,
              nickname: name,
            })
            store.room = room
            // 同步本地身份昵称（后端 users 改名接口预留，先更新展示态）。
            if (store.me) store.me.nickname = name
            uni.showToast({ title: '昵称已更新', icon: 'none' })
          } catch (e) {
            uni.showToast({ title: (e as Error).message || '改名失败', icon: 'none' })
          }
        },
      })
    },
    renamePrompt(p: MjPlayer) {
      uni.showModal({
        title: '修改昵称',
        editable: true,
        placeholderText: '新昵称',
        success: async res => {
          if (!res.confirm || !res.content) return
          try {
            const room = await renamePlayer({
              roomId: this.roomId,
              operatorId: this.me.playerId,
              playerId: p.playerId,
              nickname: res.content,
            })
            store.room = room
            uni.showToast({ title: '已改名', icon: 'none' })
          } catch (e) {
            uni.showToast({ title: (e as Error).message, icon: 'none' })
          }
        },
      })
    },
    kickConfirm(p: MjPlayer) {
      uni.showModal({
        title: '踢出房间',
        content: `确定把 ${p.nickname} 踢出房间吗？\n仅限分数仍为 100 的成员可踢。`,
        confirmText: '踢出',
        confirmColor: '#d94b4b',
        success: async res => {
          if (!res.confirm) return
          try {
            const room = await kickPlayer({
              roomId: this.roomId,
              hostId: this.me.playerId,
              targetId: p.playerId,
            })
            store.room = room
            uni.showToast({ title: '已踢出', icon: 'none' })
          } catch (e) {
            uni.showToast({ title: (e as Error).message, icon: 'none' })
          }
        },
      })
    },
    hostPanel() {
      uni.showActionSheet({
        itemList: ['修改起始分数', '取消'],
        success: res => {
          if (res.tapIndex === 0) this.startPrompt()
        },
      })
    },
    startPrompt() {
      uni.showModal({
        title: '修改起始分数',
        editable: true,
        placeholderText: String(this.room ? this.room.startScore : DEFAULT_START),
        success: async (res) => {
          if (!res.confirm) return
          const score = parseInt(res.content || '', 10)
          if (!Number.isInteger(score) || score <= 0 || score > 100000) {
            return uni.showToast({ title: '请输入 1~100000 的整数', icon: 'none' })
          }
          try {
            const room = await updateStartScore({
              roomId: this.roomId,
              hostId: this.me.playerId,
              startScore: score,
            })
            store.room = room
            uni.showToast({ title: '起始分数已更新', icon: 'none' })
          } catch (e) {
            uni.showToast({ title: (e as Error).message, icon: 'none' })
          }
        },
      })
    },
    // 房主点「结算」：发起待确认请求；已发起时再点 = 撤回
    async settle() {
      if (!this.room) return
      if (this.room.status === 'settled') {
        return this.goSettle()
      }
      if (this.pendingSettle) {
        return this.cancelSettle()
      }
      uni.showModal({
        title: '发起结算',
        content: '等一位牌友确认就能结算，这期间先暂停记分。现在结算？',
        confirmText: '发起',
        success: async res => {
          if (!res.confirm) return
          try {
            const room = await requestSettle({ roomId: this.roomId, hostId: this.me.playerId })
            store.room = room
            uni.showToast({ title: '已发起，等待玩家确认', icon: 'none' })
          } catch (e) {
            uni.showToast({ title: (e as Error).message || '发起结算失败', icon: 'none' })
          }
        },
      })
    },
    // 房主撤回结算请求（或玩家点「稍后」），恢复记分
    cancelSettle() {
      uni.showModal({
        title: '撤回结算',
        content: '撤回后恢复记分，确定继续本局？',
        confirmText: '撤回',
        success: async res => {
          if (!res.confirm) return
          try {
            const room = await cancelSettle({ roomId: this.roomId, playerId: this.me.playerId })
            store.room = room
            uni.showToast({ title: '已撤回结算', icon: 'none' })
          } catch (e) {
            uni.showToast({ title: (e as Error).message || '撤回失败', icon: 'none' })
          }
        },
      })
    },
    // 玩家点「稍后」：撤回本次结算请求，直接回到记账
    async deferSettle() {
      try {
        const room = await cancelSettle({ roomId: this.roomId, playerId: this.me.playerId })
        store.room = room
        uni.showToast({ title: '稍后结算，继续记账', icon: 'none' })
      } catch (e) {
        uni.showToast({ title: (e as Error).message || '操作失败', icon: 'none' })
      }
    },
    // 玩家点「确认结算」：直接结算，不再弹二次确认
    async confirmSettle() {
      try {
        const { room } = await confirmSettle({ roomId: this.roomId, playerId: this.me.playerId })
        store.room = room
        uni.reLaunch({ url: '/pages/mahjong/settle' })
      } catch (e) {
        uni.showToast({ title: (e as Error).message || '确认结算失败', icon: 'none' })
      }
    },
    goSettle() {
      uni.reLaunch({ url: '/pages/mahjong/settle' })
    },
    leaveConfirm() {
      const isHost = this.isHost
      uni.showModal({
        title: isHost ? '结束房间' : '退出房间',
        content: isHost
          ? '结束后大家都不能再进这桌。牌局还在打的话，先结算。'
          : '退出就看不到这桌的记分记录了。确定退出？',
        confirmText: isHost ? '结束' : '退出',
        confirmColor: '#d94b4b',
        success: async res => {
          if (!res.confirm) return
          try {
            await leaveRoom({ roomId: this.roomId, playerId: this.me.playerId })
            store.room = null
            uni.reLaunch({ url: '/pages/mahjong/index' })
          } catch (e) {
            uni.showToast({ title: (e as Error).message || '操作失败', icon: 'none' })
          }
        },
      })
    },
    copyId() {
      if (this.room) uni.setClipboardData({ data: this.room.roomId })
    },
    shareRoom() {
      if (!this.room) return
      const room = this.room
      let text = `🎴 麻将记账 邀请你进房\n房间号：${room.roomId}\n（${this.playerCount}/${room.capacity} 人，起始 ${this.startScore} 分）`
      // #ifdef H5
      const link = `${location.origin}${location.pathname}#/pages/mahjong/index?room=${room.roomId}`
      text += `\n点链接直接进房：${link}`
      // #endif
      text += '\n浏览器打开页面，输入房间号即可加入'
      uni.setClipboardData({
        data: text,
        success: () => uni.showToast({ title: '邀请信息已复制', icon: 'none' }),
      })
    },
  },
}
</script>

<style scoped>
.room {
  padding: 24rpx 28rpx 220rpx;
}

.topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.top-left {
  display: flex;
  align-items: center;
  gap: 16rpx;
}

.rid {
  font-size: 40rpx;
  font-weight: 900;
  color: #1f7a49;
  letter-spacing: 2rpx;
}

.copy {
  font-size: 22rpx;
  color: #2f7a52;
  background: #eef3f0;
  padding: 6rpx 18rpx;
  border-radius: 10rpx;
}

.invite {
  font-size: 26rpx;
  color: #2f7a52;
  background: #eef3f0;
  padding: 10rpx 22rpx;
  border-radius: 14rpx;
}

.meta {
  display: flex;
  align-items: center;
  gap: 12rpx;
  margin-top: 14rpx;
  font-size: 24rpx;
  color: #6b7a72;
}

.dot {
  opacity: 0.5;
}

.host-tag {
  background: #f6c453;
  color: #5b3d06;
  font-size: 20rpx;
  padding: 2rpx 12rpx;
  border-radius: 8rpx;
  font-weight: 600;
}

/* 等待 */
.waiting {
  margin-top: 30rpx;
  padding: 40rpx 36rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.w-title {
  font-size: 34rpx;
  font-weight: 700;
}

.w-sub {
  margin: 14rpx 0 30rpx;
  font-size: 26rpx;
  color: #7a8a80;
}

.w-wait {
  font-size: 26rpx;
  color: #9aa7a0;
}

/* 我的分数：只在自己界面可见，位于卡片上方 */
.score-bar {
  margin-top: 26rpx;
  padding: 22rpx 28rpx;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.score-left {
  display: flex;
  flex-direction: column;
  gap: 6rpx;
}

.score-label {
  font-size: 26rpx;
  color: #6b7a72;
}

.score-sub {
  font-size: 22rpx;
  color: #9aa7a0;
}

.score-right {
  display: flex;
  align-items: baseline;
  gap: 16rpx;
}

.score-val {
  font-size: 64rpx;
  font-weight: 900;
  color: #1f7a49;
  line-height: 1;
}

.score-net {
  font-size: 24rpx;
  font-weight: 700;
  padding: 4rpx 14rpx;
  border-radius: 10rpx;
}

.score-net.up {
  color: #1f7a49;
  background: #e9f5ee;
}

.score-net.down {
  color: #c0392b;
  background: #fdeceb;
}

.score-net.flat {
  color: #6b7a72;
  background: #eef3f0;
}

/* 分数面板 */
.grid {
  display: flex;
  flex-wrap: wrap;
  gap: 20rpx;
  margin-top: 26rpx;
}

.pcard {
  position: relative;
  overflow: hidden;
  border-radius: 24rpx;
  border: 3rpx solid transparent;
  background: linear-gradient(135deg, #2f9e63, #1f7a49);
  min-height: 200rpx;
}

.grid.n2 .pcard {
  width: calc(50% - 10rpx);
}

.grid.n3 .pcard,
.grid.n4 .pcard {
  width: calc(50% - 10rpx);
}

.grid.n5 .pcard,
.grid.n6 .pcard {
  width: calc(33.333% - 14rpx);
}

.pcard.me {
  border-color: #f6c453;
  box-shadow: 0 0 0 5rpx rgba(246, 196, 83, 0.3), 0 10rpx 30rpx rgba(0, 0, 0, 0.12);
}

/* 卡片背景：微信头像铺满 */
.card-bg {
  position: absolute;
  left: 0;
  top: 0;
  width: 100%;
  height: 100%;
}

.card-body {
  position: relative;
  min-height: 200rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-end;
  padding: 14rpx 12rpx 18rpx;
  background: linear-gradient(180deg, rgba(0, 0, 0, 0) 35%, rgba(0, 0, 0, 0.58) 100%);
  box-sizing: border-box;
}

.pname {
  color: #ffffff;
  font-size: 28rpx;
  font-weight: 700;
  min-width: 0;
  max-width: 100%;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  text-shadow: 0 2rpx 6rpx rgba(0, 0, 0, 0.6);
}

.pname-row {
  display: flex;
  align-items: center;
  gap: 8rpx;
  max-width: 100%;
}

.pname-edit {
  font-size: 22rpx;
  color: #ffe9a8;
  text-shadow: 0 2rpx 6rpx rgba(0, 0, 0, 0.6);
}

.ops {
  position: absolute;
  right: 6rpx;
  top: 4rpx;
  z-index: 2;
  font-size: 32rpx;
  color: #ffffff;
  padding: 6rpx 14rpx;
  text-shadow: 0 2rpx 6rpx rgba(0, 0, 0, 0.5);
}

/* 流水 */
.records {
  margin-top: 36rpx;
}

.rec-head {
  display: flex;
  align-items: baseline;
  gap: 16rpx;
  margin-bottom: 16rpx;
}

.rec-title {
  font-size: 30rpx;
  font-weight: 800;
  color: #1f2d26;
}

.rec-count {
  font-size: 24rpx;
  color: #9aa7a0;
}

.rec-empty {
  padding: 40rpx;
  text-align: center;
  color: #9aa7a0;
  font-size: 26rpx;
}

.rec {
  padding: 20rpx 26rpx;
  margin-bottom: 16rpx;
  border-left: 8rpx solid #2f9e63;
}

.rec.rec-fx {
  border-left-color: #f6c453;
  background: linear-gradient(90deg, #fff8e1, #ffffff);
  border-radius: 20rpx;
  box-shadow: 0 8rpx 22rpx rgba(232, 148, 47, 0.28);
}

.rec.reverse {
  opacity: 0.75;
  border-left-color: #9aa7a0;
}

.rec-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.rec-sub {
  font-size: 30rpx;
  font-weight: 600;
  color: #33453b;
}

.rec-amt {
  font-size: 30rpx;
  font-weight: 800;
  color: #1f7a49;
}

.rec-amt.rec-fx {
  font-size: 36rpx;
  color: #c07f15;
}

.rec-bottom {
  display: flex;
  align-items: center;
  margin-top: 10rpx;
  gap: 12rpx;
}

.rec-kind {
  font-size: 22rpx;
  color: #9aa7a0;
}

.fx-badge {
  font-size: 22rpx;
  font-weight: 700;
  color: #8a6d1d;
  background: #fff3d0;
  border-radius: 8rpx;
  padding: 2rpx 12rpx;
}

.reverse-badge {
  font-size: 22rpx;
  color: #5b7a6c;
  background: #edf3ef;
  border-radius: 8rpx;
  padding: 2rpx 12rpx;
}

.rec-time {
  margin-left: auto;
  font-size: 22rpx;
  color: #c0c9c3;
}

/* 已结算横幅 */
.settled-bar {
  margin-top: 30rpx;
  padding: 26rpx 30rpx;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.sb-text {
  font-size: 30rpx;
  font-weight: 700;
}

.go-settle {
  color: #c07f15;
  font-weight: 700;
  font-size: 28rpx;
}

/* 结算待确认横幅 */
.pending-bar {
  margin-top: 26rpx;
  padding: 22rpx 26rpx;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 18rpx;
  border: 2rpx solid #f0d9a6;
  background: linear-gradient(90deg, #fff9ec, #ffffff);
}

.pb-left {
  display: flex;
  flex-direction: column;
  gap: 6rpx;
  min-width: 0;
}

.pb-title {
  font-size: 28rpx;
  font-weight: 800;
  color: #8a6d1d;
}

.pb-sub {
  font-size: 22rpx;
  color: #9a8a63;
}

.pb-detail {
  font-size: 24rpx;
  color: #5b4a1f;
  margin-top: 6rpx;
  line-height: 1.45;
}

/* 底部 */
.foot {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 70;
  background: #ffffff;
  box-shadow: 0 -4rpx 16rpx rgba(0, 0, 0, 0.06);
  border-top: 2rpx solid rgba(0, 0, 0, 0.06);
  padding: 20rpx 32rpx 20rpx;
  display: flex;
  flex-direction: column;
  align-items: stretch;
}

.settle-btn {
  height: 88rpx;
}

/* 玩家待确认：稍后 + 确认结算并排，稍后在左 */
.settle-actions {
  display: flex;
  align-items: stretch;
  gap: 18rpx;
}

.later-btn {
  flex: 0 0 30%;
  display: flex;
  align-items: center;
  justify-content: center;
  height: 88rpx;
  border-radius: 16rpx;
  background: #eef3f0;
  color: #5b7a6c;
  font-size: 30rpx;
  font-weight: 700;
}

.confirm-btn {
  flex: 1;
}

.foot-links {
  display: flex;
  justify-content: center;
  gap: 18rpx;
  margin-top: 16rpx;
}

.fl {
  font-size: 24rpx;
  color: #5b7a6c;
}

.sep {
  opacity: 0.4;
}

.dim {
  opacity: 0.5;
}

/* 加载兜底 */
.loading {
  padding-top: 240rpx;
  text-align: center;
}

.loading-txt {
  color: #9aa7a0;
  font-size: 28rpx;
}

/* ===== 待确认收款横幅 ===== */
.pending-transfer {
  margin-bottom: 24rpx;
  border: 2rpx solid #f6c453;
  background: linear-gradient(90deg, #fff9ec, #ffffff);
}
.pt-head {
  margin-bottom: 16rpx;
}
.pt-title {
  font-size: 28rpx;
  font-weight: 700;
  color: #8a6d1d;
}
.pt-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 18rpx 0;
  border-top: 2rpx solid #f3ead0;
}
.pt-info {
  display: flex;
  flex-direction: column;
  gap: 6rpx;
}
.pt-from {
  font-size: 30rpx;
  font-weight: 700;
  color: #1f2d26;
}
.pt-amount {
  font-size: 26rpx;
  color: #5b7a6c;
}
.pt-dragon {
  color: #c07f15;
}
.pt-actions {
  display: flex;
  align-items: center;
  gap: 16rpx;
  flex-shrink: 0;
}
.pt-confirm {
  height: 72rpx;
  min-width: 168rpx;
  padding: 0 24rpx;
  font-size: 28rpx;
}
.pt-reject {
  height: 72rpx;
  line-height: 72rpx;
  padding: 0 24rpx;
  border-radius: 16rpx;
  font-size: 28rpx;
  color: #d94b4b;
  background: #fdeceb;
}

/* 流水状态徽章 */
.status-badge {
  font-size: 20rpx;
  padding: 2rpx 12rpx;
  border-radius: 8rpx;
  margin-right: 8rpx;
}
.status-badge.pending {
  color: #8a6d1d;
  background: #fff3d0;
}
.status-badge.rejected {
  color: #d94b4b;
  background: #fdeceb;
}
/* 待确认/已拒收流水弱化 */
.rec.dim {
  opacity: 0.55;
}
</style>
