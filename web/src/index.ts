import { defineWebApplication, Extension, AppMenuItemExtension } from '@opencloud-eu/web-pkg'
import { urlJoin } from '@opencloud-eu/web-client'
import { computed } from 'vue'
import { RouteRecordRaw } from 'vue-router'
import App from './App.vue'

const appId = 'rss'

export default defineWebApplication({
  setup() {
    const appInfo = {
      id: appId,
      name: 'RSS',
      icon: 'rss',
      color: 'var(--oc-role-secondary)'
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
          path: urlJoin(appId)
        }
      ]
      return [...menuItems]
    })
    return { appInfo, routes, extensions }
  }
})
