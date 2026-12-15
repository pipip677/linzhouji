// 房间模块：开房/进房/快照/退房/历史/地点/分享/小程序码。
import { ApiError, getToken, http } from '@/api/request'
import { API_V1 } from '@/config'
import type {
  ListMyRoomsResponse,
  RoomLocation,
  RoomMember,
  RoomSettings,
  RoomSettingsPatch,
  RoomShareInfo,
  RoomSummary,
  RoomSnapshot,
} from '@/types/api'

export interface CreateRoomPayload {
  previousRoomCode?: string
  settings?: Partial<RoomSettings>
  location?: Partial<RoomLocation>
}

export function createRoom(
  payload: CreateRoomPayload = {},
): Promise<RoomSnapshot> {
  return http.post<RoomSnapshot>('/rooms', payload)
}

export function joinRoom(code: string): Promise<RoomSnapshot> {
  return http.post<RoomSnapshot>(`/rooms/${code}/join`)
}

export function addGuest(code: string, nickname: string): Promise<RoomMember> {
  return http.post<RoomMember>(`/rooms/${code}/guests`, { nickname })
}

export function closeRoom(code: string): Promise<void> {
  return http.post<void>(`/rooms/${code}/close`)
}
export function nextRoom(code: string): Promise<RoomSnapshot> {
  return http.post<RoomSnapshot>(`/rooms/${code}/next`)
}

export function leaveRoom(code: string): Promise<void> {
  return http.post<void>(`/rooms/${code}/leave`)
}

export function getRoom(code: string): Promise<RoomSnapshot> {
  return http.get<RoomSnapshot>(`/rooms/${code}`)
}

export function updateRoomSettings(
  code: string,
  settings: RoomSettingsPatch,
): Promise<RoomSnapshot> {
  return http.put<RoomSnapshot>(`/rooms/${code}/settings`, { settings })
}

export function updateLocation(
  code: string,
  location: RoomLocation,
): Promise<RoomSnapshot> {
  return http.put<RoomSnapshot>(`/rooms/${code}/location`, { location })
}

export function listMyRooms(
  status = '',
  cursor = 0,
  limit = 20,
): Promise<ListMyRoomsResponse> {
  const q = `?status=${encodeURIComponent(status)}&cursor=${cursor}&limit=${limit}`
  return http.get<ListMyRoomsResponse>(`/me/rooms${q}`)
}

export async function listAllMyRooms(): Promise<RoomSummary[]> {
  const rooms: RoomSummary[] = []
  let cursor = 0
  do {
    const page = await listMyRooms('', cursor, 100)
    rooms.push(...page.rooms)
    if (page.nextCursor && cursor && page.nextCursor >= cursor)
      throw new Error('房间历史分页异常，请重试')
    cursor = page.nextCursor
  } while (cursor)
  return rooms
}

export function getShareInfo(code: string): Promise<RoomShareInfo> {
  return http.get<RoomShareInfo>(`/rooms/${code}/share`)
}

// 小程序码接口经 header 鉴权返回 image/jpeg 二进制，
// 公共 JSON 客户端不适用，这里用 arraybuffer 单独请求。
export function getRoomQrCode(code: string): Promise<ArrayBuffer> {
  return new Promise((resolve, reject) => {
    uni.request({
      url: `${API_V1}/rooms/${code}/qrcode`,
      method: 'GET',
      header: { Authorization: `Bearer ${getToken()}` },
      responseType: 'arraybuffer',
      success: (res) => {
        if (res.statusCode >= 200 && res.statusCode < 300) {
          resolve(res.data as ArrayBuffer)
          return
        }
        reject(new ApiError('QR_FAILED', '获取小程序码失败', res.statusCode))
      },
      fail: () => reject(new ApiError('NETWORK', '网络异常', 0)),
    })
  })
}
