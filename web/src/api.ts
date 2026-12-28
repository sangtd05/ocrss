import { useClientService } from '@opencloud-eu/web-pkg'

const API = '/news/api'

export type ItemStatus = 'unread' | 'read' | 'starred'
export type ThemeName = 'system' | 'light' | 'sepia' | 'night'
export type LayoutMode = '3column' | '2column'
export type ItemViewMode = 'readable' | 'full'

export interface MediaLink {
  url: string
  type: 'image' | 'audio' | 'video' | 'thumb'
  description?: string
}

export interface Folder {
  id: number
  title: string
  is_expanded: boolean
  position: number
}

export interface Feed {
  id: number
  folder_id: number | null
  title: string
  description: string
  link: string
  feed_link: string
  icon: string | null
  position: number
}

export interface Item {
  id: number
  guid: string
  feed_id: number
  title: string
  link: string
  content?: string
  date: string
  status: ItemStatus
  media_links: MediaLink[] | null
}

export interface FeedStat {
  feed_id: number
  unread: number
  starred: number
}

export interface StatusResponse {
  running: number
  refresh: boolean
  stats: FeedStat[] | null
}

export interface StorageResponse {
  items: number
  bytes: number
}

export interface ItemListResponse {
  list: Item[]
  has_more: boolean
}

export interface Settings {
  filter: string
  feed: string
  feed_list_width: number
  item_list_width: number
  sort_newest_first: boolean
  theme_name: ThemeName
  theme_font: string
  theme_size: number
  refresh_rate: number
  language: string
  layout: LayoutMode
  items_keep_size: number
  items_keep_days: number
  item_view_mode: ItemViewMode
  unread_hide_empty: boolean
}

export type SettingsUpdateData = Partial<Settings>

export interface FeedLink {
  url: string
  title: string
}

export type FeedCreateResponse =
  | { status: 'success'; feed: Feed }
  | { status: 'multiple'; choice: FeedLink[] }
  | { status: 'notfound' }

export interface FeedUpdateData {
  title?: string
  folder_id?: number | null
  feed_link?: string
  position?: number
  icon?: string | null
}

export interface RefreshPlanFeed {
  feed_id: number
  title: string
  weekly_items: number
  interval_seconds: number
  last_refreshed: number
  next_refresh: number
}

export interface RefreshPlanResponse {
  refresh_rate: number
  auto_refresh: boolean
  feeds: RefreshPlanFeed[] | null
}

export type Selection =
  | { kind: 'all' }
  | { kind: 'unread' }
  | { kind: 'starred' }
  | { kind: 'folder'; id: number }
  | { kind: 'feed'; id: number }

export interface ListParams {
  folder_id?: number
  feed_id?: number
  status?: ItemStatus
  search?: string
  oldest_first?: boolean
  after?: number
}

export function selectionKey(sel: Selection): string {
  if (sel.kind === 'feed' || sel.kind === 'folder') return `${sel.kind}-${sel.id}`
  return sel.kind
}

export function useRssApi() {
  const client = useClientService()
  const http = client.httpAuthenticated

  async function get<T>(path: string, params: Record<string, string | number | boolean | undefined> = {}): Promise<T> {
    const { data } = await http.get(`${API}${path}`, { params })
    return data as T
  }

  async function post<T>(path: string, body: unknown = {}): Promise<T> {
    const { data } = await http.post(`${API}${path}`, body)
    return data as T
  }

  async function put(path: string, body?: unknown, params?: Record<string, string | number | undefined>): Promise<void> {
    await http.put(`${API}${path}`, body ?? null, params ? { params } : undefined)
  }

  async function del(path: string): Promise<void> {
    await http.delete(`${API}${path}`)
  }

  return {
    folders: {
      list: (): Promise<Folder[]> => get('/folders'),
      create: (title: string): Promise<Folder> => post('/folders', { title }),
      update: (id: number, data: { title?: string; is_expanded?: boolean; position?: number }) => put(`/folders/${id}`, data),
      remove: (id: number) => del(`/folders/${id}`)
    },
    feeds: {
      list: (): Promise<Feed[]> => get('/feeds'),
      create: (url: string, title: string, folderId: number | null): Promise<FeedCreateResponse> =>
        post('/feeds', { url, title, folder_id: folderId }),
      update: (id: number, data: FeedUpdateData) => put(`/feeds/${id}`, data),
      remove: (id: number) => del(`/feeds/${id}`),
      refreshAll: () => post('/feeds/refresh', {}),
      refreshOne: (id: number) => post(`/feeds/${id}/refresh`, {}),
      refreshPlan: (): Promise<RefreshPlanResponse> => get('/feeds/refresh_plan'),
      errors: (): Promise<Record<string, string>> => get('/feeds/errors')
    },
    items: {
      list: (params: ListParams): Promise<ItemListResponse> => get('/items', params as Record<string, string | number | boolean | undefined>),
      get: (id: number): Promise<Item> => get(`/items/${id}`),
      update: (id: number, status: ItemStatus) => put(`/items/${id}`, { status }),
      markRead: (params: { feed_id?: number; folder_id?: number }) => put('/items', undefined, params)
    },
    settings: {
      get: (): Promise<Settings> => get('/settings'),
      update: (data: SettingsUpdateData): Promise<Settings> => {
        return http.put(`${API}/settings`, data).then((res) => res.data as Settings)
      }
    },
    image: (url: string, ref?: string): Promise<Blob> => {
      return http.get(`${API}/image`, { params: { url, ref }, responseType: 'blob' }).then((res) => res.data as Blob)
    },
    status: (): Promise<StatusResponse> => get('/status'),
    storage: (): Promise<StorageResponse> => get('/storage'),
    crawl: (url: string): Promise<{ content: string }> => {
      return http.get('/news/page', { params: { url } }).then((res) => res.data as { content: string })
    },
    importOpml: async (file: File): Promise<void> => {
      const form = new FormData()
      form.append('opml', file)
      await http.post('/news/opml/import', form)
    },
    exportOpml: async (): Promise<string> => {
      const { data } = await http.get('/news/opml/export', { responseType: 'text' })
      return typeof data === 'string' ? data : String(data)
    }
  }
}

export function apiError(e: unknown): string {
  const err = e as any
  const data = err?.response?.data
  if (typeof data === 'string' && data.trim()) return data
  if (data?.message) return String(data.message)
  if (data?.error) return String(data.error)
  if (err?.response?.status) return `Request failed (${err.response.status})`
  return err?.message || 'Request failed'
}
