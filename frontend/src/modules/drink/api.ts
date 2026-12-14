// drink 模块 HTTP 调用，类型对齐后端 drink 接口。
import { http } from '@/api/request'
import type {
  DrinkRecord,
  RecordsResponse,
  ScoreView,
  PreviousSessionResponse,
} from '@/types/api'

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
  delta?: number
  kind?: 'score' | 'bottle'
  remark?: string
}

// 总账单读取完整历史，逐页请求不能丢失前面的累计账目
export async function listAllRecords(roomCode: string) {
  const records: DrinkRecord[] = []
  let cursor = 0
  do {
    const page = await listRecords(roomCode, cursor, 100)
    records.push(...page.records)
    if (page.nextCursor && cursor && page.nextCursor >= cursor)
      throw new Error('账单分页异常，请重试')
    cursor = page.nextCursor
  } while (cursor)
  return records
}

export function createRecord(roomCode: string, payload: CreateRecordPayload) {
  return http.post(`/rooms/${roomCode}/drink/records`, payload)
}

export function revokeRecord(roomCode: string, recordId: number) {
  return http.post(`/rooms/${roomCode}/drink/records/${recordId}/revoke`)
}

export function getPreviousSession(
  code = '',
): Promise<PreviousSessionResponse> {
  return http.get<PreviousSessionResponse>(
    code ? `/rooms/${code}/drink/previous` : '/me/drink/previous',
  )
}
