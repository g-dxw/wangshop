<template>
  <nav class="store-nav" :class="{ 'store-nav--scrolled': scrolled }" :aria-label="t('footer.quickLinks')">
    <div class="store-nav__inner">
      <router-link to="/" class="store-nav__brand" :title="brandSiteName">
        <BrandIdentity compact-on-mobile />
      </router-link>

      <div class="store-nav__links scrollbar-hide">
        <template v-for="item in menuItems" :key="item.key">
          <router-link v-if="item.type === 'route'" :to="item.path" class="store-nav__link" exact-active-class="store-nav__link--active">
            {{ item.label }}
          </router-link>
          <a v-else :href="item.path" :target="item.target" rel="noopener noreferrer" class="store-nav__link">
            {{ item.label }}
          </a>
        </template>
      </div>

      <div class="store-nav__actions">
        <router-link v-if="!userAuthStore.isAuthenticated" to="/guest/orders" class="store-nav__link store-nav__desktop">
          {{ t('navbar.guestOrders') }}
        </router-link>
        <router-link :to="userAuthStore.isAuthenticated ? '/me' : '/auth/login'" class="store-nav__icon store-nav__desktop" :aria-label="userAuthStore.isAuthenticated ? t('navbar.personalCenter') : t('navbar.login')" :title="userAuthStore.isAuthenticated ? t('navbar.personalCenter') : t('navbar.login')">
          <User />
        </router-link>
        <button v-if="userAuthStore.isAuthenticated" type="button" class="store-nav__icon store-nav__desktop" :aria-label="t('navbar.logout')" :title="t('navbar.logout')" @click="userAuthStore.logout()">
          <LogOut />
        </button>
        <button type="button" class="store-nav__icon" :aria-label="t('resellerConsole.common.toggleTheme')" :title="t('resellerConsole.common.toggleTheme')" @click="toggleTheme">
          <Sun v-if="theme === 'dark'" />
          <Moon v-else />
        </button>
        <Popover v-model:open="langOpen">
          <PopoverTrigger as-child>
            <button type="button" class="store-nav__icon store-nav__language store-nav__desktop" :aria-label="t('navbar.selectLanguage')" :title="t('navbar.selectLanguage')">
              <Globe2 />
              <span>{{ currentLocale }}</span>
            </button>
          </PopoverTrigger>
          <PopoverContent align="end" class="w-40 p-2">
            <div class="mb-1 border-b px-3 pb-2 text-xs text-muted-foreground">{{ t('navbar.selectLanguage') }}</div>
            <button v-for="lang in languages" :key="lang.code" type="button" class="flex min-h-11 w-full items-center justify-between rounded-md px-3 text-left text-sm transition-colors hover:bg-accent hover:text-accent-foreground" :class="{ 'font-semibold text-foreground': appStore.locale === lang.code }" @click="changeLanguage(lang.code)">
              {{ lang.name }}
              <span v-if="appStore.locale === lang.code" class="h-1.5 w-1.5 rounded-full bg-foreground"></span>
            </button>
          </PopoverContent>
        </Popover>
        <router-link to="/cart" class="store-nav__icon store-nav__cart" :aria-label="t('navbar.cart')" :title="t('navbar.cart')">
          <ShoppingBag />
          <span v-if="cartCount > 0" class="store-nav__count" :class="{ 'theme-bounce-in': cartBounce }">{{ cartCount > 99 ? '99+' : cartCount }}</span>
        </router-link>
        <button ref="menuTriggerRef" type="button" class="store-nav__icon store-nav__menu" :aria-label="t('navbar.more')" :aria-expanded="showMobileMenu" aria-controls="store-mobile-menu" @click="toggleMobileMenu">
          <Menu />
        </button>
      </div>
    </div>
  </nav>

  <Teleport to="body">
    <Transition name="store-menu-overlay">
      <div v-if="showMobileMenu" class="store-menu-overlay" @click="showMobileMenu = false"></div>
    </Transition>
    <Transition name="store-menu-panel">
      <div v-if="showMobileMenu" id="store-mobile-menu" ref="mobileMenuRef" class="store-mobile-menu" role="dialog" aria-modal="true" :aria-label="t('navbar.more')">
        <div class="store-mobile-menu__header">
          <span>{{ brandSiteName }}</span>
          <button ref="menuCloseRef" type="button" class="store-mobile-menu__close" :aria-label="t('announcement.close')" @click="showMobileMenu = false"><X /></button>
        </div>
        <div class="store-mobile-menu__links">
          <template v-for="item in menuItems" :key="item.key">
            <router-link v-if="item.type === 'route'" :to="item.path" class="store-mobile-menu__link" exact-active-class="store-mobile-menu__link--active" @click="showMobileMenu = false">{{ item.label }}</router-link>
            <a v-else :href="item.path" :target="item.target" rel="noopener noreferrer" class="store-mobile-menu__link" @click="showMobileMenu = false">{{ item.label }}</a>
          </template>
        </div>
        <div class="store-mobile-menu__account">
          <router-link v-if="!userAuthStore.isAuthenticated" to="/guest/orders" class="store-mobile-menu__link" @click="showMobileMenu = false">{{ t('navbar.guestOrders') }}</router-link>
          <router-link :to="userAuthStore.isAuthenticated ? '/me' : '/auth/login'" class="store-mobile-menu__link" @click="showMobileMenu = false">{{ userAuthStore.isAuthenticated ? t('navbar.personalCenter') : t('navbar.login') }}</router-link>
          <button v-if="userAuthStore.isAuthenticated" type="button" class="store-mobile-menu__link" @click="userAuthStore.logout(); showMobileMenu = false">{{ t('navbar.logout') }}</button>
        </div>
        <div class="store-mobile-menu__languages">
          <span>{{ t('navbar.selectLanguage') }}</span>
          <button v-for="lang in languages" :key="lang.code" type="button" :class="{ 'store-mobile-menu__language--active': appStore.locale === lang.code }" @click="changeLanguage(lang.code); showMobileMenu = false">{{ lang.name }}</button>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, nextTick, onMounted, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'
import { useCartStore } from '../stores/cart'
import { useUserAuthStore } from '../stores/userAuth'
import { useTheme } from '../utils/theme'
import BrandIdentity from './BrandIdentity.vue'
import { useNavConfig } from '../composables/useNavConfig'
import { Sun, Moon, ShoppingBag, User, LogOut, Globe2, Menu, X } from 'lucide-vue-next'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'

const { t } = useI18n()
const appStore = useAppStore()
const route = useRoute()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const { theme, toggleTheme } = useTheme()
const { primaryNavItems: menuItems } = useNavConfig()
const showMobileMenu = ref(false)
const menuTriggerRef = ref<HTMLButtonElement | null>(null)
const menuCloseRef = ref<HTMLButtonElement | null>(null)
const mobileMenuRef = ref<HTMLElement | null>(null)
let previousBodyOverflow: string | null = null
let unmounted = false
const langOpen = ref(false)
const scrolled = ref(false)
const cartBounce = ref(false)

const languages = [
  { code: 'zh-CN', name: '简体中文' },
  { code: 'zh-TW', name: '繁體中文' },
  { code: 'en-US', name: 'English' },
]

const currentLocale = computed(() => {
  const lang = languages.find(l => l.code === appStore.locale)
  if (!lang) return 'CN'
  return lang.code === 'en-US' ? 'EN' : (lang.code === 'zh-CN' ? '简' : '繁')
})
const cartCount = computed(() => cartStore.totalItems)
const brandSiteName = computed(() => appStore.siteName)
const toggleMobileMenu = () => { showMobileMenu.value = !showMobileMenu.value }
const changeLanguage = (langCode: string) => {
  appStore.setLocale(langCode)
  langOpen.value = false
}
const handleScroll = () => { scrolled.value = window.scrollY > 20 }
const restoreBodyScroll = () => {
  if (previousBodyOverflow === null) return
  document.body.style.overflow = previousBodyOverflow
  previousBodyOverflow = null
}
watch(showMobileMenu, async (open) => {
  if (open) {
    previousBodyOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    await nextTick()
    if (!unmounted && showMobileMenu.value) menuCloseRef.value?.focus({ preventScroll: true })
    return
  }
  restoreBodyScroll()
  await nextTick()
  if (!unmounted && !showMobileMenu.value) menuTriggerRef.value?.focus({ preventScroll: true })
})
watch(() => route.fullPath, () => { showMobileMenu.value = false })
const handleMenuKeydown = (event: KeyboardEvent) => {
  if (!showMobileMenu.value) return
  if (event.key === 'Escape') {
    event.preventDefault()
    showMobileMenu.value = false
    return
  }
  if (event.key !== 'Tab') return
  const menu = mobileMenuRef.value
  if (!menu) return
  const focusable = [...menu.querySelectorAll<HTMLElement>('a[href], button:not([disabled]), [tabindex]:not([tabindex="-1"])')]
    .filter(element => element.getClientRects().length > 0)
  const first = focusable[0]
  const last = focusable[focusable.length - 1]
  if (!first || !last) return
  const active = document.activeElement
  if (!menu.contains(active) || (!event.shiftKey && active === last) || (event.shiftKey && active === first)) {
    event.preventDefault()
    const target = event.shiftKey ? last : first
    target.focus()
  }
}
const handleResize = () => {
  if (window.innerWidth >= 1024) showMobileMenu.value = false
}
watch(cartCount, (newVal, oldVal) => {
  if (newVal > oldVal) {
    cartBounce.value = true
    setTimeout(() => { cartBounce.value = false }, 400)
  }
})
onMounted(() => {
  handleScroll()
  window.addEventListener('scroll', handleScroll, { passive: true })
  window.addEventListener('keydown', handleMenuKeydown)
  window.addEventListener('resize', handleResize)
})
onUnmounted(() => {
  unmounted = true
  restoreBodyScroll()
  window.removeEventListener('scroll', handleScroll)
  window.removeEventListener('keydown', handleMenuKeydown)
  window.removeEventListener('resize', handleResize)
})
</script>

<style scoped>
.store-nav {
  position: fixed;
  inset: 0 0 auto;
  z-index: 50;
  height: 48px;
  background: rgba(22, 22, 23, 0.86);
  color: #f5f5f7;
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  transition: box-shadow 200ms ease;
}
.store-nav--scrolled { box-shadow: 0 1px 0 rgba(255, 255, 255, 0.08); }
.store-nav__inner { display: flex; align-items: center; gap: 28px; height: 48px; max-width: 1120px; margin: 0 auto; padding: 0 22px; }
.store-nav__brand { display: inline-flex; flex: none; max-width: 160px; }
.store-nav__brand :deep(.brand-identity) { gap: 8px; color: #f5f5f7; }
.store-nav__brand :deep(.brand-identity__mark) { width: 28px; height: 28px; border-radius: 7px; box-shadow: none; }
.store-nav__brand :deep(.brand-identity--custom .brand-identity__mark) { width: auto; max-width: 130px; border-radius: 0; }
.store-nav__brand :deep(.brand-identity__name) { font-size: 14px; line-height: 20px; font-weight: 600; letter-spacing: -0.025em; }
.store-nav__links { display: flex; align-items: center; flex: 1; min-width: 0; gap: 20px; overflow-x: auto; }
.store-nav__link { display: inline-flex; align-items: center; flex: none; min-height: 44px; font-size: 12.5px; font-weight: 400; line-height: 1.2; color: rgba(245, 245, 247, 0.78); white-space: nowrap; transition: color 160ms ease; }
.store-nav__link:hover, .store-nav__link--active { color: #fff; }
.store-nav__actions { display: flex; align-items: center; flex: none; gap: 3px; margin-left: auto; }
.store-nav__actions > .store-nav__link { margin-right: 10px; }
.store-nav__icon { position: relative; display: inline-flex; align-items: center; justify-content: center; flex: none; width: 34px; min-height: 44px; padding: 0; border: 0; background: transparent; color: rgba(245, 245, 247, 0.78); cursor: pointer; transition: color 160ms ease; }
.store-nav__icon:hover { color: #fff; }
.store-nav__icon svg { width: 16px; height: 16px; stroke-width: 1.6; }
.store-nav__language { width: auto; gap: 5px; padding: 0 7px; font-size: 10px; }
.store-nav__count { position: absolute; top: 4px; right: -1px; display: grid; min-width: 15px; height: 15px; place-items: center; padding: 0 4px; border-radius: 8px; background: #f5f5f7; color: #1d1d1f; font-size: 9px; font-weight: 600; }
.store-nav__menu { display: none; }
.store-nav a:focus-visible, .store-nav button:focus-visible { outline: 2px solid #fff; outline-offset: 1px; border-radius: 4px; }
.scrollbar-hide { scrollbar-width: none; }
.scrollbar-hide::-webkit-scrollbar { display: none; }
.store-menu-overlay { position: fixed; inset: 0; z-index: 60; background: rgba(0, 0, 0, 0.4); backdrop-filter: blur(5px); }
.store-mobile-menu { position: fixed; inset: 0 0 auto; z-index: 70; max-height: 100dvh; overflow-y: auto; overscroll-behavior: contain; padding: 0 28px 30px; background: #161617; color: #f5f5f7; }
.store-mobile-menu__header { display: flex; align-items: center; justify-content: space-between; min-height: 60px; border-bottom: 1px solid rgba(255, 255, 255, 0.12); font-size: 13px; font-weight: 600; }
.store-mobile-menu__close { display: grid; width: 44px; height: 44px; place-items: center; color: #d2d2d7; }
.store-mobile-menu__close svg { width: 20px; height: 20px; }
.store-mobile-menu__links { padding: 14px 0; }
.store-mobile-menu__link { display: flex; align-items: center; min-height: 46px; width: 100%; color: #d2d2d7; font-size: 21px; font-weight: 500; text-align: left; }
.store-mobile-menu__link:hover, .store-mobile-menu__link--active { color: #fff; }
.store-mobile-menu__account { padding-top: 12px; border-top: 1px solid rgba(255, 255, 255, 0.12); }
.store-mobile-menu__account .store-mobile-menu__link { min-height: 44px; font-size: 14px; font-weight: 400; }
.store-mobile-menu__languages { display: flex; flex-wrap: wrap; align-items: center; column-gap: 20px; margin-top: 20px; border-top: 1px solid rgba(255, 255, 255, 0.12); padding-top: 18px; font-size: 12px; color: #a1a1a6; }
.store-mobile-menu__languages > span { flex-basis: 100%; margin-bottom: 5px; }
.store-mobile-menu__languages button { min-height: 44px; color: #d2d2d7; }
.store-mobile-menu__languages .store-mobile-menu__language--active { color: #fff; }
.store-mobile-menu a:focus-visible, .store-mobile-menu button:focus-visible { outline: 2px solid #fff; outline-offset: 2px; border-radius: 4px; }
.store-menu-overlay-enter-active, .store-menu-overlay-leave-active { transition: opacity 200ms ease; }
.store-menu-overlay-enter-from, .store-menu-overlay-leave-to { opacity: 0; }
.store-menu-panel-enter-active, .store-menu-panel-leave-active { transition: transform 250ms ease, opacity 250ms ease; }
.store-menu-panel-enter-from, .store-menu-panel-leave-to { opacity: 0; transform: translateY(-16px); }
@media (max-width: 1023px) {
  .store-nav__inner { gap: 16px; padding: 0 16px; }
  .store-nav__links, .store-nav__desktop { display: none; }
  .store-nav__actions { gap: 3px; }
  .store-nav__icon { width: 44px; }
  .store-nav__menu { display: inline-flex; }
  .store-nav__icon svg { width: 18px; height: 18px; }
}
@media (min-width: 1024px) { .store-menu-overlay, .store-mobile-menu { display: none; } }
@media (prefers-reduced-motion: reduce) {
  .store-nav, .store-nav__link, .store-nav__icon, .store-menu-overlay-enter-active, .store-menu-overlay-leave-active, .store-menu-panel-enter-active, .store-menu-panel-leave-active { transition: none; }
}
</style>
