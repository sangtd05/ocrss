import '@fontsource/fira-sans/400.css'
import '@fontsource/fira-sans/400-italic.css'
import '@fontsource/fira-sans/600.css'
import '@fontsource/fira-sans/800.css'
import '@fontsource/alfa-slab-one/400.css'
import { defineWebApplication, Extension, AppMenuItemExtension } from '@opencloud-eu/web-pkg'
import { urlJoin } from '@opencloud-eu/web-client'
import { computed } from 'vue'
import { RouteRecordRaw } from 'vue-router'
import App from './App.vue'
import rssIcon from './assets/rss-icon.svg?url'

const appId = 'rss'
const APP_ICON = { src: rssIcon }
const APP_COLOR = '#C2410C'

export default defineWebApplication({
  setup() {
    const appInfo = {
      id: appId,
      name: 'RSS',
      icon: APP_ICON,
      color: APP_COLOR
    }
    const routes: RouteRecordRaw[] = [
      {
        path: '/',
        name: 'rss-root',
        component: App,
        meta: { authContext: 'user', title: 'RSS' }
      }
    ]
    const extensions = computed<Extension[]>(() => {
      const menuItems: AppMenuItemExtension[] = [
        {
          id: `app.${appId}.menuItem`,
          type: 'appMenuItem',
          label: () => appInfo.name,
          color: appInfo.color,
          icon: appInfo.icon,
          path: urlJoin(appId),
          priority: 10.5
        }
      ]
      return [...menuItems]
    })
    return { appInfo, routes, extensions }
  }
})
