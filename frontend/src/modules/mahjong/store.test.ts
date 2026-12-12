import { describe, expect, it, beforeEach } from 'vitest'
import { store, playEffect, pushNotice, EFFECT_TYPES } from './store'

describe('mahjong store 特效/通知响应式', () => {
  beforeEach(() => {
    store.effect = null
    store.notice = null
  })

  it('playEffect 写入特效事件（EffectOverlay 组件 watch 的数据源）', () => {
    expect(store.effect).toBeNull()
    playEffect({ type: 'dragon', fromName: '东家', amount: 10 })
    expect(store.effect).not.toBeNull()
    expect(store.effect?.type).toBe('dragon')
    expect(store.effect?.fromName).toBe('东家')
    expect(store.effect?.amount).toBe(10)
    expect(typeof store.effect?.ts).toBe('number')
  })

  it('EFFECT_TYPES 覆盖四种全屏特效', () => {
    expect(EFFECT_TYPES).toEqual(['dragon', 'persimmon', 'bomb', 'wealth'])
  })

  it('pushNotice 普通转账标记 isDragon=false', () => {
    pushNotice({ fromName: '东家', amount: 5, type: 'normal' })
    expect(store.notice?.isDragon).toBe(false)
  })

  it('pushNotice 龙类特效转账标记 isDragon=true（兼容旧 type 字段）', () => {
    pushNotice({ fromName: '东家', amount: 8, type: 'dragon' })
    expect(store.notice?.isDragon).toBe(true)
  })

  it('特效事件整体替换触发响应式（模拟组件 watch 依赖）', () => {
    const seen: Array<unknown> = []
    const read = () => store.effect
    seen.push(read())
    playEffect({ type: 'bomb', fromName: '西家', amount: 20 })
    seen.push(read())
    expect(seen[0]).toBeNull()
    expect(seen[1]).toMatchObject({ type: 'bomb', fromName: '西家', amount: 20 })
  })
})
