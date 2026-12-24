export type ItemStatus = "unread" | "read" | "starred";

export type MediaLinkType = "image" | "audio" | "video" | "thumb";

export interface MediaLink {
  url: string;
  type: MediaLinkType;
  description?: string;
}

export interface Feed {
  id: number;
  folder_id: number | null;
  title: string;
  description: string;
  link: string;
  feed_link: string;
  icon?: string | null;
  position: number;
}

export interface Folder {
  id: number;
  title: string;
  is_expanded: boolean;
  position: number;
}

export interface Item {
  id: number;
  guid: string;
  feed_id: number;
  title: string;
  link: string;
  content?: string;
  date: string;
  status: ItemStatus;
  media_links: MediaLink[];
}

export interface Settings {
  filter: string;
  feed: string;
  feed_list_width: number;
  item_list_width: number;
  sort_newest_first: boolean;
  theme_name: string;
  theme_font: string;
  theme_size: number;
  refresh_rate: number;
  language: string;
  layout: string;
  items_keep_size: number;
  items_keep_days: number;
  item_view_mode: string;
  unread_hide_empty: boolean;
}

export interface FeedStat {
  feed_id: number;
  unread: number;
  starred: number;
}

export interface StatusResponse {
  running: number;
  refresh: boolean;
  stats: FeedStat[];
}

export interface ItemListResponse {
  list: Item[];
  has_more: boolean;
}

export interface FeedLink {
  url: string;
  title: string;
}

export interface FeedCreateSuccess {
  status: "success";
  feed: Feed;
}

export interface FeedCreateMultiple {
  status: "multiple";
  choice: FeedLink[];
}

export type FeedCreateResponse = FeedCreateSuccess | FeedCreateMultiple | { status: "notfound" };

export interface CrawlResponse {
  content: string;
}

export interface RefreshPlanFeed {
  feed_id: number;
  title: string;
  weekly_items: number;
  interval_seconds: number;
  last_refreshed: number;
  next_refresh: number;
}

export interface RefreshPlanResponse {
  refresh_rate: number;
  auto_refresh: boolean;
  feeds: RefreshPlanFeed[];
}

export interface FeedCreateData {
  url: string;
  title: string;
  folder_id?: number | null;
}

export interface FeedUpdateData {
  title?: string;
  folder_id?: number | null;
  feed_link?: string;
  position?: number;
  icon?: string | null;
}

export interface FolderCreateData {
  title: string;
}

export interface FolderUpdateData {
  title?: string;
  is_expanded?: boolean;
  position?: number;
}

export interface ItemUpdateData {
  status?: ItemStatus;
}

export interface ItemListQuery {
  feed_id?: string;
  folder_id?: string;
  status?: string;
  search?: string;
  oldest_first?: boolean;
  after?: number;

  [key: string]: string | number | boolean | undefined;
}

export interface ItemMarkQuery {
  feed_id?: string;
  folder_id?: string;
  before?: number;

  [key: string]: string | number | undefined;
}

export interface SettingsUpdateData {
  filter?: string;
  feed?: string;
  feed_list_width?: number;
  item_list_width?: number;
  sort_newest_first?: boolean;
  theme_name?: string;
  theme_font?: string;
  theme_size?: number;
  refresh_rate?: number;
  language?: string;
  layout?: string;
  items_keep_size?: number;
  items_keep_days?: number;
  item_view_mode?: string;
  unread_hide_empty?: boolean;
}
