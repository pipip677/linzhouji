import { describe, expect, it } from 'vitest'
import { nextRotation } from './wheel'

describe('nextRotation', () => {
  it('lands the chosen sector under the pointer after successive spins', () => {
    for (let count = 2; count <= 16; count++) {
      let rotation = 0
      for (let index = 0; index < count; index++) {
        const next = nextRotation(rotation, index, count)
        const center = (index * 360) / count
        expect(Math.cos(((next + center) * Math.PI) / 180)).toBeCloseTo(1, 10)
        expect(next - rotation).toBeGreaterThanOrEqual(4 * 360)
        expect(next - rotation).toBeLessThanOrEqual(5 * 360)
        rotation = next
      }
    }
  })
})
