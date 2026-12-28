// 与后端 proto/linzhouji/v1 及 HTTP 响应对齐的 TS 类型。
// 字段名与后端 JSON（camelCase）严格一致，改契约时两边同步。

export interface User {
  id: number
  nickname: string
  avatarUrl: string
  // 服务端派生字段：头像与自定义昵称都填好才为 true，前端据此弹资料补全引导。
  profileCompleted: boolean
  createdAt: number
}

export interface LoginResult {
  token: string
  user: User
  isNewUser: boolean
}

export interface ModuleInfo {
  id: string
  name: string
  version: string
  enabled: boolean
  entryPath: string
  sort: number
}

export interface RoomSettings {
  bottleSize: number
  unitName: string
  allowDebt: boolean
  initialScore: number
  title: string
}

export type RoomSettingsPatch = Partial<
  Pick<RoomSettings, 'bottleSize' | 'unitName' | 'allowDebt' | 'title'>
>

export interface RoomLocation {
  name: string
  address: string
  latitude: number
  longitude: number
}

export interface Room {
  previousRoomCode: string
  code: string
  settings: RoomSettings
  ownerUserId: number
  status: 'active' | 'closed'
  version: number
  createdAt: number
  location: RoomLocation
  closedAt: number
}

export interface RoomMember {
  userId: number
  nickname: string
  avatarUrl: string
  role: 'owner' | 'admin' | 'member'
  joinedAt: number
  isGuest: boolean
}

export interface RoomSnapshot {
  room: Room
  members: RoomMember[]
}

export interface RoomSummary {
  code: string
  title: string
  location: RoomLocation
  status: 'active' | 'closed'
  memberCount: number
  myRole: string
  createdAt: number
  closedAt: number
}

export interface RoomShareInfo {
  code: string
  title: string
  location: RoomLocation
  createdAt: number
  closedAt: number
  memberCount: number
  pagePath: string
  scene: string
}

export interface ListMyRoomsResponse {
  rooms: RoomSummary[]
  nextCursor: number
}

export interface BottleUnits {
  bottles: number
  units: number
  inDebt: boolean
}

export interface MemberScore {
  userId: number
  nickname: string
  avatarUrl: string
  role: string
  balance: number
  drunkTotal: number
  clearedBottles: number
  isGuest: boolean
  display: BottleUnits
}

export interface RankCard {
  kind: 'drunk_most' | 'debt_most' | 'top_balance' | 'total_bottles'
  title: string
  userId: number
  nickname: string
  valueText: string
}

export interface ScoreView {
  members: MemberScore[]
  rankCards: RankCard[]
}

export interface DrinkRecord {
  kind: 'score' | 'bottle'
  id: number
  roomCode: string
  targetUserId: number
  targetNickname: string
  delta: number
  operatorUserId: number
  operatorNickname: string
  remark: string
  revoked: boolean
  createdAt: number
}

export interface RecordsResponse {
  records: DrinkRecord[]
  nextCursor: number
}

// 统一错误信封，对应后端 apperr.Error。
export interface ApiErrorBody {
  error: {
    code: string
    message: string
  }
}

export interface PreviousMember {
  userId: number
  nickname: string
  balance: number
  isGuest: boolean
}
export interface PreviousSession {
  roomCode: string
  title: string
  closedAt: number
  bottleSize: number
  unitName: string
  canRestart: boolean
  members: PreviousMember[]
}
export interface PreviousSessionResponse {
  session: PreviousSession | null
}
