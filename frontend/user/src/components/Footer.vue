<template>
  <footer class="store-footer">
    <div class="store-footer__inner">
      <div class="store-footer__intro">
        <router-link to="/" class="store-footer__brand" :title="brandSiteName"><BrandIdentity /></router-link>
        <p>{{ brandDescription || t('footer.description') }}</p>
      </div>

      <div class="store-footer__columns">
        <div class="store-footer__column">
          <h2>{{ t('vault.footer.shop') }}</h2>
          <router-link v-for="item in quickLinks" :key="item.path" :to="item.path">{{ t(item.label) }}</router-link>
        </div>
        <div class="store-footer__column">
          <h2>{{ t('navbar.personalCenter') }}</h2>
          <router-link :to="userAuthStore.isAuthenticated ? '/me' : '/auth/login'">{{ userAuthStore.isAuthenticated ? t('navbar.personalCenter') : t('navbar.login') }}</router-link>
          <router-link to="/cart">{{ t('navbar.cart') }}</router-link>
          <router-link v-if="!userAuthStore.isAuthenticated" to="/guest/orders">{{ t('navbar.guestOrders') }}</router-link>
          <router-link v-else to="/me/orders">{{ t('personalCenter.tabs.orders') }}</router-link>
        </div>
        <div class="store-footer__column">
          <h2>{{ t('vault.footer.support') }}</h2>
          <router-link v-if="aboutEnabled" to="/about">{{ t('nav.about') }}</router-link>
          <a v-if="config?.contact?.telegram" :href="config.contact.telegram" target="_blank" rel="noopener noreferrer">Telegram</a>
          <a v-if="config?.contact?.whatsapp" :href="config.contact.whatsapp" target="_blank" rel="noopener noreferrer">WhatsApp</a>
          <a v-if="config?.contact?.email" :href="`mailto:${config.contact.email}`">{{ t('footer.email') }}</a>
          <a v-if="config?.contact?.support_url" :href="config.contact.support_url" :target="config.contact.support_url.startsWith('https://') ? '_blank' : undefined" rel="noopener noreferrer">{{ t('footer.supportUrl') }}</a>
        </div>
        <div class="store-footer__column">
          <h2>{{ t('vault.footer.legal') }}</h2>
          <router-link to="/privacy">{{ t('footer.privacy') }}</router-link>
          <router-link to="/terms">{{ t('footer.terms') }}</router-link>
          <a v-for="link in footerLinks" :key="link.name" :href="link.url || undefined" :target="link.url ? '_blank' : undefined" rel="noopener noreferrer">{{ link.name }}</a>
        </div>
      </div>

      <div class="store-footer__bottom">
        <p>&copy; {{ currentYear }} {{ brandSiteName }}. {{ t('footer.rights') }}</p>
        <div class="store-footer__legal">
          <router-link to="/privacy">{{ t('footer.privacy') }}</router-link>
          <router-link to="/terms">{{ t('footer.terms') }}</router-link>
        </div>
        <a href="https://github.com/dujiao-next" target="_blank" rel="noopener noreferrer" class="store-footer__credit">Dujiao-Next</a>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'
import { useUserAuthStore } from '../stores/userAuth'
import { useNavConfig } from '../composables/useNavConfig'
import BrandIdentity from './BrandIdentity.vue'
import { getLocalizedText } from '../utils/resellerSiteConfig'

const { t } = useI18n()
const appStore = useAppStore()
const userAuthStore = useUserAuthStore()
const config = computed(() => appStore.config)
const brandSiteName = computed(() => appStore.siteName)
const brandDescription = computed(() => {
  const desc = config.value?.brand?.site_description
  if (desc && typeof desc === 'object') {
    const val = desc[appStore.locale] || desc['zh-CN'] || ''
    return typeof val === 'string' ? val.trim() : ''
  }
  return ''
})
const { isListMode, blogEnabled, noticeEnabled, aboutEnabled } = useNavConfig()
const quickLinks = computed(() => [
  { path: '/', label: 'nav.home' },
  ...(!isListMode.value ? [{ path: '/products', label: 'nav.products' }] : []),
  ...(blogEnabled.value ? [{ path: '/blog', label: 'nav.blog' }] : []),
  ...(noticeEnabled.value ? [{ path: '/notice', label: 'nav.notice' }] : []),
])
const footerLinks = computed(() => {
  const links = config.value?.footer_links
  if (!Array.isArray(links)) return []
  return links
    .map((item: any) => ({
      name: typeof item?.name === 'string' ? item.name.trim() : getLocalizedText(item?.name, appStore.locale),
      url: String(item?.url || '').trim(),
    }))
    .filter((item) => item.name)
})
const currentYear = new Date().getFullYear()
</script>

<style scoped>
.store-footer { background: #f5f5f7; color: #6e6e73; font-size: 12px; line-height: 1.5; }
.store-footer__inner { max-width: 1120px; margin: 0 auto; padding: 36px 22px 20px; }
.store-footer__intro { display: flex; align-items: center; gap: 28px; padding-bottom: 26px; border-bottom: 1px solid #d2d2d7; }
.store-footer__brand { display: inline-flex; flex: none; max-width: 200px; }
.store-footer__brand :deep(.brand-identity) { gap: 8px; }
.store-footer__brand :deep(.brand-identity__mark) { width: 30px; height: 30px; border-radius: 8px; box-shadow: none; }
.store-footer__brand :deep(.brand-identity--custom .brand-identity__mark) { width: auto; max-width: 160px; border-radius: 0; }
.store-footer__brand :deep(.brand-identity__name) { font-size: 16px; line-height: 22px; font-weight: 600; letter-spacing: -0.025em; }
.store-footer__intro p { max-width: 640px; margin: 0; }
.store-footer__columns { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 36px; padding: 28px 0 34px; }
.store-footer__column { display: flex; align-items: flex-start; flex-direction: column; gap: 9px; min-width: 0; }
.store-footer__column h2 { margin: 0 0 2px; color: #1d1d1f; font-size: 12px; font-weight: 600; }
.store-footer a { color: inherit; text-decoration: none; }
.store-footer a:hover { color: #1d1d1f; text-decoration: underline; text-underline-offset: 2px; }
.store-footer a:focus-visible { outline: 2px solid var(--ui-accent); outline-offset: 3px; border-radius: 2px; }
.store-footer__column a { max-width: 100%; overflow-wrap: anywhere; }
.store-footer__bottom { display: flex; flex-wrap: wrap; align-items: center; gap: 12px 24px; border-top: 1px solid #d2d2d7; padding-top: 16px; font-size: 11px; }
.store-footer__bottom p { margin: 0; }
.store-footer__legal { display: flex; align-items: center; }
.store-footer__legal a + a { margin-left: 10px; border-left: 1px solid #c7c7cc; padding-left: 10px; }
.store-footer__credit { margin-left: auto; }
.dark .store-footer { background: #161617; color: #a1a1a6; }
.dark .store-footer__intro, .dark .store-footer__bottom { border-color: #38383a; }
.dark .store-footer__column h2, .dark .store-footer a:hover { color: #f5f5f7; }
@media (max-width: 640px) {
  .store-footer__inner { padding: 28px 22px 20px; }
  .store-footer__intro { align-items: flex-start; flex-direction: column; gap: 14px; padding-bottom: 24px; }
  .store-footer__columns { grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 30px 24px; padding: 24px 0 28px; }
  .store-footer__column { gap: 0; }
  .store-footer__column h2 { margin-bottom: 7px; }
  .store-footer__column a { display: flex; align-items: center; min-height: 36px; }
  .store-footer__bottom { align-items: flex-start; flex-direction: column; gap: 12px; }
  .store-footer__credit { margin-left: 0; }
}
</style>
