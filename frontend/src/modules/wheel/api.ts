import { http } from '@/api/request'

export interface WheelItem {
  id: number
  label: string
  source: 'default' | 'custom'
  createdAt: number
}

const itemsPath = '/wheel/items'

export async function listWheelItems(): Promise<WheelItem[]> {
  return (await http.get<{ items: WheelItem[] }>(itemsPath)).items
}

export async function addWheelItem(label: string): Promise<WheelItem> {
  return (await http.post<{ item: WheelItem }>(itemsPath, { label })).item
}

export function removeWheelItem(id: number): Promise<void> {
  return http.del<void>(`${itemsPath}/${id}`)
}

export async function resetWheelItems(): Promise<WheelItem[]> {
  return (await http.post<{ items: WheelItem[] }>(`${itemsPath}/reset`)).items
}
