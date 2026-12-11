import { describe, expect, it, beforeEach } from 'vitest'
import { store, playDragon, pushNotice } from './store'

describe('mahjong store 特效/通知响应式', () => {
  beforeEach(() => {
    store.dragon = null
    store.notice = null
  })

  it('playDragon 写入龙事件（DragonEffect 组件 watch 的数据源）', () => {
    expect(store.dragon).toBeNull()
    playDragon({ fromName: '东家', amount: 10 })
    expect(store.dragon).not.toBeNull()
    expect(store.dragon?.fromName).toBe('东家')
    expect(store.dragon?.amount).toBe(10)
    expect(typeof store.dragon?.ts).toBe('number')
  })

  it('pushNotice 普通转账标记 isDragon=false', () => {
    pushNotice({ fromName: '东家', amount: 5, type: 'normal' })
    expect(store.notice?.isDragon).toBe(false)
  })

  it('pushNotice 龙转账标记 isDragon=true（兼容旧 type 字段）', () => {
    pushNotice({ fromName: '东家', amount: 8, type: 'dragon' })
    expect(store.notice?.isDragon).toBe(true)
  })

  it('龙事件整体替换触发响应式（模拟组件 watch 依赖）', () => {
    const seen: Array<unknown> = []
    // 模拟 options API computed + watch：每次读取 store.dragon
    const read = () => store.dragon
    seen.push(read())
    playDragon({ fromName: '西家', amount: 20 })
    seen.push(read())
    expect(seen[0]).toBeNull()
    expect(seen[1]).toMatchObject({ fromName: '西家', amount: 20 })
  })
})
