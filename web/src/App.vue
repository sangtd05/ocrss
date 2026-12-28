<template>
  <div class="rss-app" :class="themeClass" :style="appStyle" @click="closeMenus">
    <aside v-if="sidebarShown" class="rss-sidebar">
      <div class="rss-sidebar-cta">
        <button class="add-feed-btn" @click.stop="openAddFeed(null)"><Plus :size="16" /> Add feed</button>
      </div>

      <div class="rss-section-head">
        <span>Subscriptions</span>
        <span class="section-actions">
          <button class="icon-btn small" title="Refresh all" :disabled="refreshing" @click.stop="refreshAll">
            <RefreshCw :size="15" :class="{ spinning: refreshing }" />
          </button>
          <button class="icon-btn small" title="New folder" @click.stop="openAddFolder">
            <FolderPlus :size="16" />
          </button>
        </span>
      </div>

      <nav class="rss-nav">
        <button class="nav-tab" :class="{ active: selection.kind === 'all' }" title="All articles" aria-label="All articles" @click="chooseSelection({ kind: 'all' })">
          <Inbox :size="17" />
        </button>
        <button class="nav-tab" :class="{ active: selection.kind === 'unread' }" title="Unread" aria-label="Unread" @click="chooseSelection({ kind: 'unread' })">
          <CircleDot :size="17" />
        </button>
        <button class="nav-tab" :class="{ active: selection.kind === 'starred' }" title="Starred" aria-label="Starred" @click="chooseSelection({ kind: 'starred' })">
          <Star :size="17" />
        </button>
      </nav>

      <div class="rss-tree">
        <div v-if="!folders.length && !feeds.length && !loadingSidebar" class="empty-tree">
          No subscriptions yet. Add a feed to get started.
        </div>

        <div v-for="folder in visibleFolders" :key="'folder-' + folder.id" class="folder-block">
          <div
            class="nav-row folder-row"
            :class="{ active: selection.kind === 'folder' && selection.id === folder.id, 'drop-into': folderDropId === folder.id }"
            :style="{ paddingLeft: '4px' }"
            @click="chooseSelection({ kind: 'folder', id: folder.id })"
            @dragover.prevent="onFolderDragOver(folder, $event)"
            @dragleave="onFolderDragLeave(folder, $event)"
            @drop.prevent="onFolderDrop(folder, $event)"
          >
            <button class="chev-btn" :title="folder.is_expanded ? 'Collapse' : 'Expand'" @click.stop="toggleFolder(folder)">
              <ChevronDown v-if="folder.is_expanded" :size="14" />
              <ChevronRight v-else :size="14" />
            </button>
            <FolderOpen v-if="folder.is_expanded" :size="16" class="folder-ico" />
            <Folder v-else :size="16" class="folder-ico" />
            <span class="folder-name">{{ folder.title }}</span>
            <span v-if="folderUnread(folder.id)" class="count-pill">{{ folderUnread(folder.id) }}</span>
            <button class="more-btn" title="Folder actions" @click.stop="openMenu('folder', folder.id, $event)"><MoreHorizontal :size="16" /></button>
          </div>
          <div v-if="menu && menu.kind === 'folder' && menu.id === folder.id" class="popover-menu" :style="menuStyle">
            <button @click.stop="openAddFeed(folder.id)"><Plus :size="14" /> Add feed here</button>
            <button @click.stop="openRenameFolder(folder)"><Pencil :size="14" /> Rename</button>
            <button @click.stop="markFolderRead(folder)"><Check :size="14" /> Mark all read</button>
            <button @click.stop="moveFolder(folder, -1)"><ArrowUp :size="14" /> Move up</button>
            <button @click.stop="moveFolder(folder, 1)"><ArrowDown :size="14" /> Move down</button>
            <button class="danger" @click.stop="openDeleteFolder(folder)"><Trash2 :size="14" /> Delete folder</button>
          </div>
          <div v-show="folder.is_expanded" class="folder-feeds">
            <div v-for="feed in feedsInFolder(folder.id)" :key="'feed-' + feed.id" class="feed-wrap">
              <div
                class="nav-row feed-row"
                :class="{ active: selection.kind === 'feed' && selection.id === feed.id, unread: feedUnread(feed.id) > 0, dragging: dragFeedId === feed.id, 'drop-before': dropTarget?.feedId === feed.id && dropTarget.before, 'drop-after': dropTarget?.feedId === feed.id && !dropTarget.before }"
                draggable="true"
                @click="chooseSelection({ kind: 'feed', id: feed.id })"
                @dragstart="startFeedDrag(feed, $event)"
                @dragend="endFeedDrag"
                @dragover.prevent="onFeedDragOver(feed, $event)"
                @dragleave="onFeedDragLeave(feed, $event)"
                @drop.prevent="onFeedDrop(feed, $event)"
              >
                <span class="feed-ico">
                  <img v-if="feed.icon" :src="feed.icon" alt="" />
                  <Rss v-else :size="15" />
                </span>
                <span class="feed-name" :title="feed.title">{{ feed.title }}</span>
                <span v-if="feedErrors[feed.id]" class="error-dot" :title="feedErrors[feed.id]"><AlertTriangle :size="14" /></span>
                <span v-if="feedUnread(feed.id)" class="count-pill">{{ feedUnread(feed.id) }}</span>
                <button class="more-btn" title="Feed actions" @click.stop="openMenu('feed', feed.id, $event)"><MoreHorizontal :size="16" /></button>
              </div>
              <div v-if="menu && menu.kind === 'feed' && menu.id === feed.id" class="popover-menu" :style="menuStyle">
                <button @click.stop="refreshFeed(feed)"><RefreshCw :size="14" /> Refresh</button>
                <button @click.stop="openEditFeed(feed)"><Pencil :size="14" /> Edit feed</button>
                <button @click.stop="openMoveFeed(feed)"><FolderInput :size="14" /> Move to folder</button>
                <button @click.stop="openIconPicker(feed)"><ImageIcon :size="14" /> Change icon</button>
                <button @click.stop="markFeedRead(feed)"><Check :size="14" /> Mark all read</button>
                <button @click.stop="moveFeed(feed, -1)"><ArrowUp :size="14" /> Move up</button>
                <button @click.stop="moveFeed(feed, 1)"><ArrowDown :size="14" /> Move down</button>
                <button class="danger" @click.stop="openDeleteFeed(feed)"><Trash2 :size="14" /> Delete feed</button>
              </div>
            </div>
          </div>
        </div>

        <div v-for="feed in visibleUngrouped" :key="'feed-' + feed.id" class="feed-wrap">
          <div
            class="nav-row feed-row"
            :class="{ active: selection.kind === 'feed' && selection.id === feed.id, unread: feedUnread(feed.id) > 0, dragging: dragFeedId === feed.id, 'drop-before': dropTarget?.feedId === feed.id && dropTarget.before, 'drop-after': dropTarget?.feedId === feed.id && !dropTarget.before }"
            draggable="true"
            @click="chooseSelection({ kind: 'feed', id: feed.id })"
            @dragstart="startFeedDrag(feed, $event)"
            @dragend="endFeedDrag"
            @dragover.prevent="onFeedDragOver(feed, $event)"
            @dragleave="onFeedDragLeave(feed, $event)"
            @drop.prevent="onFeedDrop(feed, $event)"
          >
            <span class="feed-ico">
              <img v-if="feed.icon" :src="feed.icon" alt="" />
              <Rss v-else :size="15" />
            </span>
            <span class="feed-name" :title="feed.title">{{ feed.title }}</span>
            <span v-if="feedErrors[feed.id]" class="error-dot" :title="feedErrors[feed.id]"><AlertTriangle :size="14" /></span>
            <span v-if="feedUnread(feed.id)" class="count-pill">{{ feedUnread(feed.id) }}</span>
            <button class="more-btn" title="Feed actions" @click.stop="openMenu('feed', feed.id, $event)"><MoreHorizontal :size="16" /></button>
          </div>
          <div v-if="menu && menu.kind === 'feed' && menu.id === feed.id" class="popover-menu" :style="menuStyle">
            <button @click.stop="refreshFeed(feed)"><RefreshCw :size="14" /> Refresh</button>
            <button @click.stop="openEditFeed(feed)"><Pencil :size="14" /> Edit feed</button>
            <button @click.stop="openMoveFeed(feed)"><FolderInput :size="14" /> Move to folder</button>
            <button @click.stop="openIconPicker(feed)"><ImageIcon :size="14" /> Change icon</button>
            <button @click.stop="markFeedRead(feed)"><Check :size="14" /> Mark all read</button>
            <button @click.stop="moveFeed(feed, -1)"><ArrowUp :size="14" /> Move up</button>
            <button @click.stop="moveFeed(feed, 1)"><ArrowDown :size="14" /> Move down</button>
            <button class="danger" @click.stop="openDeleteFeed(feed)"><Trash2 :size="14" /> Delete feed</button>
          </div>
        </div>
      </div>

      <div class="rss-sidebar-bottom">
        <button class="quiet-action" @click.stop="openSettings"><Settings :size="15" /> RSS settings</button>
        <input ref="fileInput" type="file" accept=".opml,.xml,text/xml,text/x-opml" class="hidden-input" @change="onImportFile" />
      </div>
    </aside>

    <main class="rss-main">
      <header class="rss-list-head">
        <div class="list-title-row">
          <div class="title-left">
            <button v-if="settings.layout === '2column'" class="icon-btn" title="Toggle subscriptions" @click.stop="sidebarVisible = !sidebarVisible">
              <SlidersHorizontal :size="17" />
            </button>
            <h1 class="list-title">{{ currentTitle }}</h1>
            <span v-if="items.length > 0" class="subtle-count">{{ selectedCountLabel }}</span>
          </div>
          <div class="head-actions">
            <button class="ghost-btn small" title="Refresh all feeds" :disabled="refreshing" @click="refreshAll">
              <RefreshCw :size="14" :class="{ spinning: refreshing }" />
              Refresh
            </button>
            <button class="ghost-btn small" title="Mark all in current view as read" @click="markCurrentRead">
              <Check :size="14" />
              Mark all read
            </button>
          </div>
        </div>
      </header>

      <div class="rss-content">
        <section class="rss-list">
          <div class="list-column-controls">
            <div v-if="selection.kind === 'all' || selection.kind === 'feed' || selection.kind === 'folder'" class="segmented">
              <button :class="{ active: statusFilter === 'all' }" @click="setStatusFilter('all')">All</button>
              <button :class="{ active: statusFilter === 'unread' }" @click="setStatusFilter('unread')">Unread</button>
              <button :class="{ active: statusFilter === 'read' }" @click="setStatusFilter('read')">Read</button>
            </div>
            <button class="ghost-btn small sort-btn" :title="oldestFirst ? 'Oldest first' : 'Newest first'" @click="toggleSort">
              <ArrowUp v-if="oldestFirst" :size="14" />
              <ArrowDown v-else :size="14" />
              {{ oldestFirst ? 'Oldest' : 'Newest' }}
            </button>
            <div class="search-box">
              <Search :size="14" class="search-ico" />
              <input ref="searchInput" v-model="searchQuery" type="search" placeholder="Search articles…" @input="onSearchInput" @keydown.enter="runSearch" />
            </div>
          </div>
          <div v-if="error" class="error-banner"><span>{{ error }}</span><button @click="error = ''"><X :size="14" /></button></div>
          <div v-if="loadingItems" class="list-state"><Loader2 :size="22" class="spinning" /><span>Loading articles…</span></div>
          <div v-else-if="!items.length" class="list-state empty">
            <div class="empty-emoji"><Inbox :size="28" /></div>
            <div>{{ emptyMessage }}</div>
          </div>
          <div v-else class="item-list">
            <div
              v-for="item in items"
              :key="item.id"
              class="item-row"
              :class="{ selected: selected?.id === item.id, unread: item.status === 'unread' }"
              @click="selectItem(item)"
            >
              <span class="unread-dot" :class="{ show: item.status === 'unread' }"></span>
              <div class="item-row-body">
                <div class="item-row-title">{{ item.title || '(untitled)' }}</div>
                <div class="item-row-snippet">{{ snippet(item) }}</div>
                <div class="item-row-meta">
                  <span class="item-feed">{{ feedTitle(item.feed_id) }}</span>
                  <span>{{ timeAgo(item.date) }}</span>
                  <Star v-if="item.status === 'starred'" :size="12" class="star-mark" fill="currentColor" />
                </div>
              </div>
              <img v-if="itemThumbs[item.id]" class="item-thumb" :src="itemThumbs[item.id]" alt="" loading="lazy" />
            </div>
            <button v-if="hasMore" class="load-more" :disabled="loadingMore" @click="loadMore">
              <Loader2 v-if="loadingMore" :size="14" class="spinning" />
              {{ loadingMore ? 'Loading…' : 'Load more articles' }}
            </button>
          </div>
        </section>

        <div class="column-resizer" :class="{ dragging: resizing }" title="Drag to resize the article column, double-click to reset" @mousedown.prevent="startResize" @dblclick="resetListWidth"></div>

        <section class="rss-reader">
          <div v-if="!selected" class="reader-empty">
            <div class="reader-empty-icon"><Inbox :size="40" /></div>
            <h2>Select an article</h2>
            <p>Pick something from the list to read it here.</p>
            <p class="shortcut-hint">Shortcuts: J/K next · R read · S star · I read here · ? all shortcuts</p>
          </div>
          <article v-else class="reader-article" :class="'view-' + settings.item_view_mode">
            <header class="reader-head">
              <h1 class="reader-title">{{ selected.title || '(untitled)' }}</h1>
              <button class="icon-btn" title="Previous article" :disabled="!hasPrev" @click="navigate(-1)"><ChevronLeft :size="18" /></button>
              <button class="icon-btn" title="Next article" :disabled="!hasNext" @click="navigate(1)"><ChevronRight :size="18" /></button>
            </header>
            <div class="reader-toolbar">
              <span class="reader-feed"><img v-if="feedById(selected.feed_id)?.icon" :src="feedById(selected.feed_id)?.icon || ''" alt="" />{{ feedTitle(selected.feed_id) }}</span>
              <span class="reader-date">{{ formatFullDate(selected.date) }}</span>
              <span class="toolbar-spacer"></span>
              <button class="ghost-btn small" :class="{ active: selected.status === 'starred' }" title="Star article" @click="toggleStar(selected)">
                <Star :size="14" :fill="selected.status === 'starred' ? 'currentColor' : 'none'" />
                {{ selected.status === 'starred' ? 'Starred' : 'Star' }}
              </button>
              <button class="ghost-btn small" title="Toggle read" @click="toggleUnread(selected)">
                <MailOpen v-if="selected.status === 'unread'" :size="14" />
                <Mail v-else :size="14" />
                {{ selected.status === 'unread' ? 'Mark read' : 'Mark unread' }}
              </button>
              <button
                v-if="selected.link"
                class="ghost-btn small"
                :class="{ active: readingFull }"
                :disabled="crawling"
                title="Read here"
                @click="toggleReadHere"
              >
                <Loader2 v-if="crawling" :size="14" class="spinning" />
                <BookOpenText v-else :size="14" />
                {{ readingFull ? 'Read here' : 'Read here' }}
              </button>
              <a v-if="safeLink(selected.link)" class="open-original" :href="safeLink(selected.link)" target="_blank" rel="noopener noreferrer" title="Open original">
                <ExternalLink :size="14" /> Original
              </a>
            </div>
            <div v-if="itemError" class="reader-error">{{ itemError }}</div>
            <div v-if="crawlError" class="reader-error">{{ crawlError }}</div>
            <div v-if="loadingItem" class="reader-loading"><Loader2 :size="22" class="spinning" /><span>Loading article…</span></div>
            <template v-else>
              <div v-if="mediaPLayable.length" class="reader-media">
                <template v-for="m in mediaPLayable" :key="m.url">
                  <audio v-if="m.type === 'audio'" controls preload="metadata" :src="m.url"></audio>
                  <video v-else controls preload="metadata" :src="m.url"></video>
                </template>
              </div>
              <div v-if="readerHeroImages.length" class="reader-hero">
                <img v-for="src in readerHeroImages" :key="src" :src="src" alt="" loading="eager">
              </div>
              <div class="reader-content" :class="{ 'full-text-active': readingFull }" v-html="readerHtml"></div>
              <div v-if="!readerHtml.trim()" class="reader-no-content">
                This feed did not include the article body.
                <a v-if="safeLink(selected.link)" :href="safeLink(selected.link)" target="_blank" rel="noopener noreferrer">Open the original ↗</a>
              </div>
              <div v-if="otherMedia.length" class="reader-attachments">
                <div class="attachments-title">Media</div>
                <a v-for="m in otherMedia" :key="m.url" :href="m.url" target="_blank" rel="noopener noreferrer">{{ m.description || m.type }} ↗</a>
              </div>
            </template>
          </article>
        </section>
      </div>
    </main>

    <div v-if="dialogKind" class="dialog-backdrop" @click.self="closeDialog">
      <div class="dialog-box" :class="{ wide: dialogKind === 'settings' || dialogKind === 'plan' || dialogKind === 'shortcuts', plan: dialogKind === 'plan' }" role="dialog" aria-modal="true">
        <div class="dialog-head">
          <h2>{{ dialogTitle }}</h2>
          <button class="icon-btn" @click="closeDialog"><X :size="17" /></button>
        </div>
        <div v-if="dialogError" class="dialog-error">{{ dialogError }}</div>

        <template v-if="dialogKind === 'addFeed'">
          <label class="field-label" for="feed-url">Feed or website URL</label>
          <input id="feed-url" ref="dialogInputEl" v-model="inputURL" class="text-input" placeholder="https://example.com" @keydown.enter="submitDialog" />
          <label class="field-label" for="feed-title">Title (optional)</label>
          <input id="feed-title" v-model="inputTitle" class="text-input" placeholder="Custom feed title" />
          <label class="field-label" for="feed-folder">Folder</label>
          <select id="feed-folder" v-model="inputFolderId" class="text-input">
            <option :value="null">No folder</option>
            <option v-for="folder in folders" :key="folder.id" :value="folder.id">{{ folder.title }}</option>
          </select>
          <div v-if="feedChoices.length" class="choices-box">
            <div class="choices-title">Multiple feeds found — pick one:</div>
            <button v-for="c in feedChoices" :key="c.url" class="choice-item" @click="pickChoice(c)">
              <strong>{{ c.title || c.url }}</strong>
              <span>{{ c.url }}</span>
            </button>
          </div>
        </template>

        <template v-else-if="dialogKind === 'addFolder'">
          <label class="field-label" for="folder-title">Folder name</label>
          <input id="folder-title" ref="dialogInputEl" v-model="inputTitle" class="text-input" @keydown.enter="submitDialog" />
        </template>

        <template v-else-if="dialogKind === 'rename'">
          <label class="field-label" for="rename-input">{{ dialogFolder ? 'Folder name' : 'Feed title' }}</label>
          <input id="rename-input" ref="dialogInputEl" v-model="inputTitle" class="text-input" @keydown.enter="submitDialog" />
        </template>

        <template v-else-if="dialogKind === 'editFeed'">
          <label class="field-label" for="edit-title">Title</label>
          <input id="edit-title" ref="dialogInputEl" v-model="inputTitle" class="text-input" @keydown.enter="submitDialog" />
          <label class="field-label" for="edit-feed-link">Feed URL</label>
          <input id="edit-feed-link" v-model="inputFeedLink" class="text-input" placeholder="https://example.com/feed.xml" @keydown.enter="submitDialog" />
        </template>

        <template v-else-if="dialogKind === 'move'">
          <label class="field-label" for="move-folder">Move “{{ dialogFeed?.title }}” to</label>
          <select id="move-folder" v-model="inputFolderId" class="text-input">
            <option :value="null">No folder</option>
            <option v-for="folder in folders" :key="folder.id" :value="folder.id">{{ folder.title }}</option>
          </select>
        </template>

        <template v-else-if="dialogKind === 'delete'">
          <p class="dialog-text">{{ deleteMessage }}</p>
        </template>

        <template v-else-if="dialogKind === 'icon'">
          <div class="icon-preview-row">
            <span class="icon-preview">
              <img v-if="iconPreview" :src="iconPreview" alt="" />
              <Rss v-else :size="26" />
            </span>
            <div>
              <div class="icon-feed-name">{{ dialogFeed?.title }}</div>
              <div class="icon-hint">Upload an image or type an emoji. It is resized to 64×64 PNG.</div>
            </div>
          </div>
          <label class="field-label" for="icon-emoji">Emoji</label>
          <input id="icon-emoji" v-model="inputEmoji" class="text-input" maxlength="16" placeholder="📰" @input="onEmojiInput" />
          <label class="field-label" for="icon-file">Image file</label>
          <input id="icon-file" type="file" accept="image/*" class="text-input" @change="onIconFile" />
        </template>

        <template v-else-if="dialogKind === 'settings'">
          <div class="settings-scroll">
            <div class="settings-group-title">Appearance</div>
            <div class="settings-grid two">
              <label class="field-block">Theme
                <select v-model="settingsForm.theme_name" class="text-input">
                  <option value="system">System</option>
                  <option value="light">Light</option>
                  <option value="sepia">Sepia</option>
                  <option value="night">Night</option>
                </select>
              </label>
              <label class="field-block">Layout
                <select v-model="settingsForm.layout" class="text-input">
                  <option value="3column">3 columns</option>
                  <option value="2column">2 columns</option>
                </select>
              </label>
              <label class="field-block">Reader font
                <select v-model="settingsForm.theme_font" class="text-input">
                  <option value="">Default (Fira Sans)</option>
                  <option value="serif">Serif</option>
                  <option value="monospace">Monospace</option>
                </select>
              </label>
              <label class="field-block">Font size
                <select v-model.number="settingsForm.theme_size" class="text-input">
                  <option :value="0.85">Small</option>
                  <option :value="1">Normal</option>
                  <option :value="1.15">Large</option>
                  <option :value="1.3">Extra large</option>
                </select>
              </label>
              <label class="field-block">Article view
                <select v-model="settingsForm.item_view_mode" class="text-input">
                  <option value="readable">Readable</option>
                  <option value="full">Full width</option>
                </select>
              </label>
              <label class="field-block">Sort order
                <select v-model="settingsForm.sort_newest_first" class="text-input">
                  <option :value="true">Newest first</option>
                  <option :value="false">Oldest first</option>
                </select>
              </label>
              <label class="field-block">Feed list width (px)
                <input v-model.number="settingsForm.feed_list_width" type="number" min="180" max="520" class="text-input" />
              </label>
              <label class="field-block">Article list width (px)
                <input v-model.number="settingsForm.item_list_width" type="number" min="240" max="640" class="text-input" />
              </label>
            </div>
            <label class="check-row">
              <input v-model="settingsForm.unread_hide_empty" type="checkbox" />
              <span>Hide feeds with no unread articles in Unread view</span>
            </label>

            <div class="settings-group-title">Refresh &amp; storage</div>
            <div class="settings-grid two">
              <label class="field-block">Minimum refresh interval (minutes)
                <input v-model.number="settingsForm.refresh_rate" type="number" min="0" max="1440" class="text-input" />
              </label>
              <div class="field-hint">0 disables automatic refresh. Feeds back off up to 24h when quiet.</div>
              <label class="field-block">Keep items per feed
                <input v-model.number="settingsForm.items_keep_size" type="number" min="1" max="5000" class="text-input" />
              </label>
              <label class="field-block">Keep items for days
                <input v-model.number="settingsForm.items_keep_days" type="number" min="1" max="3650" class="text-input" />
              </label>
            </div>
            <div class="field-hint">Old non-starred articles beyond the count and age limits are removed at the next refresh.</div>
            <div v-if="storageUsage" class="storage-usage">
              Storage used: <strong>{{ storageUsage.items }} articles · {{ formatBytes(storageUsage.bytes) }}</strong>
            </div>

            <div class="settings-group-title">Subscriptions</div>
            <div class="settings-actions-row">
              <button class="ghost-btn" @click="exportOpml"><Download :size="14" /> Export OPML</button>
              <button class="ghost-btn" @click="triggerImport"><Upload :size="14" /> Import OPML</button>
              <button class="ghost-btn" @click="openRefreshPlan"><CalendarClock :size="14" /> Refresh schedule</button>
              <button class="ghost-btn" @click="openShortcuts"><Keyboard :size="14" /> Shortcuts</button>
            </div>
          </div>
        </template>

        <template v-else-if="dialogKind === 'plan'">
          <div v-if="planLoading" class="dialog-loading"><Loader2 :size="20" class="spinning" /> Loading refresh plan…</div>
          <div v-else-if="refreshPlan" class="plan-body">
            <p class="plan-summary">
              Auto refresh:
              <strong>{{ refreshPlan.auto_refresh ? `on, minimum ${refreshPlan.refresh_rate} minutes` : 'off' }}</strong>.
              Quiet feeds are checked less often (up to 24h).
            </p>
            <div class="plan-list">
              <div v-for="p in planFeeds" :key="p.feed_id" class="plan-row">
                <div class="plan-title">{{ p.title }}</div>
                <div class="plan-meta">{{ p.weekly_items }} items/week · every {{ formatInterval(p.interval_seconds) }} · next {{ formatPlanTime(p.next_refresh) }}</div>
              </div>
              <div v-if="!planFeeds.length" class="empty-plan">No feeds yet.</div>
            </div>
          </div>
        </template>

        <template v-else-if="dialogKind === 'shortcuts'">
          <div class="shortcuts-grid">
            <div v-for="s in shortcutsList" :key="s.keys" class="shortcut-row">
              <kbd>{{ s.keys }}</kbd><span>{{ s.label }}</span>
            </div>
          </div>
        </template>

        <div v-if="showDialogActions" class="dialog-actions">
          <button class="ghost-btn" :disabled="dialogBusy" @click="closeDialog">Cancel</button>
          <button class="primary-btn" :disabled="dialogBusy" @click="submitDialog">
            {{ dialogBusy ? 'Working…' : dialogConfirmLabel }}
          </button>
        </div>
      </div>
    </div>

    <transition name="fade">
      <div v-if="notice" class="toast">{{ notice }}</div>
    </transition>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  AlertTriangle,
  ArrowDown,
  ArrowUp,
  BookOpenText,
  CalendarClock,
  Check,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  CircleDot,
  Download,
  ExternalLink,
  Folder,
  FolderInput,
  FolderOpen,
  FolderPlus,
  Image as ImageIcon,
  Inbox,
  Keyboard,
  Loader2,
  Mail,
  MailOpen,
  MoreHorizontal,
  Pencil,
  Plus,
  RefreshCw,
  Rss,
  Search,
  Settings,
  SlidersHorizontal,
  Star,
  Trash2,
  Upload,
  X
} from 'lucide-vue-next'
import {
  apiError,
  type Feed,
  type FeedLink,
  type FeedUpdateData,
  type Folder as RssFolder,
  type Item,
  type ItemStatus,
  type MediaLink,
  type RefreshPlanResponse,
  type Selection,
  type Settings as RssSettings,
  type StorageResponse,
  useRssApi
} from './api'

const api = useRssApi()

const defaultSettings: RssSettings = {
  filter: '',
  feed: '',
  feed_list_width: 286,
  item_list_width: 380,
  sort_newest_first: true,
  theme_name: 'system',
  theme_font: '',
  theme_size: 1,
  refresh_rate: 30,
  language: 'en',
  layout: '3column',
  items_keep_size: 50,
  items_keep_days: 90,
  item_view_mode: 'readable',
  unread_hide_empty: false
}

const folders = ref<RssFolder[]>([])
const feeds = ref<Feed[]>([])
const items = ref<Item[]>([])
const stats = ref<Record<number, { unread: number; starred: number }>>({})
const feedErrors = ref<Record<number, string>>({})
const settings = ref<RssSettings>({ ...defaultSettings })
const settingsForm = ref<RssSettings>({ ...defaultSettings })
const selection = ref<Selection>({ kind: 'unread' })
const statusFilter = ref<'all' | 'unread' | 'read'>('all')
const oldestFirst = ref(false)
const searchQuery = ref('')
const selected = ref<Item | null>(null)
const selectedContent = ref('')
const fullContent = ref('')
const readingFull = ref(false)
const crawling = ref(false)
const crawlError = ref('')
const loadingItem = ref(false)
const itemError = ref('')

const loadingSidebar = ref(false)
const loadingItems = ref(false)
const loadingMore = ref(false)
const refreshing = ref(false)
const hasMore = ref(false)
const error = ref('')
const notice = ref('')
const menu = ref<{ kind: 'feed' | 'folder'; id: number; x: number; y: number } | null>(null)
const resizing = ref(false)
const sidebarVisible = ref(true)
const sidebarShown = computed(() => settings.value.layout === '3column' || sidebarVisible.value)
const selectedCount = computed(() => items.value.length)
const selectedCountLabel = computed(() => {
  if (selection.value.kind === 'unread' || statusFilter.value === 'unread') {
    return `${items.value.filter((i) => i.status === 'unread').length} unread`
  }
  if (selection.value.kind === 'starred') return `${items.value.length} starred`
  return `${items.value.length} articles`
})

const dialogKind = ref<
  '' | 'addFeed' | 'addFolder' | 'rename' | 'editFeed' | 'move' | 'delete' | 'icon' | 'settings' | 'plan' | 'shortcuts'
>('')
const dialogFeed = ref<Feed | null>(null)
const dialogFolder = ref<RssFolder | null>(null)
const dialogError = ref('')
const dialogBusy = ref(false)
const inputURL = ref('')
const inputTitle = ref('')
const inputFeedLink = ref('')
const inputFolderId = ref<number | null>(null)
const feedChoices = ref<FeedLink[]>([])
const inputEmoji = ref('')
const iconPreview = ref<string | null>(null)
const refreshPlan = ref<RefreshPlanResponse | null>(null)
const planLoading = ref(false)
const storageUsage = ref<StorageResponse | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)
const dialogInputEl = ref<HTMLInputElement | null>(null)
const searchInput = ref<HTMLInputElement | null>(null)

const shortcutsList = [
  { keys: 'J / K', label: 'Next / previous article' },
  { keys: 'R', label: 'Toggle read / unread' },
  { keys: 'Shift + R', label: 'Mark all articles in view as read' },
  { keys: 'S', label: 'Star / unstar article' },
  { keys: 'I', label: 'Toggle Read here (full article)' },
  { keys: 'O', label: 'Open original article in a new tab' },
  { keys: '/', label: 'Focus search' },
  { keys: '1', label: 'Unread view' },
  { keys: '2', label: 'Starred view' },
  { keys: '3', label: 'All articles' },
  { keys: 'Q', label: 'Close article' },
  { keys: '?', label: 'Show keyboard shortcuts' },
  { keys: 'Esc', label: 'Close dialog or menu' }
]

let searchTimer: number | undefined
let pollTimer: number | undefined
let noticeTimer: number | undefined
let afterID: number | undefined

const themeClass = computed(() => `theme-${settings.value.theme_name}`)
const appStyle = computed(() => ({
  '--sidebar-width': `${settings.value.feed_list_width}px`,
  '--list-width': `${settings.value.item_list_width}px`,
  '--reader-font': settings.value.theme_font === 'serif' ? '"Newsreader", Georgia, "Times New Roman", serif' : settings.value.theme_font === 'monospace' ? 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace' : '"Fira Sans", -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif',
  '--reader-size': `${17 * settings.value.theme_size}px`
}))
const totalUnread = computed(() => Object.values(stats.value).reduce((n, s) => n + (s.unread || 0), 0))
const totalStarred = computed(() => Object.values(stats.value).reduce((n, s) => n + (s.starred || 0), 0))
const currentTitle = computed(() => {
  const sel = selection.value
  if (sel.kind === 'all') return statusFilter.value === 'unread' ? 'Unread articles' : statusFilter.value === 'read' ? 'Read articles' : 'All articles'
  if (sel.kind === 'unread') return 'Unread'
  if (sel.kind === 'starred') return 'Starred'
  if (sel.kind === 'feed') return feedById(sel.id)?.title || 'Feed'
  return folders.value.find((f) => f.id === sel.id)?.title || 'Folder'
})
const emptyMessage = computed(() => {
  if (searchQuery.value.trim()) return 'No articles match your search.'
  if (selection.value.kind === 'unread' || statusFilter.value === 'unread') return 'You are all caught up.'
  return 'No articles here yet.'
})
const hideEmptyFeeds = computed(() => settings.value.unread_hide_empty && selection.value.kind === 'unread')
const visibleFolders = computed(() => {
  const sorted = [...folders.value].sort((a, b) => a.position - b.position || a.id - b.id)
  if (!hideEmptyFeeds.value) return sorted
  return sorted.filter((folder) => folderUnread(folder.id) > 0)
})
const visibleUngrouped = computed(() => {
  const list = feeds.value.filter((f) => f.folder_id === null).sort((a, b) => a.position - b.position || a.id - b.id)
  if (!hideEmptyFeeds.value) return list
  return list.filter((f) => feedUnread(f.id) > 0)
})
const dialogTitle = computed(() => {
  switch (dialogKind.value) {
    case 'addFeed': return 'Add feed'
    case 'addFolder': return 'New folder'
    case 'rename': return dialogFolder.value ? 'Rename folder' : 'Rename feed'
    case 'editFeed': return 'Edit feed'
    case 'move': return 'Move feed'
    case 'delete': return 'Confirm delete'
    case 'icon': return 'Change feed icon'
    case 'settings': return 'RSS settings'
    case 'plan': return 'Refresh schedule'
    case 'shortcuts': return 'Keyboard shortcuts'
    default: return ''
  }
})
const dialogConfirmLabel = computed(() => {
  switch (dialogKind.value) {
    case 'addFeed': return 'Subscribe'
    case 'addFolder': return 'Create'
    case 'rename': return 'Rename'
    case 'editFeed': return 'Save'
    case 'move': return 'Move'
    case 'delete': return 'Delete'
    case 'icon': return 'Save icon'
    case 'settings': return 'Save settings'
    default: return 'OK'
  }
})
const showDialogActions = computed(() => !['plan', 'shortcuts'].includes(dialogKind.value))
const planFeeds = computed(() => [...(refreshPlan.value?.feeds || [])].sort((a, b) => a.interval_seconds - b.interval_seconds))
const deleteMessage = computed(() => {
  if (dialogFeed.value) return `Delete feed “${dialogFeed.value.title}” and all of its articles?`
  if (dialogFolder.value) return `Delete folder “${dialogFolder.value.title}”? Feeds in it stay subscribed without a folder.`
  return 'Are you sure?'
})
const renderedContent = ref('')
const readerHtml = computed(() => renderedContent.value)
let renderSeq = 0
const proxiedImages = new Map<string, string>()
const pendingImages = new Map<string, Promise<string>>()

function decodeHtmlEntities(value: string): string {
  return value.replace(/&(#x[0-9a-f]+|#\d+|amp|quot|apos|lt|gt);/gi, (match, entity: string) => {
    const key = entity.toLowerCase()
    if (key === 'amp') return '&'
    if (key === 'quot') return '"'
    if (key === 'apos') return "'"
    if (key === 'lt') return '<'
    if (key === 'gt') return '>'
    const code = key.startsWith('#x') ? parseInt(key.slice(2), 16) : parseInt(key.slice(1), 10)
    if (!Number.isFinite(code) || code < 0 || code > 0x10ffff) return match
    return String.fromCodePoint(code)
  })
}

function isTinyDataImage(src: string): boolean {
  return /^data:/i.test(src) && src.length < 2048
}

function usableImageSrc(raw: string): string {
  const src = decodeHtmlEntities(raw || '').trim()
  if (!src || src === '#' || /^(javascript|about|mailto):/i.test(src)) return ''
  if (isTinyDataImage(src)) return ''
  return src
}

function imageAttrs(tag: string): Record<string, string> {
  const attrs: Record<string, string> = {}
  const re = /([\w:-]+)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>`]+))/g
  let match: RegExpExecArray | null
  while ((match = re.exec(tag))) {
    attrs[match[1].toLowerCase()] = match[2] ?? match[3] ?? match[4] ?? ''
  }
  return attrs
}

function pickImageSrc(attrs: Record<string, string>): string {
  const width = Number.parseInt(attrs.width || '', 10)
  const height = Number.parseInt(attrs.height || '', 10)
  if ((Number.isFinite(width) && width > 0 && width <= 2) || (Number.isFinite(height) && height > 0 && height <= 2)) return ''
  for (const key of ['data-src', 'data-original', 'data-lazy-src', 'data-url', 'src']) {
    const src = usableImageSrc(attrs[key] || '')
    if (src) return src
  }
  const srcset = attrs.srcset || attrs['data-srcset'] || ''
  if (srcset) {
    const entries = srcset.split(',').map((part) => part.trim()).filter(Boolean)
    for (let i = entries.length - 1; i >= 0; i--) {
      const src = usableImageSrc(entries[i].split(/\s+/)[0] || '')
      if (src) return src
    }
  }
  return ''
}

function firstContentImage(html: string): string {
  if (!html) return ''
  const tags = html.match(/<img\b[^>]*>/gi) || []
  for (const tag of tags) {
    const src = pickImageSrc(imageAttrs(tag))
    if (src) return src
  }
  return ''
}

function absoluteHttpUrl(value?: string): string {
  const text = (value || '').trim()
  return /^https?:\/\//i.test(text) ? text : ''
}

function itemBaseUrl(item: Item | null | undefined): string {
  if (!item) return ''
  const link = absoluteHttpUrl(item.link)
  if (link) return link
  const feed = feedById(item.feed_id)
  return absoluteHttpUrl(feed?.link) || absoluteHttpUrl(feed?.feed_link)
}

function imageProxyUrl(src: string, base?: string): Promise<string> {
  if (!src) return Promise.resolve('')
  src = decodeHtmlEntities(src).trim()
  if (src.startsWith('data:') || src.startsWith('blob:')) return Promise.resolve(isTinyDataImage(src) ? '' : src)
  let resolved = src
  try {
    resolved = new URL(src, base || window.location.href).href
  } catch {
    return Promise.resolve('')
  }
  if (!resolved.startsWith('http://') && !resolved.startsWith('https://')) return Promise.resolve('')
  const cached = proxiedImages.get(resolved)
  if (cached) return Promise.resolve(cached)
  const inFlight = pendingImages.get(resolved)
  if (inFlight) return inFlight
  const ref = absoluteHttpUrl(base)
  const request = api.image(resolved, ref || undefined)
    .then((blob) => {
      const url = URL.createObjectURL(blob)
      proxiedImages.set(resolved, url)
      return url
    })
    .catch(() => '')
    .finally(() => { pendingImages.delete(resolved) })
  pendingImages.set(resolved, request)
  return request
}

async function rewriteContentImages(html: string, base?: string): Promise<string> {
  if (!html || !/<img\b/i.test(html)) return html
  const doc = new DOMParser().parseFromString(`<body>${html}</body>`, 'text/html')
  const imgs = Array.from(doc.body.querySelectorAll('img'))
  await Promise.all(imgs.map(async (img) => {
    const attrs: Record<string, string> = {}
    for (const attr of Array.from(img.attributes)) attrs[attr.name.toLowerCase()] = attr.value
    const src = pickImageSrc(attrs)
    if (!src) {
      img.remove()
      return
    }
    const proxied = await imageProxyUrl(src, base)
    if (proxied) {
      img.setAttribute('src', proxied)
      img.setAttribute('loading', 'eager')
      img.removeAttribute('srcset')
      img.removeAttribute('data-srcset')
    } else {
      img.remove()
    }
  }))
  return doc.body.innerHTML
}

watch([selected, readingFull, selectedContent, fullContent], () => {
  const raw = readingFull.value && fullContent.value ? fullContent.value : selectedContent.value
  const seq = ++renderSeq
  renderedContent.value = raw || ''
  if (!raw) return
  void rewriteContentImages(raw, itemBaseUrl(selected.value) || undefined).then((html) => {
    if (seq === renderSeq) renderedContent.value = html
  })
})

const itemThumbs = ref<Record<number, string>>({})
function firstImageSrc(item: Item): string {
  const fromContent = firstContentImage(item.content || '')
  if (fromContent) return fromContent
  const links = item.media_links || []
  for (const type of ['image', 'thumb']) {
    for (const media of links) {
      if (media.type === type && media.url) {
        const src = usableImageSrc(media.url)
        if (src) return src
      }
    }
  }
  return ''
}
function loadItemThumbs() {
  const seen = new Set<number>()
  for (const item of items.value) {
    seen.add(item.id)
    if (itemThumbs.value[item.id]) continue
    const src = firstImageSrc(item)
    if (!src) continue
    const base = itemBaseUrl(item) || undefined
    void imageProxyUrl(src, base).then((url) => {
      if (url) itemThumbs.value = { ...itemThumbs.value, [item.id]: url }
    })
  }
  for (const id of Object.keys(itemThumbs.value)) {
    if (!seen.has(Number(id))) {
      const next = { ...itemThumbs.value }
      delete next[Number(id)]
      itemThumbs.value = next
    }
  }
}
watch(items, () => { loadItemThumbs() })
const mediaPLayable = computed<MediaLink[]>(() => {
  const links = selected.value?.media_links || []
  return links.filter((m) => m.type === 'audio' || m.type === 'video')
})
const otherMedia = computed<MediaLink[]>(() => {
  const links = selected.value?.media_links || []
  return links.filter((m) => m.type === 'image' && m.url)
})
const readerMediaImages = ref<string[]>([])
const contentHasImage = computed(() => /<img\b/i.test(renderedContent.value))
const readerHeroImages = computed(() => contentHasImage.value ? [] : readerMediaImages.value)
let readerMediaSeq = 0

function upgradeMediaImage(raw: string): string {
  try {
    const url = new URL(raw)
    if (url.hostname === 'ichef.bbci.co.uk') {
      url.pathname = url.pathname.replace(/\/ace\/standard\/\d+\//, '/ace/standard/1024/')
      return url.href
    }
  } catch {
  }
  return raw
}

watch(selected, async (item) => {
  const seq = ++readerMediaSeq
  readerMediaImages.value = []
  if (!item) return
  const seen = new Set<string>()
  const urls: string[] = []
  for (const media of item.media_links || []) {
    if ((media.type === 'image' || media.type === 'thumb') && media.url) {
      const src = usableImageSrc(upgradeMediaImage(media.url))
      if (src && !seen.has(src)) {
        seen.add(src)
        urls.push(src)
      }
    }
  }
  if (!urls.length) return
  const base = itemBaseUrl(item) || undefined
  const proxied = await Promise.all(urls.map((u) => imageProxyUrl(u, base)))
  if (seq === readerMediaSeq) readerMediaImages.value = proxied.filter(Boolean)
}, { immediate: true })
const hasPrev = computed(() => selectedIndex.value > 0)
const hasNext = computed(() => selectedIndex.value >= 0 && selectedIndex.value < items.value.length - 1)
const selectedIndex = computed(() => selected.value ? items.value.findIndex((i) => i.id === selected.value?.id) : -1)

function feedById(id: number): Feed | undefined {
  return feeds.value.find((f) => f.id === id)
}
function feedTitle(id: number): string {
  return feedById(id)?.title || 'Feed'
}
function feedUnread(id: number): number {
  return stats.value[id]?.unread || 0
}
function feedsInFolder(folderId: number): Feed[] {
  const list = feeds.value.filter((f) => f.folder_id === folderId).sort((a, b) => a.position - b.position || a.id - b.id)
  if (!hideEmptyFeeds.value) return list
  return list.filter((f) => feedUnread(f.id) > 0)
}
function folderUnread(folderId: number): number {
  return feeds.value.filter((f) => f.folder_id === folderId).reduce((n, f) => n + feedUnread(f.id), 0)
}
function closeMenus() {
  menu.value = null
}
const menuStyle = computed(() => {
  if (!menu.value) return {}
  const width = 190
  const height = menu.value.kind === 'folder' ? 220 : 300
  return {
    left: `${Math.max(8, Math.min(menu.value.x, window.innerWidth - width - 8))}px`,
    top: `${Math.max(8, Math.min(menu.value.y, window.innerHeight - height - 8))}px`
  }
})
function openMenu(kind: 'feed' | 'folder', id: number, event?: MouseEvent) {
  if (menu.value && menu.value.kind === kind && menu.value.id === id) {
    menu.value = null
    return
  }
  const x = event ? event.clientX + 4 : 16
  const y = event ? event.clientY + 4 : 16
  menu.value = { kind, id, x, y }
}
function showNotice(msg: string) {
  notice.value = msg
  if (noticeTimer) window.clearTimeout(noticeTimer)
  noticeTimer = window.setTimeout(() => { notice.value = '' }, 3500)
}
function showError(e: unknown) {
  error.value = apiError(e)
}
function safeLink(raw: string): string {
  if (!raw) return ''
  try {
    const u = new URL(raw)
    return u.protocol === 'http:' || u.protocol === 'https:' ? u.href : ''
  } catch {
    return ''
  }
}
function snippet(item: Item): string {
  let text = (item.content || '').replace(/<[^>]+>/g, ' ').replace(/&[a-z#0-9]+;/gi, ' ').replace(/\s+/g, ' ').trim()
  const feed = feedTitle(item.feed_id)
  if (feed && text.toLowerCase().startsWith(feed.toLowerCase())) {
    text = text.slice(feed.length).trim()
  }
  return text.length > 150 ? `${text.slice(0, 147)}…` : text
}
function itemDate(item: Item): number {
  const t = Date.parse(item.date)
  return Number.isFinite(t) ? t / 1000 : 0
}
function timeAgo(date: string): string {
  const ts = Date.parse(date) / 1000
  if (!Number.isFinite(ts)) return ''
  const sec = Math.max(0, Math.floor(Date.now() / 1000) - ts)
  if (sec < 60) return 'just now'
  if (sec < 3600) return `${Math.floor(sec / 60)}m ago`
  if (sec < 86400) return `${Math.floor(sec / 3600)}h ago`
  if (sec < 7 * 86400) return `${Math.floor(sec / 86400)}d ago`
  return new Date(ts * 1000).toLocaleDateString('en', { month: 'short', day: 'numeric' })
}
function formatFullDate(date: string): string {
  const ts = Date.parse(date)
  if (!Number.isFinite(ts)) return ''
  return new Date(ts).toLocaleString('en', { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}
function formatInterval(seconds: number): string {
  if (seconds < 3600) return `${Math.round(seconds / 60)} min`
  if (seconds < 86400) return `${(seconds / 3600).toFixed(seconds % 3600 === 0 ? 0 : 1)} h`
  return `${(seconds / 86400).toFixed(1).replace('.0', '')} days`
}
function formatPlanTime(unix: number): string {
  if (!unix) return 'soon'
  return new Date(unix * 1000).toLocaleString('en', { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' })
}
function formatBytes(bytes: number): string {
  if (!bytes) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let n = bytes
  let i = 0
  while (n >= 1024 && i < units.length - 1) { n /= 1024; i++ }
  return `${n >= 100 || i === 0 ? Math.round(n) : n.toFixed(1)} ${units[i]}`
}

async function loadSettings() {
  try {
    const s = await api.settings.get()
    settings.value = { ...defaultSettings, ...s }
    if (!['system', 'light', 'sepia', 'night'].includes(settings.value.theme_name)) settings.value.theme_name = 'system'
    const darkTheme = settings.value.theme_name === 'night' || (settings.value.theme_name === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches)
    document.documentElement.style.colorScheme = darkTheme ? 'dark' : 'light'
  } catch (e) {
    showError(e)
  }
}
async function loadSidebar() {
  loadingSidebar.value = true
  try {
    const [f, fe, st, errs] = await Promise.all([
      api.folders.list(),
      api.feeds.list(),
      api.status(),
      api.feeds.errors().catch(() => ({} as Record<string, string>))
    ])
    folders.value = f
    feeds.value = fe
    const nextStats: Record<number, { unread: number; starred: number }> = {}
    for (const s of st.stats || []) nextStats[s.feed_id] = { unread: s.unread || 0, starred: s.starred || 0 }
    stats.value = nextStats
    feedErrors.value = errs || {}
    refreshing.value = (st.running || 0) > 0
    error.value = ''
  } catch (e) {
    showError(e)
  } finally {
    loadingSidebar.value = false
  }
}
async function loadItems(reset = true) {
  if (reset) {
    loadingItems.value = true
    hasMore.value = false
    afterID = undefined
  } else {
    loadingMore.value = true
  }
  try {
    const sel = selection.value
    const params: Parameters<typeof api.items.list>[0] = {}
    if (sel.kind === 'feed') {
      params.feed_id = sel.id
      if (statusFilter.value !== 'all') params.status = statusFilter.value
    } else if (sel.kind === 'folder') {
      params.folder_id = sel.id
      if (statusFilter.value !== 'all') params.status = statusFilter.value
    } else if (sel.kind === 'unread') {
      params.status = 'unread'
    } else if (sel.kind === 'starred') {
      params.status = 'starred'
    } else if (statusFilter.value !== 'all') {
      params.status = statusFilter.value
    }
    if (oldestFirst.value) params.oldest_first = true
    const q = searchQuery.value.trim()
    if (q) params.search = q
    if (!reset && afterID) params.after = afterID
    const res = await api.items.list(params)
    const list = res.list || []
    if (reset) {
      items.value = list
    } else {
      const existing = new Set(items.value.map((i) => i.id))
      items.value = [...items.value, ...list.filter((i) => !existing.has(i.id))]
    }
    hasMore.value = !!res.has_more
    if (list.length) afterID = list[list.length - 1].id
    error.value = ''
  } catch (e) {
    showError(e)
  } finally {
    loadingItems.value = false
    loadingMore.value = false
  }
}
async function loadMore() {
  if (loadingMore.value || !hasMore.value) return
  await loadItems(false)
}
async function chooseSelection(sel: Selection) {
  selection.value = sel
  searchQuery.value = ''
  selected.value = null
  selectedContent.value = ''
  fullContent.value = ''
  readingFull.value = false
  crawlError.value = ''
  statusFilter.value = sel.kind === 'feed' || sel.kind === 'folder' || sel.kind === 'unread' ? 'unread' : 'all'
  closeMenus()
  await loadItems(true)
}
async function setStatusFilter(value: 'all' | 'unread' | 'read') {
  statusFilter.value = value
  selected.value = null
  await loadItems(true)
}
async function toggleSort() {
  oldestFirst.value = !oldestFirst.value
  await loadItems(true)
}
async function toggleFolder(folder: RssFolder) {
  const next = !folder.is_expanded
  folder.is_expanded = next
  try {
    await api.folders.update(folder.id, { is_expanded: next })
  } catch (e) {
    folder.is_expanded = !next
    showError(e)
  }
}
function onSearchInput() {
  if (searchTimer) window.clearTimeout(searchTimer)
  searchTimer = window.setTimeout(() => { void loadItems(true) }, 350)
}
async function runSearch() {
  if (searchTimer) window.clearTimeout(searchTimer)
  await loadItems(true)
}

function updateLocalStats(oldStatus: ItemStatus, newStatus: ItemStatus, feedId: number) {
  const st = stats.value[feedId] || { unread: 0, starred: 0 }
  const next = { ...st }
  if (oldStatus === 'unread') next.unread = Math.max(0, next.unread - 1)
  if (oldStatus === 'starred') next.starred = Math.max(0, next.starred - 1)
  if (newStatus === 'unread') next.unread++
  if (newStatus === 'starred') next.starred++
  stats.value = { ...stats.value, [feedId]: next }
}
async function setItemStatus(item: Item, status: ItemStatus) {
  const old = item.status
  if (old === status) return
  item.status = status
  if (selected.value?.id === item.id) selected.value.status = status
  updateLocalStats(old, status, item.feed_id)
  try {
    await api.items.update(item.id, status)
  } catch (e) {
    item.status = old
    if (selected.value?.id === item.id) selected.value.status = old
    updateLocalStats(status, old, item.feed_id)
    showError(e)
  }
}
async function toggleStar(item: Item) {
  await setItemStatus(item, item.status === 'starred' ? 'read' : 'starred')
}
async function toggleUnread(item: Item) {
  await setItemStatus(item, item.status === 'unread' ? 'read' : 'unread')
}
async function selectItem(item: Item) {
  selected.value = { ...item }
  selectedContent.value = ''
  fullContent.value = ''
  readingFull.value = false
  crawlError.value = ''
  itemError.value = ''
  closeMenus()
  if (item.status === 'unread') {
    item.status = 'read'
    updateLocalStats('unread', 'read', item.feed_id)
    api.items.update(item.id, 'read').catch(showError)
    if (selected.value) selected.value.status = 'read'
  }
  loadingItem.value = true
  try {
    const full = await api.items.get(item.id)
    selected.value = { ...full }
    selectedContent.value = full.content || ''
  } catch (e) {
    itemError.value = apiError(e)
  } finally {
    loadingItem.value = false
  }
}
function closeReader() {
  selected.value = null
  selectedContent.value = ''
  fullContent.value = ''
  readingFull.value = false
  crawlError.value = ''
  itemError.value = ''
}
function navigate(delta: number) {
  if (selectedIndex.value < 0) return
  const idx = selectedIndex.value + delta
  if (idx < 0 || idx >= items.value.length) return
  void selectItem(items.value[idx])
}
async function toggleReadHere() {
  if (!selected.value) return
  if (readingFull.value) {
    readingFull.value = false
    return
  }
  if (!selected.value.link) return
  if (!fullContent.value) {
    crawling.value = true
    crawlError.value = ''
    try {
      const res = await api.crawl(selected.value.link)
      fullContent.value = res.content || ''
    } catch (e) {
      crawlError.value = apiError(e)
      crawling.value = false
      return
    }
    crawling.value = false
  }
  readingFull.value = true
}
async function markCurrentRead() {
  const sel = selection.value
  try {
    if (sel.kind === 'feed') await api.items.markRead({ feed_id: sel.id })
    else if (sel.kind === 'folder') await api.items.markRead({ folder_id: sel.id })
    else await api.items.markRead({})
    for (const it of items.value) {
      if (it.status === 'unread') it.status = 'read'
    }
    if (selected.value?.status === 'unread') selected.value.status = 'read'
    await loadSidebar()
    showNotice('Marked as read')
    await loadItems(true)
  } catch (e) {
    showError(e)
  }
}
async function markFeedRead(feed: Feed) {
  closeMenus()
  try {
    await api.items.markRead({ feed_id: feed.id })
    for (const it of items.value) {
      if (it.feed_id === feed.id && it.status === 'unread') it.status = 'read'
    }
    await loadSidebar()
    showNotice(`Marked ${feed.title} as read`)
  } catch (e) {
    showError(e)
  }
}
async function markFolderRead(folder: RssFolder) {
  closeMenus()
  const ids = new Set(feeds.value.filter((f) => f.folder_id === folder.id).map((f) => f.id))
  try {
    await api.items.markRead({ folder_id: folder.id })
    for (const it of items.value) {
      if (ids.has(it.feed_id) && it.status === 'unread') it.status = 'read'
    }
    await loadSidebar()
    showNotice(`Marked ${folder.title} as read`)
  } catch (e) {
    showError(e)
  }
}
async function refreshAll() {
  try {
    await api.feeds.refreshAll()
    refreshing.value = true
    showNotice('Refreshing feeds…')
    window.setTimeout(async () => {
      await loadSidebar()
      await loadItems(true)
      refreshing.value = false
    }, 2500)
  } catch (e) {
    showError(e)
  }
}
async function refreshFeed(feed: Feed) {
  closeMenus()
  try {
    await api.feeds.refreshOne(feed.id)
    refreshing.value = true
    showNotice(`Refreshing ${feed.title}…`)
    window.setTimeout(async () => {
      await loadSidebar()
      await loadItems(true)
      refreshing.value = false
    }, 2500)
  } catch (e) {
    showError(e)
  }
}
async function moveFeed(feed: Feed, delta: number) {
  closeMenus()
  const siblings = feeds.value
    .filter((f) => f.folder_id === feed.folder_id)
    .sort((a, b) => a.position - b.position || a.id - b.id)
  const idx = siblings.findIndex((f) => f.id === feed.id)
  const swapIdx = idx + delta
  if (idx < 0 || swapIdx < 0 || swapIdx >= siblings.length) return
  const other = siblings[swapIdx]
  try {
    await api.feeds.update(feed.id, { position: other.position })
    await api.feeds.update(other.id, { position: feed.position })
    await loadSidebar()
  } catch (e) {
    showError(e)
  }
}
const dragFeedId = ref<number | null>(null)
const dropTarget = ref<{ feedId: number; before: boolean } | null>(null)
const folderDropId = ref<number | null>(null)

function feedByIdForDrag(id: number | null): Feed | undefined {
  if (id === null) return undefined
  return feeds.value.find((f) => f.id === id)
}

function feedsByFolder(folderId: number | null): Feed[] {
  return feeds.value
    .filter((f) => f.folder_id === folderId)
    .sort((a, b) => a.position - b.position || a.id - b.id)
}

function startFeedDrag(feed: Feed, event: DragEvent) {
  dragFeedId.value = feed.id
  dropTarget.value = null
  folderDropId.value = null
  closeMenus()
  if (event.dataTransfer) {
    event.dataTransfer.effectAllowed = 'move'
    event.dataTransfer.setData('text/plain', String(feed.id))
  }
}

function endFeedDrag() {
  dragFeedId.value = null
  dropTarget.value = null
  folderDropId.value = null
}

function onFeedDragOver(feed: Feed, event: DragEvent) {
  if (dragFeedId.value === null || dragFeedId.value === feed.id) return
  const row = event.currentTarget as HTMLElement
  const rect = row.getBoundingClientRect()
  dropTarget.value = { feedId: feed.id, before: event.clientY < rect.top + rect.height / 2 }
  folderDropId.value = null
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'move'
}

function onFeedDragLeave(feed: Feed, event: DragEvent) {
  if (dropTarget.value?.feedId !== feed.id) return
  const row = event.currentTarget as HTMLElement
  if (event.relatedTarget && row.contains(event.relatedTarget as Node)) return
  dropTarget.value = null
}

function onFolderDragOver(folder: RssFolder, event: DragEvent) {
  if (dragFeedId.value === null) return
  folderDropId.value = folder.id
  dropTarget.value = null
  if (event.dataTransfer) event.dataTransfer.dropEffect = 'move'
}

function onFolderDragLeave(folder: RssFolder, event: DragEvent) {
  if (folderDropId.value !== folder.id) return
  const row = event.currentTarget as HTMLElement
  if (event.relatedTarget && row.contains(event.relatedTarget as Node)) return
  folderDropId.value = null
}

async function commitFeedChanges(changes: Array<{ feed: Feed; folder_id: number | null; position: number }>) {
  if (!changes.length) return
  const previous = changes.map((c) => ({ id: c.feed.id, folder_id: c.feed.folder_id, position: c.feed.position }))
  for (const change of changes) {
    change.feed.folder_id = change.folder_id
    change.feed.position = change.position
  }
  feeds.value = [...feeds.value]
  try {
    await Promise.all(changes.map((change) => {
      const old = previous.find((p) => p.id === change.feed.id)
      const data: FeedUpdateData = { position: change.position }
      if (old && old.folder_id !== change.folder_id) data.folder_id = change.folder_id
      return api.feeds.update(change.feed.id, data)
    }))
  } catch (e) {
    for (const old of previous) {
      const feed = feeds.value.find((f) => f.id === old.id)
      if (!feed) continue
      feed.folder_id = old.folder_id
      feed.position = old.position
    }
    feeds.value = [...feeds.value]
    showError(e)
  }
}

function onFeedDrop(target: Feed, event: DragEvent) {
  const dragged = feedByIdForDrag(dragFeedId.value)
  const targetInfo = dropTarget.value?.feedId === target.id ? dropTarget.value : null
  const row = event.currentTarget as HTMLElement
  const rect = row.getBoundingClientRect()
  const before = targetInfo ? targetInfo.before : event.clientY < rect.top + rect.height / 2
  endFeedDrag()
  if (!dragged || dragged.id === target.id) return
  const targetFolder = target.folder_id
  if (dragged.folder_id === targetFolder) {
    const siblings = feedsByFolder(targetFolder)
    const oldPositions = siblings.map((f) => f.position)
    const rest = siblings.filter((f) => f.id !== dragged.id)
    const targetIndex = rest.findIndex((f) => f.id === target.id)
    const insertAt = before ? targetIndex : targetIndex + 1
    const ordered = [...rest]
    ordered.splice(Math.max(0, insertAt), 0, dragged)
    const changes = ordered
      .map((feed, index) => ({ feed, folder_id: targetFolder, position: oldPositions[index] }))
      .filter((change) => change.feed.position !== change.position)
    void commitFeedChanges(changes)
    return
  }
  const destination = feedsByFolder(targetFolder)
  const targetIndex = destination.findIndex((f) => f.id === target.id)
  const insertAt = before ? targetIndex : targetIndex + 1
  let position: number
  if (!destination.length) {
    position = 0
  } else if (insertAt <= 0) {
    position = destination[0].position - 1
  } else if (insertAt >= destination.length) {
    position = destination[destination.length - 1].position + 1
  } else {
    const prev = destination[insertAt - 1]
    const next = destination[insertAt]
    if (next.position - prev.position > 1) {
      position = Math.floor((prev.position + next.position) / 2)
      void commitFeedChanges([{ feed: dragged, folder_id: targetFolder, position }])
      return
    }
    const ordered = [...destination]
    ordered.splice(insertAt, 0, dragged)
    const changes = ordered
      .map((feed, index) => ({ feed, folder_id: targetFolder, position: index }))
      .filter((change) => change.feed.folder_id !== change.folder_id || change.feed.position !== change.position)
    void commitFeedChanges(changes)
    return
  }
  void commitFeedChanges([{ feed: dragged, folder_id: targetFolder, position }])
}

function onFolderDrop(folder: RssFolder, event: DragEvent) {
  event.preventDefault()
  const dragged = feedByIdForDrag(dragFeedId.value)
  endFeedDrag()
  if (!dragged || dragged.folder_id === folder.id) return
  const destination = feedsByFolder(folder.id)
  const position = destination.length ? destination[destination.length - 1].position + 1 : 0
  void commitFeedChanges([{ feed: dragged, folder_id: folder.id, position }])
}

async function moveFolder(folder: RssFolder, delta: number) {
  closeMenus()
  const siblings = [...folders.value].sort((a, b) => a.position - b.position || a.id - b.id)
  const idx = siblings.findIndex((f) => f.id === folder.id)
  const swapIdx = idx + delta
  if (idx < 0 || swapIdx < 0 || swapIdx >= siblings.length) return
  const other = siblings[swapIdx]
  try {
    await api.folders.update(folder.id, { position: other.position })
    await api.folders.update(other.id, { position: folder.position })
    await loadSidebar()
  } catch (e) {
    showError(e)
  }
}

function openAddFeed(folderId: number | null) {
  closeMenus()
  dialogKind.value = 'addFeed'
  inputURL.value = ''
  inputTitle.value = ''
  inputFolderId.value = folderId
  feedChoices.value = []
  dialogError.value = ''
  nextTick(() => dialogInputEl.value?.focus())
}
function openAddFolder() {
  closeMenus()
  dialogKind.value = 'addFolder'
  inputTitle.value = ''
  dialogError.value = ''
  nextTick(() => dialogInputEl.value?.focus())
}
function openRenameFeed(feed: Feed) {
  closeMenus()
  dialogKind.value = 'rename'
  dialogFeed.value = feed
  inputTitle.value = feed.title
  dialogError.value = ''
  nextTick(() => dialogInputEl.value?.focus())
}
function openRenameFolder(folder: RssFolder) {
  closeMenus()
  dialogKind.value = 'rename'
  dialogFolder.value = folder
  inputTitle.value = folder.title
  dialogError.value = ''
  nextTick(() => dialogInputEl.value?.focus())
}
function openEditFeed(feed: Feed) {
  closeMenus()
  dialogKind.value = 'editFeed'
  dialogFeed.value = feed
  inputTitle.value = feed.title
  inputFeedLink.value = feed.feed_link
  dialogError.value = ''
  nextTick(() => dialogInputEl.value?.focus())
}
function openMoveFeed(feed: Feed) {
  closeMenus()
  dialogKind.value = 'move'
  dialogFeed.value = feed
  inputFolderId.value = feed.folder_id
  dialogError.value = ''
}
function openDeleteFeed(feed: Feed) {
  closeMenus()
  dialogKind.value = 'delete'
  dialogFeed.value = feed
  dialogError.value = ''
}
function openDeleteFolder(folder: RssFolder) {
  closeMenus()
  dialogKind.value = 'delete'
  dialogFolder.value = folder
  dialogError.value = ''
}
function openIconPicker(feed: Feed) {
  closeMenus()
  dialogKind.value = 'icon'
  dialogFeed.value = feed
  iconPreview.value = feed.icon
  inputEmoji.value = ''
  dialogError.value = ''
}
let resizeStartX = 0
let resizeStartWidth = 0
async function saveListWidth(width: number) {
  try {
    const updated = await api.settings.update({ item_list_width: width })
    settings.value = { ...settings.value, ...updated }
  } catch (e) {
    showError(e)
  }
}
function onResizeMove(e: MouseEvent) {
  if (!resizing.value) return
  const next = Math.max(240, Math.min(640, Math.round(resizeStartWidth + e.clientX - resizeStartX)))
  settings.value.item_list_width = next
}
function stopResize() {
  if (!resizing.value) return
  resizing.value = false
  window.removeEventListener('mousemove', onResizeMove)
  window.removeEventListener('mouseup', stopResize)
  document.body.style.cursor = ''
  document.body.style.userSelect = ''
  void saveListWidth(settings.value.item_list_width)
}
function startResize(e: MouseEvent) {
  resizing.value = true
  resizeStartX = e.clientX
  resizeStartWidth = settings.value.item_list_width
  document.body.style.cursor = 'col-resize'
  document.body.style.userSelect = 'none'
  window.addEventListener('mousemove', onResizeMove)
  window.addEventListener('mouseup', stopResize)
}
function resetListWidth() {
  settings.value.item_list_width = 380
  void saveListWidth(380)
}
function openSettings() {
  closeMenus()
  dialogKind.value = 'settings'
  settingsForm.value = { ...settings.value }
  dialogError.value = ''
  dialogBusy.value = false
  api.storage()
    .then((res) => { storageUsage.value = res })
    .catch(() => { storageUsage.value = null })
}
function openRefreshPlan() {
  dialogKind.value = 'plan'
  dialogError.value = ''
  planLoading.value = true
  api.feeds.refreshPlan()
    .then((res) => { refreshPlan.value = res })
    .catch((e) => { dialogError.value = apiError(e) })
    .finally(() => { planLoading.value = false })
}
function openShortcuts() {
  closeMenus()
  dialogKind.value = 'shortcuts'
}
function closeDialog() {
  if (dialogKind.value === 'plan') {
    dialogKind.value = 'settings'
    return
  }
  dialogKind.value = ''
  dialogError.value = ''
  dialogBusy.value = false
  dialogFeed.value = null
  dialogFolder.value = null
  feedChoices.value = []
}
function pickChoice(choice: FeedLink) {
  inputURL.value = choice.url
  if (!inputTitle.value) inputTitle.value = choice.title
  feedChoices.value = []
  void submitDialog()
}

function emojiToPng(emoji: string): string {
  const canvas = document.createElement('canvas')
  canvas.width = 64
  canvas.height = 64
  const ctx = canvas.getContext('2d')
  if (!ctx) return ''
  ctx.textAlign = 'center'
  ctx.textBaseline = 'middle'
  ctx.font = '52px "Apple Color Emoji", "Segoe UI Emoji", "Noto Color Emoji", sans-serif'
  ctx.fillText(emoji, 32, 34)
  return canvas.toDataURL('image/png')
}
function imageToPng(img: HTMLImageElement): string {
  const canvas = document.createElement('canvas')
  canvas.width = 64
  canvas.height = 64
  const ctx = canvas.getContext('2d')
  if (!ctx) return ''
  const scale = Math.min(64 / img.width, 64 / img.height)
  const w = Math.max(1, Math.round(img.width * scale))
  const h = Math.max(1, Math.round(img.height * scale))
  ctx.drawImage(img, Math.round((64 - w) / 2), Math.round((64 - h) / 2), w, h)
  return canvas.toDataURL('image/png')
}
function onEmojiInput() {
  const value = inputEmoji.value.trim()
  if (value) iconPreview.value = emojiToPng(value)
}
function onIconFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  const reader = new FileReader()
  reader.onload = () => {
    const img = new window.Image()
    img.onload = () => {
      inputEmoji.value = ''
      iconPreview.value = imageToPng(img)
    }
    img.onerror = () => { dialogError.value = 'Could not read that image.' }
    img.src = String(reader.result)
  }
  reader.onerror = () => { dialogError.value = 'Could not read that file.' }
  reader.readAsDataURL(file)
}

async function submitDialog() {
  if (dialogBusy.value) return
  dialogBusy.value = true
  dialogError.value = ''
  try {
    switch (dialogKind.value) {
      case 'addFeed': {
        const url = inputURL.value.trim()
        if (!url) throw new Error('Enter a feed or website URL.')
        const res = await api.feeds.create(url, inputTitle.value.trim(), inputFolderId.value)
        if (res.status === 'multiple') {
          feedChoices.value = res.choice || []
          if (!feedChoices.value.length) dialogError.value = 'No feeds found on that page.'
          dialogBusy.value = false
          return
        }
        if (res.status === 'notfound') throw new Error('No feed found at that URL.')
        const created = res.feed
        closeDialog()
        await loadSidebar()
        if (created) {
          selection.value = { kind: 'feed', id: created.id }
          statusFilter.value = 'unread'
          selected.value = null
          await loadItems(true)
        }
        showNotice('Feed added')
        return
      }
      case 'addFolder': {
        const title = inputTitle.value.trim()
        if (!title) throw new Error('Enter a folder name.')
        await api.folders.create(title)
        closeDialog()
        await loadSidebar()
        showNotice('Folder created')
        return
      }
      case 'rename': {
        const title = inputTitle.value.trim()
        if (!title) throw new Error('Name cannot be empty.')
        if (dialogFeed.value) await api.feeds.update(dialogFeed.value.id, { title })
        else if (dialogFolder.value) await api.folders.update(dialogFolder.value.id, { title })
        closeDialog()
        await loadSidebar()
        showNotice('Renamed')
        return
      }
      case 'editFeed': {
        if (!dialogFeed.value) return
        const title = inputTitle.value.trim()
        if (!title) throw new Error('Title cannot be empty.')
        await api.feeds.update(dialogFeed.value.id, { title, feed_link: inputFeedLink.value.trim() })
        closeDialog()
        await loadSidebar()
        showNotice('Feed updated')
        return
      }
      case 'move': {
        if (!dialogFeed.value) return
        await api.feeds.update(dialogFeed.value.id, { folder_id: inputFolderId.value })
        closeDialog()
        await loadSidebar()
        showNotice('Feed moved')
        return
      }
      case 'delete': {
        if (dialogFeed.value) {
          const id = dialogFeed.value.id
          await api.feeds.remove(id)
          if (selection.value.kind === 'feed' && selection.value.id === id) {
            selection.value = { kind: 'unread' }
            selected.value = null
          }
          closeDialog()
          await loadSidebar()
          await loadItems(true)
          showNotice('Feed deleted')
        } else if (dialogFolder.value) {
          const id = dialogFolder.value.id
          await api.folders.remove(id)
          if (selection.value.kind === 'folder' && selection.value.id === id) {
            selection.value = { kind: 'unread' }
            selected.value = null
          }
          closeDialog()
          await loadSidebar()
          await loadItems(true)
          showNotice('Folder deleted')
        }
        return
      }
      case 'icon': {
        if (!dialogFeed.value) return
        await api.feeds.update(dialogFeed.value.id, { icon: iconPreview.value })
        closeDialog()
        await loadSidebar()
        showNotice('Icon saved')
        return
      }
      case 'settings': {
        const updated = await api.settings.update(settingsForm.value)
        settings.value = { ...settings.value, ...updated }
        closeDialog()
        await loadSidebar()
        await loadItems(true)
        showNotice('Settings saved')
        return
      }
    }
  } catch (e) {
    dialogError.value = apiError(e)
  } finally {
    dialogBusy.value = false
  }
}

function triggerImport() {
  fileInput.value?.click()
}
async function onImportFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  try {
    showNotice('Importing OPML…')
    await api.importOpml(file)
    await loadSidebar()
    await loadItems(true)
    showNotice('OPML imported')
  } catch (e) {
    showError(e)
  } finally {
    input.value = ''
  }
}
async function exportOpml() {
  try {
    const text = await api.exportOpml()
    const blob = new Blob([text], { type: 'text/x-opml;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = 'ocrss-subscriptions.opml'
    document.body.appendChild(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(url)
    showNotice('OPML exported')
  } catch (e) {
    showError(e)
  }
}

function onKeydown(e: KeyboardEvent) {
  const target = e.target as HTMLElement | null
  if (target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.tagName === 'SELECT' || target.isContentEditable)) {
    if (e.key === 'Escape') (target as HTMLElement).blur()
    return
  }
  if (e.key === 'Escape') {
    if (dialogKind.value) closeDialog()
    else closeMenus()
    return
  }
  if (dialogKind.value) return
  if (e.metaKey || e.ctrlKey || e.altKey) return
  if (e.key === 'j') {
    e.preventDefault()
    navigate(1)
  } else if (e.key === 'k') {
    e.preventDefault()
    navigate(-1)
  } else if (e.key === 'r' && !e.shiftKey) {
    e.preventDefault()
    if (selected.value) void toggleUnread(selected.value)
  } else if (e.key === 'R') {
    e.preventDefault()
    void markCurrentRead()
  } else if (e.key === 's') {
    e.preventDefault()
    if (selected.value) void toggleStar(selected.value)
  } else if (e.key === 'o') {
    if (selected.value && safeLink(selected.value.link)) window.open(safeLink(selected.value.link), '_blank', 'noopener,noreferrer')
  } else if (e.key === 'i') {
    void toggleReadHere()
  } else if (e.key === '/') {
    e.preventDefault()
    searchInput.value?.focus()
  } else if (e.key === '1') {
    void chooseSelection({ kind: 'unread' })
  } else if (e.key === '2') {
    void chooseSelection({ kind: 'starred' })
  } else if (e.key === '3') {
    void chooseSelection({ kind: 'all' })
  } else if (e.key === 'q') {
    closeReader()
  } else if (e.key === '?') {
    openShortcuts()
  }
}

watch(selection, () => {
  selected.value = null
})

onMounted(async () => {
  window.addEventListener('keydown', onKeydown)
  await loadSettings()
  await loadSidebar()
  await loadItems(true)
  pollTimer = window.setInterval(() => {
    if (document.visibilityState !== 'visible' || dialogKind.value) return
    void loadSidebar()
  }, 60000)
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  for (const t of [searchTimer, pollTimer, noticeTimer]) {
    if (t) window.clearTimeout(t)
  }
  if (pollTimer) window.clearInterval(pollTimer)
})
</script>

<style>
.rss-app {
  --bg: #faf9f5;
  --panel: #ffffff;
  --sidebar-bg: #f3f1ea;
  --panel-2: #f3f1ea;
  --border: #e6e2d7;
  --text: #141413;
  --muted: #5e5d59;
  --accent: #d97757;
  --accent-soft: #f7e6de;
  --accent-soft-text: #ac4f31;
  --on-accent: #ffffff;
  --hover: #f3f1ea;
  --danger: #b32322;
  --warning: #855907;
  --star: #b2790f;
  --shadow: rgba(0, 0, 0, 0.12);
  --font-display: 'Alfa Slab One', Georgia, 'Times New Roman', serif;
  display: flex;
  height: 100%;
  min-height: 0;
  background: var(--bg);
  color: var(--text);
  font-family: 'Fira Sans', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  font-size: 15px;
  line-height: 1.5;
  overflow: hidden;
}
.rss-app.theme-night {
  --bg: #1f1e1d;
  --panel: #262523;
  --panel-2: #2c2b28;
  --sidebar-bg: #262523;
  --border: #3a3833;
  --text: #d1cfc5;
  --muted: #9c9a92;
  --accent: #1a8fe3;
  --accent-soft: #16283a;
  --accent-soft-text: #79c0f2;
  --on-accent: #141413;
  --hover: #2c2b28;
  --danger: #fc9d92;
  --warning: #e4b572;
  --star: #e4b572;
  --shadow: rgba(0, 0, 0, 0.55);
}
.rss-app.theme-sepia {
  --bg: #fbf5e7;
  --panel: #f4ead3;
  --panel-2: #eee0c2;
  --border: #e2d2b1;
  --text: #3b3022;
  --muted: #7c6c55;
  --accent: #8a5a19;
  --accent-soft: #f0dfbd;
  --on-accent: #fffaf0;
  --hover: #efe2c9;
  --danger: #a4361f;
  --warning: #9a5b0a;
  --star: #9a6b13;
  --shadow: rgba(70, 50, 20, 0.2);
}
@media (prefers-color-scheme: dark) {
  .rss-app.theme-system {
    --bg: #1f1e1d;
    --panel: #262523;
    --panel-2: #2c2b28;
    --sidebar-bg: #262523;
    --border: #3a3833;
    --text: #d1cfc5;
    --muted: #9c9a92;
    --accent: #1a8fe3;
    --accent-soft: #16283a;
    --accent-soft-text: #79c0f2;
    --on-accent: #141413;
    --hover: #2c2b28;
    --danger: #fc9d92;
    --warning: #e4b572;
    --star: #e4b572;
    --shadow: rgba(0, 0, 0, 0.55);
  }
}
.rss-app button, .rss-app input, .rss-app select { font: inherit; color: inherit; }
.rss-app button { cursor: pointer; }
.rss-app button:disabled { opacity: 0.55; cursor: default; }
.rss-sidebar {
  width: var(--sidebar-width, 300px);
  flex: 0 0 var(--sidebar-width, 300px);
  display: flex;
  flex-direction: column;
  min-height: 0;
  background: var(--sidebar-bg, var(--panel));
  border-right: 1px solid var(--border);
}
.rss-sidebar-head { display: flex; align-items: center; padding: 14px 12px 8px; }
.rss-brand-title { font-weight: 700; font-size: 15px; line-height: 1.1; }
.rss-brand-mark { width: 32px; height: 32px; border-radius: 9px; background: #f26522; color: white; display: grid; place-items: center; }
.icon-btn { border: 0; background: transparent; width: 30px; height: 30px; border-radius: 7px; display: inline-grid; place-items: center; color: var(--muted); padding: 0; flex-shrink: 0; }
.icon-btn:hover { background: var(--hover); color: var(--text); }
.icon-btn.small { width: 26px; height: 26px; }
.rss-sidebar-cta { padding: 12px 12px 10px; }
.add-feed-btn { width: 100%; display: flex; align-items: center; justify-content: center; gap: 7px; background: var(--accent); color: var(--on-accent); border: 0; border-radius: 8px; padding: 8px 10px; font-weight: 600; font-size: 13px; }
.add-feed-btn:hover { filter: brightness(1.06); }
.rss-section-head { display: flex; align-items: center; justify-content: space-between; padding: 2px 12px 4px 14px; text-transform: uppercase; font-size: 11px; letter-spacing: 0.06em; color: var(--muted); font-weight: 700; }
.section-actions { display: flex; gap: 2px; }
.rss-nav { padding: 0 10px 8px; display: flex; gap: 4px; }
.nav-tab { flex: 1; height: 34px; border: 0; background: transparent; border-radius: 8px; color: var(--muted); display: grid; place-items: center; cursor: pointer; }
.nav-tab:hover { background: var(--hover); color: var(--text); }
.nav-tab.active { background: var(--accent-soft); color: var(--accent-soft-text); }
.nav-row { display: flex; align-items: center; gap: 8px; padding: 7px 8px; border-radius: 8px; border: 0; background: transparent; width: 100%; text-align: left; min-height: 32px; color: var(--text); position: relative; cursor: pointer; }
.nav-row:hover { background: var(--hover); }
.nav-row.active { background: var(--accent-soft); color: var(--accent-soft-text); font-weight: 600; }
.nav-ico { width: 20px; display: inline-grid; place-items: center; opacity: 0.85; flex-shrink: 0; }
.nav-label { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.count-pill { font-size: 11px; background: color-mix(in srgb, var(--text) 9%, transparent); border-radius: 999px; padding: 1px 7px; font-weight: 600; min-width: 18px; text-align: center; flex-shrink: 0; }
.nav-row.active .count-pill { background: color-mix(in srgb, var(--accent) 16%, transparent); }
.count-pill.muted { opacity: 0.65; }
.rss-tree { flex: 1; min-height: 0; overflow-y: auto; padding: 0 8px 8px; }
.empty-tree { color: var(--muted); font-size: 12px; padding: 10px 6px; line-height: 1.5; }
.folder-block { margin-bottom: 1px; }
.folder-row { padding-left: 4px; }
.chev-btn { border: 0; background: transparent; width: 20px; height: 24px; padding: 0; display: inline-grid; place-items: center; color: var(--muted); flex-shrink: 0; }
.folder-ico { flex-shrink: 0; color: var(--muted); }
.folder-name { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-weight: 600; font-size: 13px; }
.folder-feeds { padding-left: 14px; }
.feed-wrap { position: relative; }
.feed-ico { width: 18px; height: 18px; display: inline-grid; place-items: center; flex-shrink: 0; color: var(--muted); }
.feed-ico img { width: 17px; height: 17px; border-radius: 4px; object-fit: contain; }
.feed-name { flex: 1; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 13px; }
.feed-row:not(.unread) .feed-name { color: var(--muted); font-weight: 400; }
.feed-row.dragging { opacity: 0.45; }
.feed-row.drop-before { box-shadow: inset 0 2px 0 var(--accent); }
.feed-row.drop-after { box-shadow: inset 0 -2px 0 var(--accent); }
.folder-row.drop-into { background: var(--accent-soft); color: var(--accent-soft-text); }
.error-dot { display: inline-flex; color: var(--warning); flex-shrink: 0; }
.more-btn { border: 0; background: transparent; width: 24px; height: 24px; border-radius: 5px; display: inline-grid; place-items: center; color: var(--muted); padding: 0; opacity: 0; flex-shrink: 0; }
.nav-row:hover .more-btn, .more-btn:focus { opacity: 1; }
.more-btn:hover { background: color-mix(in srgb, var(--text) 9%, transparent); }
.popover-menu { position: fixed; z-index: 50; background: var(--bg); border: 1px solid var(--border); border-radius: 9px; box-shadow: 0 8px 24px var(--shadow); padding: 4px; min-width: 170px; display: flex; flex-direction: column; gap: 1px; }
.popover-menu button { border: 0; background: transparent; text-align: left; padding: 6px 8px; border-radius: 6px; font-size: 13px; display: flex; align-items: center; gap: 8px; }
.popover-menu button:hover { background: var(--hover); }
.popover-menu button.danger { color: var(--danger); }
.rss-sidebar-bottom { border-top: 1px solid var(--border); padding: 8px; display: flex; flex-direction: column; gap: 2px; }
.quiet-action { border: 0; background: transparent; display: flex; align-items: center; gap: 8px; padding: 6px 8px; border-radius: 7px; color: var(--muted); font-size: 12px; text-align: left; }
.quiet-action:hover { background: var(--hover); color: var(--text); }
.hidden-input { display: none; }
.rss-main { flex: 1; min-width: 0; display: flex; flex-direction: column; min-height: 0; }
.rss-list-head { border-bottom: 1px solid var(--border); padding: 9px 14px 10px; display: flex; flex-direction: column; gap: 8px; background: var(--bg); }
.list-title-row { display: flex; align-items: center; justify-content: space-between; gap: 10px; }
.title-left { display: flex; align-items: center; gap: 8px; min-width: 0; }
.list-title { margin: 0; font-size: 17px; font-weight: 700; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.subtle-count { font-size: 12px; color: var(--muted); white-space: nowrap; }
.head-actions { display: flex; align-items: center; gap: 6px; flex-shrink: 0; }
.list-column-controls { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; padding: 8px 10px; border-bottom: 1px solid var(--border); position: sticky; top: 0; z-index: 4; background: var(--bg); }
.sort-btn { flex-shrink: 0; }
.segmented { display: inline-flex; border: 1px solid var(--border); border-radius: 8px; padding: 2px; gap: 2px; background: var(--panel); }
.segmented button { border: 0; background: transparent; padding: 3px 10px; border-radius: 6px; font-size: 12px; color: var(--muted); }
.segmented button.active { background: var(--bg); color: var(--text); font-weight: 600; box-shadow: 0 1px 3px var(--shadow); }
.ghost-btn { border: 1px solid var(--border); background: var(--bg); border-radius: 8px; padding: 6px 10px; font-size: 12px; display: inline-flex; align-items: center; justify-content: center; gap: 5px; }
.ghost-btn:hover:not(:disabled) { background: var(--hover); }
.ghost-btn.small { padding: 4px 8px; font-size: 12px; }
.ghost-btn.active { color: var(--accent-soft-text); border-color: var(--accent); background: var(--accent-soft); }
.primary-btn { border: 0; background: var(--accent); color: var(--on-accent); border-radius: 8px; padding: 8px 13px; font-weight: 600; font-size: 13px; }
.search-box { position: relative; margin-left: auto; flex: 1; min-width: 130px; max-width: none; }
.search-ico { position: absolute; left: 9px; top: 50%; transform: translateY(-50%); color: var(--muted); pointer-events: none; }
.search-box input { width: 100%; box-sizing: border-box; padding: 6px 9px 6px 28px; border: 1px solid var(--border); border-radius: 8px; background: var(--bg); outline: none; font-size: 12px; }
.search-box input:focus { border-color: var(--accent); }
.rss-content { flex: 1; display: flex; min-height: 0; }
.column-resizer { width: 5px; flex: 0 0 5px; margin-left: -3px; margin-right: -2px; cursor: col-resize; position: relative; z-index: 6; }
.column-resizer::after { content: ''; position: absolute; top: 0; bottom: 0; left: 2px; width: 1px; background: transparent; transition: background 0.12s; }
.column-resizer:hover::after, .column-resizer.dragging::after { background: var(--accent); width: 2px; left: 1.5px; }
.rss-list { width: var(--list-width, 360px); flex: 0 0 var(--list-width, 360px); border-right: 1px solid var(--border); overflow-y: auto; min-height: 0; background: var(--bg); }
.error-banner { margin: 8px 10px; background: color-mix(in srgb, var(--danger) 12%, transparent); color: var(--danger); border: 1px solid color-mix(in srgb, var(--danger) 30%, transparent); border-radius: 8px; padding: 7px 9px; font-size: 12px; display: flex; justify-content: space-between; align-items: center; gap: 8px; }
.error-banner button { border: 0; background: transparent; display: inline-grid; place-items: center; color: inherit; padding: 0; }
.list-state { color: var(--muted); padding: 34px 16px; display: flex; flex-direction: column; align-items: center; gap: 8px; font-size: 13px; text-align: center; }
.empty-emoji { width: 52px; height: 52px; border-radius: 50%; background: var(--panel); display: grid; place-items: center; margin-bottom: 4px; }
.item-list { display: flex; flex-direction: column; }
.item-row { display: flex; gap: 7px; padding: 11px 13px; border-bottom: 1px solid var(--border); cursor: pointer; align-items: flex-start; position: relative; }
.item-row:hover { background: var(--panel); }
.item-row.selected { background: var(--accent-soft); }
.item-row.selected::before { content: ''; position: absolute; left: 0; top: 0; bottom: 0; width: 3px; background: var(--accent); }
.unread-dot { width: 7px; height: 7px; border-radius: 50%; margin-top: 6px; flex: 0 0 7px; background: transparent; }
.unread-dot.show { background: var(--accent); }
.item-row-body { flex: 1; min-width: 0; }
.item-row-title { font-size: 13px; line-height: 1.35; color: var(--muted); display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.item-row.unread .item-row-title { color: var(--text); font-weight: 650; }
.item-row-snippet { font-size: 11.5px; line-height: 1.35; color: var(--muted); margin-top: 3px; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; opacity: 0.85; }
.item-row-meta { display: flex; align-items: center; gap: 8px; margin-top: 5px; font-size: 11px; color: var(--muted); }
.item-feed { max-width: 170px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.star-mark { color: var(--star); }
.load-more { margin: 12px; border: 1px solid var(--border); background: var(--bg); border-radius: 8px; padding: 8px; display: flex; align-items: center; justify-content: center; gap: 6px; color: var(--accent); font-weight: 600; font-size: 12px; }
.rss-reader { flex: 1; min-width: 0; overflow-y: auto; background: var(--bg); }
.reader-empty { height: 100%; display: flex; flex-direction: column; align-items: center; justify-content: center; text-align: center; color: var(--muted); gap: 4px; padding: 24px; }
.reader-empty-icon { width: 76px; height: 76px; border-radius: 50%; background: var(--panel); display: grid; place-items: center; margin-bottom: 6px; }
.reader-empty h2 { margin: 0; font-size: 17px; color: var(--text); }
.reader-empty p { margin: 2px 0; font-size: 13px; }
.shortcut-hint { opacity: 0.7; font-size: 12px !important; margin-top: 8px !important; }
.reader-article { min-height: 100%; }
.reader-head { display: flex; align-items: flex-start; gap: 6px; padding: 9px 18px; border-bottom: 1px solid var(--border); position: sticky; top: 0; background: color-mix(in srgb, var(--bg) 92%, transparent); backdrop-filter: blur(8px); z-index: 5; }
.reader-title { flex: 1; margin: 0; font-size: 17px; line-height: 1.35; font-weight: 600; min-width: 0; }
.reader-toolbar { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; padding: 8px 20px; border-bottom: 1px solid var(--border); font-size: 12px; color: var(--muted); }
.reader-feed { display: inline-flex; align-items: center; gap: 5px; font-weight: 600; color: var(--accent); }
.reader-feed img { width: 14px; height: 14px; border-radius: 3px; object-fit: contain; }
.toolbar-spacer { flex: 1; }
.open-original { display: inline-flex; align-items: center; gap: 4px; color: var(--accent); text-decoration: none; font-size: 12px; font-weight: 600; padding: 4px 6px; }
.open-original:hover { text-decoration: underline; }
.reader-error { margin: 12px 20px 0; background: color-mix(in srgb, var(--danger) 12%, transparent); color: var(--danger); border-radius: 8px; padding: 8px 10px; font-size: 12px; }
.reader-loading { display: flex; flex-direction: column; align-items: center; gap: 8px; padding: 40px 20px; color: var(--muted); font-size: 13px; }
.reader-media { padding: 16px 20px 0; display: flex; flex-direction: column; gap: 10px; }
.reader-media audio, .reader-media video { width: 100%; border-radius: 8px; background: #000; max-height: 60vh; }
.reader-media audio { background: transparent; }
.reader-hero { padding: 18px 26px 0; max-width: 860px; margin: 0 auto; display: flex; flex-direction: column; gap: 12px; }
.reader-hero img { width: 100%; height: auto; border-radius: 8px; display: block; }
.reader-content { padding: 22px 26px 60px; font-family: var(--reader-font, system-ui, sans-serif); font-size: var(--reader-size, 15px); line-height: 1.72; max-width: 860px; margin: 0 auto; overflow-wrap: break-word; }
.reader-article.view-full .reader-content { max-width: none; }
.reader-content h1, .reader-content h2, .reader-content h3 { line-height: 1.3; margin: 1.35em 0 0.5em; }
.reader-content p { margin: 0 0 1em; }
.reader-content a { color: var(--accent); }
.reader-content img, .reader-content video { max-width: 100%; height: auto; border-radius: 6px; margin: 12px 0; display: block; }
.reader-content .video-wrapper { position: relative; padding-bottom: 56.25%; height: 0; margin: 14px 0; }
.reader-content .video-wrapper iframe { position: absolute; inset: 0; width: 100%; height: 100%; border: 0; border-radius: 8px; }
.reader-content iframe { max-width: 100%; border: 0; border-radius: 8px; }
.reader-content pre { background: var(--panel); padding: 12px; border-radius: 8px; overflow-x: auto; font-size: 0.88em; line-height: 1.5; }
.reader-content code { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 0.9em; }
.reader-content blockquote { border-left: 3px solid var(--border); margin: 1em 0; padding: 0.2em 0 0.2em 1em; color: var(--muted); }
.reader-content table { border-collapse: collapse; width: 100%; display: block; overflow-x: auto; }
.reader-content img { cursor: zoom-in; }
.item-thumb { width: 64px; height: 46px; object-fit: cover; border-radius: 6px; flex-shrink: 0; align-self: center; background: var(--panel); }
.reader-no-content { padding: 24px 26px 60px; color: var(--muted); max-width: 860px; margin: 0 auto; }
.reader-no-content a { color: var(--accent); }
.reader-attachments { padding: 0 26px 50px; max-width: 860px; margin: 0 auto; display: flex; flex-direction: column; gap: 6px; }
.attachments-title { font-size: 11px; font-weight: 700; text-transform: uppercase; letter-spacing: 0.06em; color: var(--muted); margin-bottom: 2px; }
.reader-attachments a { color: var(--accent); font-size: 13px; text-decoration: none; }
.reader-attachments a:hover { text-decoration: underline; }
.dialog-backdrop { position: fixed; inset: 0; background: rgba(10, 15, 25, 0.44); display: flex; align-items: center; justify-content: center; z-index: 1000; padding: 16px; }
.dialog-box { background: var(--bg); color: var(--text); border-radius: 14px; width: min(460px, 100%); max-height: 90vh; padding: 18px 20px; box-shadow: 0 24px 70px rgba(0, 0, 0, 0.3); display: flex; flex-direction: column; gap: 9px; overflow: hidden; }
.dialog-box.wide { width: min(620px, 100%); }
.dialog-box.plan { width: min(860px, 100%); height: min(760px, 88vh); max-height: 88vh; }
.dialog-box.plan .plan-body { flex: 1; min-height: 0; display: flex; flex-direction: column; overflow: hidden; }
.dialog-box.plan .plan-list { flex: 1; min-height: 0; max-height: none; }
.dialog-head { display: flex; align-items: center; justify-content: space-between; }
.dialog-head h2 { margin: 0; font-size: 17px; }
.field-label { font-size: 12px; font-weight: 600; color: var(--muted); margin-top: 3px; display: block; }
.text-input { width: 100%; box-sizing: border-box; border: 1px solid var(--border); border-radius: 8px; padding: 7px 9px; background: var(--bg); color: var(--text); outline: none; font-size: 13px; }
.text-input:focus { border-color: var(--accent); }
.choices-box { border: 1px solid var(--border); border-radius: 8px; overflow: hidden; max-height: 170px; overflow-y: auto; margin-top: 4px; }
.choices-title { padding: 6px 9px; font-size: 11px; color: var(--muted); background: var(--panel); font-weight: 600; }
.choice-item { width: 100%; border: 0; border-top: 1px solid var(--border); background: var(--bg); padding: 7px 9px; text-align: left; display: flex; flex-direction: column; gap: 2px; font-size: 12px; }
.choice-item:hover { background: var(--hover); }
.choice-item span { color: var(--muted); font-size: 11px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.dialog-text { margin: 6px 0; line-height: 1.55; }
.dialog-error { background: color-mix(in srgb, var(--danger) 12%, transparent); color: var(--danger); border-radius: 8px; padding: 7px 9px; font-size: 12px; }
.dialog-loading { display: flex; align-items: center; gap: 8px; padding: 20px 0; color: var(--muted); font-size: 13px; }
.dialog-actions { display: flex; justify-content: flex-end; gap: 8px; margin-top: 6px; flex-shrink: 0; }
.icon-preview-row { display: flex; align-items: center; gap: 12px; padding: 4px 0 2px; }
.icon-preview { width: 52px; height: 52px; border: 1px solid var(--border); border-radius: 10px; display: grid; place-items: center; flex-shrink: 0; background: var(--bg); }
.icon-preview img { width: 36px; height: 36px; object-fit: contain; border-radius: 5px; }
.icon-feed-name { font-weight: 600; font-size: 13px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; max-width: 320px; }
.icon-hint { font-size: 11px; color: var(--muted); margin-top: 2px; }
.settings-scroll { overflow-y: auto; padding-right: 4px; display: flex; flex-direction: column; gap: 8px; }
.settings-group-title { font-size: 11px; font-weight: 700; text-transform: uppercase; letter-spacing: 0.06em; color: var(--muted); margin-top: 8px; padding-bottom: 3px; border-bottom: 1px solid var(--border); }
.settings-grid { display: grid; gap: 8px 12px; }
.settings-grid.two { grid-template-columns: 1fr 1fr; }
.field-block { display: flex; flex-direction: column; gap: 3px; font-size: 12px; font-weight: 600; color: var(--muted); }
.field-block .text-input { font-weight: 400; }
.field-hint { font-size: 11px; color: var(--muted); line-height: 1.4; align-self: end; }
.check-row { display: flex; align-items: center; gap: 8px; font-size: 12px; margin-top: 2px; }
.check-row input { accent-color: var(--accent); }
.settings-actions-row { display: flex; flex-wrap: wrap; gap: 6px; padding-bottom: 4px; }
.plan-summary { font-size: 13px; color: var(--muted); margin: 2px 0 8px; line-height: 1.5; }
.plan-summary strong { color: var(--text); }
.plan-list { overflow-y: auto; display: flex; flex-direction: column; border: 1px solid var(--border); border-radius: 8px; max-height: 360px; }
.plan-row { padding: 10px 12px; border-bottom: 1px solid var(--border); }
.plan-row:last-child { border-bottom: 0; }
.plan-title { font-size: 14px; font-weight: 600; }
.plan-meta { font-size: 12px; color: var(--muted); margin-top: 3px; }
.empty-plan { padding: 24px; text-align: center; color: var(--muted); font-size: 13px; }
.shortcuts-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 7px 16px; overflow-y: auto; padding: 4px 2px; }
.shortcut-row { display: flex; align-items: center; gap: 8px; font-size: 12px; }
.shortcut-row kbd { background: var(--panel); border: 1px solid var(--border); border-radius: 5px; padding: 2px 7px; font-family: ui-monospace, monospace; font-size: 11px; min-width: 42px; text-align: center; color: var(--text); }
.shortcut-row span { color: var(--muted); }
.toast { position: fixed; bottom: 18px; left: 50%; transform: translateX(-50%); background: #1f2430; color: #fff; border-radius: 999px; padding: 8px 14px; font-size: 12px; z-index: 1100; box-shadow: 0 8px 26px rgba(0, 0, 0, 0.28); }
.spinning { animation: rss-spin 0.9s linear infinite; }
@keyframes rss-spin { to { transform: rotate(360deg); } }
.fade-enter-active, .fade-leave-active { transition: opacity 0.2s ease; }
.fade-enter-from, .fade-leave-to { opacity: 0; }
@media (max-width: 980px) {
  .rss-sidebar { width: 240px; flex-basis: 240px; }
  .rss-list { width: 300px; flex-basis: 300px; }
  .reader-content { padding: 18px 20px 50px; }
  .settings-grid.two { grid-template-columns: 1fr; }
  .shortcuts-grid { grid-template-columns: 1fr; }
}

.rss-app .rss-brand-title { font-family: var(--font-display); font-weight: 400; font-size: 21px; line-height: 1.15; letter-spacing: 0; }
.rss-app .rss-section-head { font-size: 11.5px; font-weight: 800; letter-spacing: 0.08em; padding: 4px 12px 6px 14px; }
.rss-app .add-feed-btn { font-size: 14px; font-weight: 600; padding: 9px 11px; border-radius: 9px; }
.rss-app .nav-row { font-size: 14.5px; padding: 8px 9px; min-height: 34px; gap: 9px; border-radius: 9px; }
.rss-app .nav-row.active { font-weight: 600; }
.rss-app .folder-name { font-size: 14.5px; font-weight: 600; }
.rss-app .feed-name { font-size: 14.5px; }
.rss-app .count-pill { font-size: 12px; padding: 1px 7px; font-weight: 600; }
.rss-app .empty-tree { font-size: 13.5px; line-height: 1.6; }
.rss-app .list-title { font-family: var(--font-display); font-weight: 400; font-size: 29px; line-height: 1.2; letter-spacing: 0; color: var(--text); }
.rss-app .subtle-count { font-size: 13.5px; }
.rss-app .segmented button { font-size: 13px; padding: 4px 11px; }
.rss-app .ghost-btn { font-size: 13.5px; padding: 7px 11px; border-radius: 9px; }
.rss-app .primary-btn { font-size: 14px; padding: 8px 14px; border-radius: 9px; font-weight: 600; }
.rss-app .search-box input { font-size: 14px; padding: 8px 10px 8px 31px; border-radius: 9px; }
.rss-app .search-box svg { width: 16px; height: 16px; }
.rss-app .item-row-title { font-size: 15.5px; line-height: 1.4; }
.rss-app .item-row.unread .item-row-title { font-weight: 600; }
.rss-app .item-row-snippet { font-size: 13px; line-height: 1.5; opacity: 0.9; }
.rss-app .item-row-meta { font-size: 12px; margin-top: 6px; }
.rss-app .error-banner { font-size: 13.5px; padding: 8px 10px; }
.rss-app .list-state { font-size: 14.5px; line-height: 1.6; }
.rss-app .load-more { font-size: 13.5px; padding: 10px; border-radius: 9px; }
.rss-app .reader-title { font-family: var(--font-display); font-weight: 400; font-size: 25px; line-height: 1.3; letter-spacing: 0; color: var(--text); }
.rss-app .reader-empty, .rss-app .reader-empty h2 { color: var(--text); }
.rss-app .reader-empty p { color: var(--muted); }
.rss-app .reader-content { color: var(--text); }
.rss-app .dialog-head h2 { color: var(--text); }
.rss-app .field-label, .rss-app .settings-group-title { color: var(--muted); }
.rss-app .reader-toolbar { font-size: 13px; padding: 10px 22px; }
.rss-app .reader-feed { font-size: 13.5px; }
.rss-app .open-original { font-size: 13px; }
.rss-app .reader-content { font-size: var(--reader-size, 17px); line-height: 1.72; max-width: 860px; padding: 26px 28px 64px; }
.rss-app .reader-content p { margin: 0 0 1.1em; }
.rss-app .reader-content h1, .rss-app .reader-content h2, .rss-app .reader-content h3 { font-family: var(--font-display); font-weight: 400; line-height: 1.3; }
.rss-app .reader-toolbar .ghost-btn, .rss-app .reader-toolbar .primary-btn { font-size: 13px; }
.rss-app .reader-error { font-size: 13.5px; }
.rss-app .reader-loading { font-size: 14px; }
.rss-app .dialog-head h2 { font-size: 20px; font-weight: 600; }
.rss-app .field-label { font-size: 13px; font-weight: 600; }
.rss-app .text-input { font-size: 14px; padding: 8px 10px; border-radius: 9px; }
.rss-app .settings-group-title { font-size: 12px; font-weight: 800; letter-spacing: 0.07em; }
.rss-app .settings-group-title { margin-top: 10px; padding-bottom: 5px; }
.rss-app .field-block { font-size: 13px; gap: 4px; }
.rss-app .field-hint { font-size: 12px; line-height: 1.5; }
.rss-app .storage-usage { font-size: 12.5px; color: var(--text); margin-top: 6px; }
.rss-app .storage-usage strong { font-weight: 600; }
.rss-app .check-row { font-size: 13px; }
.rss-app .settings-grid { gap: 12px; }
.rss-app .rss-sidebar { width: var(--sidebar-width, 310px); flex-basis: var(--sidebar-width, 310px); }
.rss-app .rss-nav { padding: 0 10px 8px; gap: 4px; }
.rss-app .rss-tree { padding: 4px 10px; }
.rss-app .list-title-row { padding-top: 2px; }

.rss-app, .rss-app * { scrollbar-width: none; -ms-overflow-style: none; }
.rss-app *::-webkit-scrollbar { width: 0; height: 0; display: none; }
</style>
