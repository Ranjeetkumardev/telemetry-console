export const CHIP_WIDTH = 116
export const CHIP_HEIGHT = 44
export interface Position { x: number; y: number }
interface Rectangle extends Position { w: number; h: number }

function overlap(a: Rectangle, b: Rectangle) {
  const w = Math.max(0, Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x))
  const h = Math.max(0, Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y))
  return w * h
}

// Prefer a bubble above its pin. Nearby pins, existing labels and map controls reserve space.
export function placeLabels(points: Position[], width: number, height: number): Position[] {
  const blocked: Rectangle[] = [
    { x: width - 45, y: 0, w: 45, h: 74 },
    { x: 0, y: height - 42, w: 135, h: 42 },
    { x: width - 178, y: height - 18, w: 178, h: 18 },
    ...points.map((p) => ({ x: p.x - 5, y: p.y - 5, w: 10, h: 10 })),
  ]
  const above = -CHIP_HEIGHT - 10, left = -CHIP_WIDTH - 11, middle = -CHIP_WIDTH / 2
  const offsets = [
    [middle, above], [12, -22], [left, -22], [middle, 11], [12, above], [left, above],
    [12, 11], [left, 11], [middle, above - 51], [middle, 60], [12, above - 100], [left, 108],
    [middle, 109], [middle, above - 150], [middle, 159],
  ]
  return points.map((pin) => {
    let best = { x: 0, y: 0 }, bestScore = Infinity
    for (const [preference, [dx, dy]] of offsets.entries()) {
      const x = Math.max(3, Math.min(width - CHIP_WIDTH - 3, pin.x + dx))
      const y = Math.max(3, Math.min(height - CHIP_HEIGHT - 3, pin.y + dy))
      const rect = { x, y, w: CHIP_WIDTH, h: CHIP_HEIGHT }
      const collision = blocked.reduce((sum, other) => sum + overlap(rect, other), 0)
      const distance = Math.hypot(x + CHIP_WIDTH / 2 - pin.x, y + CHIP_HEIGHT / 2 - pin.y)
      const score = collision * 20 + distance + preference * 4
      if (score < bestScore) { best = { x, y }; bestScore = score }
    }
    blocked.push({ x: best.x - 3, y: best.y - 3, w: CHIP_WIDTH + 6, h: CHIP_HEIGHT + 6 })
    return best
  })
}