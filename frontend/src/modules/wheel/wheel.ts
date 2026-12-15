const colors = ['#b6d9a7', '#f3da9f', '#94cbb6', '#f1c6a6', '#cae3b4', '#eedcac', '#b2d8ce', '#e8c4b5']

function positiveAngle(degrees: number): number {
  return ((degrees % 360) + 360) % 360
}

function sectorCenter(index: number, count: number): number {
  return (index * 360) / count
}

export function nextRotation(current: number, index: number, count: number): number {
  return current + 4 * 360 + positiveAngle(-sectorCenter(index, count) - current)
}

export function wheelGradient(count: number): string {
  if (!count) return '#e4eee2'
  const step = 360 / count
  const stops = Array.from({ length: count }, (_, index) => {
    const start = index * step
    const end = start + step
    return `${colors[index % colors.length]} ${start}deg ${end - 0.8}deg, #fbfbf0 ${end - 0.8}deg ${end}deg`
  })
  return `conic-gradient(from ${-step / 2}deg, ${stops.join(', ')})`
}

export function labelStyle(index: number, count: number) {
  const center = sectorCenter(index, count)
  const radians = (center * Math.PI) / 180
  const inclination = center > 180 ? center - 270 : center - 90
  return {
    left: `${50 + 32 * Math.sin(radians)}%`,
    top: `${50 - 32 * Math.cos(radians)}%`,
    transform: `translate(-50%, -50%) rotate(${inclination}deg)`,
  }
}
