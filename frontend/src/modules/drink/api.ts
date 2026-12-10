// drink 模块 HTTP 调用，类型对齐后端 drink 接口。
import { http } from '@/api/request'
import type { RecordsResponse, ScoreView } from '@/types/api'

export function getScoreboard(roomCode: string): Promise<ScoreView> {
  return http.get<ScoreView>(`/rooms/${roomCode}/drink/scoreboard`)
}

export function listRecords(
  roomCode: string,
  cursor = 0,
  limit = 20,
): Promise<RecordsResponse> {
  return http.get<RecordsResponse>(
    `/rooms/${roomCode}/drink/records?cursor=${cursor}&limit=${limit}`,
  )
}

export interface CreateRecordPayload {
  targetUserId: number
  delta: number
  remark?: string
}

export function createRecord(roomCode: string, payload: CreateRecordPayload) {
  return http.post(`/rooms/${roomCode}/drink/records`, payload)
}

export function revokeRecord(roomCode: string, recordId: number) {
  return http.post(`/rooms/${roomCode}/drink/records/${recordId}/revoke`)
}
