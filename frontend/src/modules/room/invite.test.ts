import { describe, expect, it } from 'vitest'
import { buildRoomJoinUrl, createQrMatrix } from './invite'
import { parseScanScene } from './scene'

describe('room invite', () => {
  it('builds a public join URL that can be scanned back into the room', () => {
    const url = buildRoomJoinUrl(
      'abc234',
      'https://mingli.bond/linzhouji/',
    )

    expect(url).toBe(
      'https://mingli.bond/linzhouji/#/pages/room/join?room=ABC234',
    )
    expect(parseScanScene(url)).toBe('ABC234')
  })

  it('keeps an API base path when building the web URL', () => {
    expect(buildRoomJoinUrl('HJKMPQ', 'https://example.com/app')).toBe(
      'https://example.com/app/#/pages/room/join?room=HJKMPQ',
    )
  })

  it('creates a square QR matrix with dark and light modules', () => {
    const matrix = createQrMatrix(
      'https://mingli.bond/linzhouji/#/pages/room/join?room=ABC234',
    )
    const modules = matrix.modules.flat()

    expect(matrix.size).toBeGreaterThan(20)
    expect(matrix.modules).toHaveLength(matrix.size)
    expect(matrix.modules[0]).toHaveLength(matrix.size)
    expect(modules).toContain(true)
    expect(modules).toContain(false)
  })
})
