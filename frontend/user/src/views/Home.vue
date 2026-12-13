<template>
  <div class="home-page min-h-screen bg-background text-foreground">
    <ProductCatalog :storefront="isStorefront" :layout="isListMode ? 'list' : 'grid'" @category-name="seoCategoryName = $event">
      <template #promotion>
        <section v-if="showHeroSection" class="home-promotion">
          <div v-if="bannerLoading" class="home-banner theme-skeleton"></div>
          <div v-else class="home-banner" @touchstart="onBannerTouchStart" @touchend="onBannerTouchEnd">
            <Transition name="banner-fade" mode="out-in"><img v-if="heroImage" :key="heroImage" :src="heroImage" alt="" class="home-banner-image" /></Transition>
            <div class="home-banner-shade"></div>
            <div class="home-banner-copy">
              <h2>{{ heroTitle }}</h2>
              <p>{{ heroSubtitle }}</p>
              <button type="button" @click="goToHeroLink">{{ heroPrimaryButtonText }}<ChevronRight :size="15" aria-hidden="true" /></button>
            </div>
            <div v-if="bannerCount > 1" class="home-banner-dots">
              <button v-for="(_, index) in banners" :key="index" type="button" :aria-label="t('common.switchBanner', { n: index + 1 })" :aria-current="index === currentBannerIndex" @click="selectHeroBanner(index)"><span :class="{ active: index === currentBannerIndex }"></span></button>
            </div>
          </div>
        </section>
      </template>
    </ProductCatalog>

    <section v-if="latestSectionVisible && posts.length" class="home-news">
      <div class="home-news-head"><h2>{{ t('home.latest.title') }}</h2><div><router-link v-if="blogEnabled" to="/blog">{{ t('nav.blog') }} <ChevronRight :size="14" aria-hidden="true" /></router-link><router-link v-if="noticeEnabled" to="/notice">{{ t('nav.notice') }} <ChevronRight :size="14" aria-hidden="true" /></router-link></div></div>
      <div class="home-news-grid">
        <router-link v-for="post in posts" :key="post.id" :to="`/blog/${post.slug}`" class="home-news-card">
          <time>{{ formatDate(post.published_at) }}</time>
          <h3>{{ getLocalizedText(post.title) }}</h3>
          <p class="line-clamp-2">{{ getLocalizedText(post.summary) }}</p>
          <span>{{ t('blog.readMore') }} <ChevronRight :size="14" aria-hidden="true" /></span>
        </router-link>
      </div>
    </section>
    <AnnouncementModal v-if="activeAnnouncement" :announcement="activeAnnouncement" :visible="announcementVisible" @update:visible="announcementVisible = $event" />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ChevronRight } from 'lucide-vue-next'
import { postAPI } from '../api'
import { useLocalized } from '../composables/useProduct'
import { useBannerCarousel } from '../composables/useBannerCarousel'
import { usePageSeo } from '../composables/usePageSeo'
import { useAppStore } from '../stores/app'
import ProductCatalog from '../components/ProductCatalog.vue'
import AnnouncementModal from '../components/AnnouncementModal.vue'
import { useAnnouncement, type HomeAnnouncement } from '../composables/useAnnouncement'

const { t } = useI18n()
const { getLocalizedText } = useLocalized()
const appStore = useAppStore()
const route = useRoute()
const isListMode = computed(() => appStore.config?.template_mode === 'list')
const isStorefront = computed(() => route.name === 'home' && !isListMode.value)
const navBuiltin = computed(() => (appStore.config?.nav_config as { builtin?: Record<string, boolean> } | undefined)?.builtin)
const blogEnabled = computed(() => navBuiltin.value?.blog !== false)
const noticeEnabled = computed(() => navBuiltin.value?.notice !== false)
const latestSectionVisible = computed(() => blogEnabled.value || noticeEnabled.value)
const posts = ref<any[]>([])
const { shouldShow } = useAnnouncement()
const activeAnnouncement = ref<HomeAnnouncement | null>(null)
const announcementVisible = ref(false)
const { banners, bannerLoading, currentBannerIndex, bannerCount, showHeroSection, heroImage, heroTitle, heroSubtitle, heroPrimaryButtonText, loadBanners, selectHeroBanner, goToHeroLink, onBannerTouchStart, onBannerTouchEnd, stopHeroAutoPlay } = useBannerCarousel()
const seoCategoryName = ref('')
usePageSeo({ canonicalPath: () => route.path, title: () => route.name === 'category-products' ? seoCategoryName.value || t('nav.products') : route.name === 'products' ? t('nav.products') : undefined })
const formatDate = (value: string) => value ? new Date(value).toLocaleDateString(appStore.locale) : ''
const loadLatestPosts = async () => {
  if (!latestSectionVisible.value) return
  try {
    const params: Record<string, unknown> = { page: 1, page_size: 4 }
    if (blogEnabled.value && !noticeEnabled.value) params.type = 'blog'
    if (!blogEnabled.value && noticeEnabled.value) params.type = 'notice'
    posts.value = (await postAPI.list(params)).data.data || []
  } catch (error) { console.error('Failed to load posts:', error) }
}
onMounted(async () => {
  await appStore.loadConfig()
  await Promise.all([loadBanners(), loadLatestPosts()])
  const announcement = appStore.config?.announcement as HomeAnnouncement | undefined
  if (announcement && shouldShow(announcement)) { activeAnnouncement.value = announcement; announcementVisible.value = true }
})
onUnmounted(stopHeroAutoPlay)
</script>

<style scoped>
.home-page { padding-top: 48px; font-family: -apple-system, BlinkMacSystemFont, "SF Pro Text", "PingFang SC", "Microsoft YaHei", sans-serif; }
.home-promotion { width: min(1120px, calc(100% - 48px)); margin: 50px auto 0; }
.home-banner { position: relative; isolation: isolate; display: flex; align-items: center; min-height: 300px; overflow: hidden; border-radius: 20px; background: #111115; color: white; }
.home-banner-image { position: absolute; inset: 0; z-index: -2; width: 100%; height: 100%; object-fit: cover; }
.home-banner-shade { position: absolute; inset: 0; z-index: -1; background: linear-gradient(90deg,#000b,transparent); }
.home-banner-copy { max-width: 70%; padding: 42px; }
.home-banner-copy h2 { font-size: 32px; line-height: 1.2; font-weight: 600; letter-spacing: -.035em; }
.home-banner-copy p { color: #d2d2d7; font-size: 15px; margin-top: 14px; }
.home-banner-copy > button { display: inline-flex; align-items: center; font-size: 14px; gap: 2px; margin-top: 20px; color: #65b0ff; cursor: pointer; }
.home-banner-dots { position: absolute; bottom: 15px; right: 22px; display: flex; gap: 6px; }
.home-banner-dots button { padding: 10px 2px; cursor: pointer; }
.home-banner-dots span { display: block; width: 6px; height: 6px; background: #ffffff60; border-radius: 99px; }
.home-banner-dots span.active { background: white; width: 24px; }
.home-news { width: min(1120px,calc(100% - 48px)); margin: 0 auto; padding-bottom: 65px; }
.home-news-head { display: flex; align-items: baseline; justify-content: space-between; gap: 20px; margin-bottom: 25px; }
.home-news-head h2 { font-size: 32px; font-weight: 600; letter-spacing: -.04em; }
.home-news-head > div { display: flex; gap: 20px; }
.home-news-head a, .home-news-card > span { display: inline-flex; align-items: center; color: var(--ui-accent); font-size: 13px; gap: 2px; }
.home-news-grid { display: grid; grid-template-columns: repeat(4,minmax(0,1fr)); gap: 20px; }
.home-news-card { display: flex; flex-direction: column; background: var(--ui-bg-elevated); border-radius: 18px; padding: 24px; }
.home-news-card time { font-size: 11px; color: var(--ui-text-muted); }
.home-news-card h3 { font-size: 18px; font-weight: 600; line-height: 1.4; margin-top: 12px; }
.home-news-card p { margin-top: 10px; font-size: 13px; color: var(--ui-text-muted); }
.home-news-card > span { margin-top: auto; padding-top: 23px; }
.banner-fade-enter-active, .banner-fade-leave-active { transition: opacity 300ms ease; }
.banner-fade-enter-from, .banner-fade-leave-to { opacity: 0; }
@media (max-width: 800px) { .home-news-grid { grid-template-columns: repeat(2,minmax(0,1fr)); } }
@media (max-width: 600px) { .home-promotion,.home-news { width: calc(100% - 40px); } .home-promotion { margin-top: 30px; } .home-banner { min-height: 270px; } .home-banner-copy { padding: 28px; max-width: 100%; } .home-banner-copy h2 { font-size: 26px; } .home-news { padding-bottom: 45px; } .home-news-head h2 { font-size: 28px; } .home-news-grid { grid-template-columns: 1fr; gap: 14px; } }
@media (prefers-reduced-motion: reduce) { .banner-fade-enter-active, .banner-fade-leave-active { transition: none; } }
</style>
