export type RoomStatusFilter = 'all' | 'active' | 'closed'
export function matchesRoomStatus(
  status: string,
  filter: RoomStatusFilter,
): boolean {
  if (filter === 'all') return true
  const active =
    status === 'active' || status === 'waiting' || status === 'playing'
  return filter === 'active' ? active : !active
}
