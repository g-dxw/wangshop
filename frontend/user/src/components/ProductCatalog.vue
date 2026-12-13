<template>
  <div class="store-catalog" :class="{ 'store-catalog-home': storefront }">
    <section v-if="storefront" class="store-hero" :aria-label="heroTitle">
      <div class="store-hero-inner">
        <div class="store-hero-copy">
          <p class="store-hero-eyebrow">{{ t('storefront.heroEyebrow') }}</p>
          <h1>{{ heroTitle }}</h1>
          <p class="store-hero-subtitle">{{ t('storefront.heroSubtitle') }}</p>
          <template v-if="heroProduct">
            <p class="store-hero-price">{{ formatPrice(displayPrice(heroProduct), siteCurrency) }}<span>{{ getFulfillmentTypeLabel(heroProduct.fulfillment_type) }}</span></p>
            <div class="store-hero-actions">
              <button class="store-button" type="button" :disabled="isSoldOut(heroProduct)" @click="openQuickBuy(heroProduct)">{{ t('quickBuy.buyNow') }}</button>
              <router-link :to="`/products/${heroProduct.slug}`" class="store-text-link">{{ t('common.learnMore') }} <ChevronRight :size="15" aria-hidden="true" /></router-link>
            </div>
          </template>
          <a v-else href="#store-products" class="store-button">{{ t('nav.products') }}</a>
        </div>
        <img :src="heroArt" alt="" class="store-hero-art" fetchpriority="high" width="720" height="720" />
      </div>
    </section>

    <div ref="rootRef" class="store-category-section">
      <div class="store-width">
        <nav class="store-category-rail" :aria-label="t('products.categoryLabel')">
          <button type="button" class="store-category" :class="{ active: selectedCategory === null }" :aria-pressed="selectedCategory === null" @click="selectCategory(null)">
            <span class="store-category-tile"><LayoutGrid :size="32" :stroke-width="1.3" aria-hidden="true" /></span>
            <span>{{ t('products.allCategories') }}</span>
          </button>
          <button v-for="category in categoryGroups" :key="category.id" type="button" class="store-category" :class="{ active: activeGroup?.id === category.id }" :aria-pressed="activeGroup?.id === category.id" @click="selectCategory(category.id)">
            <span class="store-category-tile">
              <img v-if="categoryArtwork(category)" :src="categoryArtwork(category)" alt="" width="64" height="64" />
              <span v-else class="store-category-letter">{{ getLocalizedText(category.name).slice(0, 1) }}</span>
            </span>
            <span>{{ getLocalizedText(category.name) }}</span>
          </button>
        </nav>
        <div v-if="activeGroup?.children.length" class="store-subcategories">
          <button type="button" :class="{ active: selectedCategory === activeGroup.id }" @click="selectCategory(activeGroup.id)">{{ t('products.allCategories') }}</button>
          <button v-for="child in activeGroup.children" :key="child.id" type="button" :class="{ active: selectedCategory === child.id }" @click="selectCategory(child.id)">{{ getLocalizedText(child.name) }}</button>
        </div>
        <form class="store-search" role="search" @submit.prevent="submitSearch">
          <Search :size="18" aria-hidden="true" />
          <input v-model="searchQuery" type="search" :placeholder="t('products.searchPlaceholder')" :aria-label="t('products.searchPlaceholder')" />
          <button v-if="searchQuery" type="button" :aria-label="t('products.clearFilters')" @click="clearSearch"><X :size="17" aria-hidden="true" /></button>
          <button v-else type="submit" :aria-label="t('products.searchPlaceholder')"><ArrowRight :size="18" aria-hidden="true" /></button>
        </form>
      </div>
    </div>

    <slot name="promotion" />

    <section v-if="storefront && !loading && !isFiltered && products.length" class="store-latest" :aria-labelledby="latestHeadingId">
      <div class="store-width store-section-head">
        <h2 :id="latestHeadingId">{{ t('storefront.latestTitle') }}<span>{{ t('storefront.latestSubtitle') }}</span></h2>
        <div class="store-carousel-controls">
          <button type="button" :aria-label="t('storefront.previousProducts')" @click="scrollLatest(-1)"><ChevronLeft :size="18" aria-hidden="true" /></button>
          <button type="button" :aria-label="t('storefront.nextProducts')" @click="scrollLatest(1)"><ChevronRight :size="18" aria-hidden="true" /></button>
        </div>
      </div>
      <div ref="latestTrack" class="store-latest-track" tabindex="0" :aria-label="t('storefront.latestTitle')">
        <router-link v-for="(product, index) in latestProducts" :key="product.id" :to="`/products/${product.slug}`" class="store-latest-card" :class="{ 'store-latest-featured': index === 0 }">
          <span class="store-latest-category">{{ getLocalizedText(product.category?.name) }}</span>
          <h3>{{ getLocalizedText(product.title) }}</h3>
          <span class="store-latest-price">{{ formatPrice(displayPrice(product), siteCurrency) }}</span>
          <img :src="productArtwork(product) || getFirstImageUrl(product.images)" alt="" loading="lazy" decoding="async" width="240" height="240" />
          <span class="store-latest-more">{{ t('common.learnMore') }} <ChevronRight :size="14" aria-hidden="true" /></span>
        </router-link>
      </div>
    </section>

    <div id="store-products" class="store-products store-width" :class="{ 'store-products-filtered': isFiltered || !storefront }">
      <div v-if="loading" class="store-plan-grid" role="status" :aria-label="t('common.loading')">
        <div v-for="i in 4" :key="i" class="store-card-skeleton theme-skeleton"></div>
      </div>
      <template v-else-if="groups.length">
        <section v-for="group in sortedGroups" :key="group.categoryId ?? 'uncategorized'" class="store-product-section" :aria-labelledby="`store-group-${group.categoryId ?? 'all'}`">
          <div class="store-section-head">
            <h2 :id="`store-group-${group.categoryId ?? 'all'}`">{{ group.categoryName }}<span>{{ groupSubtitle(group) }}</span></h2>
            <button v-if="group.categoryId && selectedCategory !== group.categoryId" type="button" class="store-text-link" @click="selectCategory(group.categoryId)">{{ t('home.featured.viewAll') }}<ChevronRight :size="15" aria-hidden="true" /></button>
          </div>
          <template v-if="isList">
            <div class="store-price-list">
              <div class="hidden items-center gap-x-4 px-3 pb-2 text-xs text-muted-foreground" :class="rowColsClass" aria-hidden="true">
                <span>{{ t('bottomNav.products') }}</span><span>{{ t('productDetail.fulfillmentLabel') }}</span><span>{{ t('quickBuy.stock') }}</span><span class="text-right">{{ t('products.price') }}</span><span></span>
              </div>
              <ProductCard v-for="product in group.products" :key="product.id" :product="product" row @click="goToProduct" @quick-buy="openQuickBuy" />
            </div>
          </template>
          <div v-else class="store-plan-grid">
            <ProductCard v-for="product in sortedProducts(group.products)" :key="product.id" :product="product" showcase :show-specs-and-fulfillment="!storefront" :showcase-artwork="productArtwork(product)" @click="goToProduct" @quick-buy="openQuickBuy" />
          </div>
        </section>
        <PaginationNav :current-page="currentPage" :total-pages="totalPages" :loading="loading" compact :scroll-top="false" @change-page="changePage" />
      </template>
      <EmptyState v-else size="lg" :icon="isFiltered ? 'search' : 'package'" :title="isFiltered ? t('products.emptyFiltered') : t('products.empty')">
        <template v-if="isFiltered" #action><Button variant="secondary" @click="clearSearch(); selectCategory(null)">{{ t('products.clearFilters') }}</Button></template>
      </EmptyState>
    </div>

    <section v-if="storefront" class="store-help store-width">
      <h2>{{ t('storefront.helpTitle') }}<span>{{ t('storefront.helpSubtitle') }}</span></h2>
      <div class="store-help-grid">
        <router-link to="/products" class="store-help-card"><Layers :size="29" :stroke-width="1.5" aria-hidden="true" /><h3>{{ t('storefront.chooseTitle') }}</h3><p>{{ t('storefront.chooseDescription') }}</p><span class="store-text-link">{{ t('nav.products') }} <ChevronRight :size="15" aria-hidden="true" /></span></router-link>
        <router-link :to="isAuthenticated ? '/me/orders' : '/guest/orders'" class="store-help-card"><PackageCheck :size="29" :stroke-width="1.5" aria-hidden="true" /><h3>{{ t('storefront.orderTitle') }}</h3><p>{{ t('storefront.orderDescription') }}</p><span class="store-text-link">{{ t('storefront.viewOrders') }} <ChevronRight :size="15" aria-hidden="true" /></span></router-link>
        <router-link to="/cart" class="store-help-card"><ShoppingBag :size="29" :stroke-width="1.5" aria-hidden="true" /><h3>{{ t('storefront.cartTitle') }}</h3><p>{{ t('storefront.cartDescription') }}</p><span class="store-text-link">{{ t('cart.title') }} <ChevronRight :size="15" aria-hidden="true" /></span></router-link>
      </div>
    </section>

    <ProductQuickBuy v-if="quickBuyProduct" :product="quickBuyProduct" :visible="quickBuyVisible" @update:visible="quickBuyVisible = $event" />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, useId, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ArrowRight, ChevronLeft, ChevronRight, Layers, LayoutGrid, PackageCheck, Search, ShoppingBag, X } from 'lucide-vue-next'
import { getFirstImageUrl } from '../utils/image'
import { categoryArtwork, productArtwork } from '../utils/storefrontArtwork'
import heroArt from '../assets/storefront/hero-gemini-star.webp'
import { useLocalized, useProductLabels } from '../composables/useProduct'
import { useProductList } from '../composables/useProductList'
import { useProductListGroups, type ProductGroup } from '../composables/useProductListGroups'
import { useUserAuthStore } from '../stores/userAuth'
import ProductCard, { rowColsClass } from './ProductCard.vue'
import ProductQuickBuy from './ProductQuickBuy.vue'
import PaginationNav from './PaginationNav.vue'
import EmptyState from './EmptyState.vue'
import { Button } from '@/components/ui/button'

const props = withDefaults(defineProps<{ homeRouteName?: string; layout?: 'grid' | 'list'; storefront?: boolean }>(), { homeRouteName: 'home', layout: 'grid', storefront: false })
const emit = defineEmits<{ categoryName: [name: string] }>()
const router = useRouter()
const { t } = useI18n()
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const { getFulfillmentTypeLabel, isSoldOut, getCardExclusivePrice, hasPromotionPrice, getPromotionPriceAmount } = useProductLabels()
const auth = useUserAuthStore()
const isAuthenticated = computed(() => auth.isAuthenticated)
const rootRef = ref<HTMLElement | null>(null)
const latestTrack = ref<HTMLElement | null>(null)
const latestHeadingId = useId()
const { loading, products, selectedCategory, searchQuery, currentPage, totalPages, categoryGroups, categoryMap, selectCategory, changePage, clearSearch, onSearch, initialize, cleanup } = useProductList({
  pageSize: 24,
  homeRouteName: props.homeRouteName,
  getScrollTop: () => Math.max(0, (rootRef.value?.getBoundingClientRect().top ?? 0) + window.scrollY - 48),
})
const groups = useProductListGroups(products, categoryMap)
const isList = computed(() => props.layout === 'list')
const isFiltered = computed(() => Boolean(searchQuery.value.trim() || selectedCategory.value || currentPage.value > 1))
const activeGroup = computed(() => categoryGroups.value.find(group => group.id === selectedCategory.value || group.children.some(child => child.id === selectedCategory.value)))
const selectedName = computed(() => {
  const category = selectedCategory.value ? categoryMap.value.get(selectedCategory.value) : undefined
  return category ? getLocalizedText(category.name) : ''
})
watch(selectedName, name => emit('categoryName', name), { immediate: true })
const categoryOrder = (group: ProductGroup) => {
  const slug = group.categoryId ? categoryMap.value.get(group.categoryId)?.slug ?? '' : ''
  return ({ chatgpt: 0, gemini: 1, grok: 2 } as Record<string, number>)[slug] ?? 3
}
const sortedGroups = computed(() => [...groups.value].sort((a, b) => categoryOrder(a) - categoryOrder(b)))
const sortedProducts = (items: any[]) => [...items].sort((a, b) => Number(a.price_amount) - Number(b.price_amount))
const groupSubtitle = (group: ProductGroup) => {
  const slug = group.categoryId ? categoryMap.value.get(group.categoryId)?.slug ?? '' : ''
  const key = ({ chatgpt: 'gptSubtitle', gemini: 'geminiSubtitle', grok: 'grokSubtitle' } as Record<string, string>)[slug]
  return t(`storefront.${key || 'plansSubtitle'}`)
}
const displayPrice = (product: any) => getCardExclusivePrice(product) ?? (hasPromotionPrice(product) ? getPromotionPriceAmount(product) : product.price_amount)
// The hero follows the actual catalog; never advertise a plan that is absent from this store.
const featuredHero = ref<any>(null)
watch(products, (items) => {
  const featured = items.find(product => product.slug === 'gemini-ai-pro-monthly') ?? items.find(product => product.category?.slug === 'gemini')
  if (featured) featuredHero.value = featured
})
const heroProduct = computed(() => featuredHero.value)
const heroTitle = computed(() => heroProduct.value ? getLocalizedText(heroProduct.value.title).split(/(?:充值|儲值|Recharge)/i)[0]?.trim() : t('common.siteName'))
const latestProducts = computed(() => [...products.value].sort((a, b) => Number(b.id) - Number(a.id)).slice(0, 7))
const scrollLatest = (direction: number) => {
  const track = latestTrack.value
  if (!track) return
  track.scrollBy({ left: direction * Math.min(track.clientWidth * 0.8, 700), behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth' })
}
const submitSearch = async () => {
  onSearch()
  await nextTick()
  document.getElementById('store-products')?.scrollIntoView({ behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth', block: 'start' })
}
const quickBuyProduct = ref<any>(null)
const quickBuyVisible = ref(false)
const openQuickBuy = (product: any) => { quickBuyProduct.value = product; quickBuyVisible.value = true }
const goToProduct = (slug: string) => router.push(`/products/${slug}`)
onMounted(initialize)
onUnmounted(cleanup)
</script>

<style scoped>
.store-catalog { font-family: -apple-system, BlinkMacSystemFont, "SF Pro Text", "PingFang SC", "Microsoft YaHei", sans-serif; background: var(--ui-bg-page); color: var(--ui-text-primary); }
.store-width { width: min(1120px, calc(100% - 48px)); margin-inline: auto; }
.store-hero { overflow: hidden; background: #000; color: #f5f5f7; }
.store-hero-inner { width: min(1020px, calc(100% - 48px)); min-height: 517px; margin: auto; display: grid; grid-template-columns: 1fr 1fr; align-items: center; gap: 56px; }
.store-hero-copy { padding: 30px 0 40px; }
.store-hero-eyebrow { color: #b5b5bd; font-size: 13px; letter-spacing: .07em; margin-bottom: 19px; }
.store-hero h1 { font-size: clamp(56px, 5.7vw, 84px); font-weight: 600; line-height: .99; letter-spacing: -.055em; text-wrap: balance; max-width: 460px; }
.store-hero-subtitle { font-size: 21px; font-weight: 500; margin-top: 24px; color: #d2d2d7; letter-spacing: -.02em; }
.store-hero-price { margin-top: 23px; font-size: 19px; font-weight: 500; }
.store-hero-price span { margin-left: 12px; font-size: 12px; font-weight: 400; color: #9e9ea5; }
.store-hero-actions { display: flex; align-items: center; gap: 23px; margin-top: 23px; }
.store-button { display: inline-flex; min-height: 40px; align-items: center; justify-content: center; border-radius: 999px; background: #0071e3; padding: 10px 22px; color: white; font-size: 14px; line-height: 20px; cursor: pointer; transition: background .2s; }
.store-button:hover { background: #0077ed; }
.store-button:disabled { opacity: .45; cursor: not-allowed; }
.store-text-link { display: inline-flex; align-items: center; gap: 2px; color: var(--ui-accent); font-size: 14px; white-space: nowrap; cursor: pointer; }
.store-text-link:hover { text-decoration: underline; }
.store-hero .store-text-link { color: #2997ff; }
.store-hero-art { width: 440px; max-width: 100%; justify-self: center; filter: drop-shadow(0 18px 50px #6c55d52b); }
.store-category-section { background: var(--ui-bg-elevated); padding: 26px 0 24px; scroll-margin-top: 48px; }
.store-category-rail { display: flex; justify-content: center; gap: 28px; overflow-x: auto; scrollbar-width: none; margin-top: -8px; padding: 8px 2px 15px; }
.store-category-rail::-webkit-scrollbar { display: none; }
.store-category { display: flex; min-width: 82px; flex-shrink: 0; flex-direction: column; align-items: center; gap: 9px; color: var(--ui-text-secondary); font-size: 12px; cursor: pointer; }
.store-category-tile { display: grid; width: 65px; height: 65px; place-items: center; border-radius: 16px; background: var(--ui-bg-page); transition: transform .2s, box-shadow .2s; }
.store-category-tile img { width: 53px; height: 53px; object-fit: contain; }
.store-category-letter { font-size: 24px; font-weight: 600; }
.store-category:hover .store-category-tile { transform: translateY(-3px); }
.store-category.active { color: var(--ui-accent); }
.store-category.active .store-category-tile { box-shadow: 0 0 0 1.5px var(--ui-accent); }
.store-subcategories { display: flex; justify-content: center; flex-wrap: wrap; gap: 10px; padding-bottom: 16px; font-size: 12px; }
.store-subcategories button { padding: 5px 12px; border-radius: 20px; cursor: pointer; background: var(--ui-bg-page); }
.store-subcategories button.active { color: var(--ui-accent); }
.store-search { margin: 5px auto 0; max-width: 560px; height: 44px; display: flex; align-items: center; padding: 0 14px; gap: 10px; border-radius: 12px; background: var(--ui-bg-page); color: var(--ui-text-muted); }
.store-search:focus-within { outline: 3px solid var(--ui-accent-soft); }
.store-search input { width: 100%; min-width: 0; border: 0; background: transparent; outline: none; color: var(--ui-text-primary); font-size: 14px; }
.store-search input::-webkit-search-cancel-button { display: none; }
.store-search button { display: grid; place-items: center; min-width: 26px; height: 30px; cursor: pointer; }
.store-section-head { display: flex; align-items: baseline; justify-content: space-between; gap: 24px; margin-bottom: 28px; }
.store-section-head h2, .store-help h2 { font-size: 36px; font-weight: 600; line-height: 1.2; letter-spacing: -.045em; text-wrap: balance; }
.store-section-head h2 span, .store-help h2 span { color: var(--ui-text-muted); margin-left: 10px; }
.store-latest { padding: 64px 0 20px; }
.store-carousel-controls { display: flex; gap: 8px; }
.store-carousel-controls button { display: grid; place-items: center; width: 30px; height: 30px; border-radius: 50%; background: var(--ui-bg-muted); color: var(--ui-text-secondary); cursor: pointer; }
.store-latest-track { display: flex; gap: 20px; overflow-x: auto; scroll-snap-type: x mandatory; scroll-padding-inline: max(24px, calc((100vw - 1120px) / 2)); padding: 2px max(24px, calc((100vw - 1120px) / 2)) 22px; scrollbar-width: none; }
.store-latest-track::-webkit-scrollbar { display: none; }
.store-latest-card { position: relative; display: flex; flex: 0 0 280px; flex-direction: column; min-height: 380px; border-radius: 18px; overflow: hidden; background: var(--ui-bg-elevated); padding: 26px; scroll-snap-align: start; transition: transform .25s; }
.store-latest-card:hover { transform: translateY(-3px); }
.store-latest-category { font-size: 11px; color: var(--ui-text-muted); letter-spacing: .03em; }
.store-latest-card h3 { margin-top: 9px; font-size: 23px; line-height: 1.22; font-weight: 600; letter-spacing: -.035em; max-width: 100%; }
.store-latest-price { margin-top: 9px; font-size: 13px; color: var(--ui-text-secondary); }
.store-latest-card img { width: 170px; height: 170px; object-fit: contain; align-self: center; margin: auto; }
.store-latest-more { display: flex; align-items: center; gap: 2px; color: var(--ui-accent); font-size: 12px; margin-top: 8px; }
.store-latest-featured { flex-basis: 380px; background: #111115; color: #f5f5f7; }
.store-latest-featured .store-latest-category, .store-latest-featured .store-latest-price { color: #aaaab1; }
.store-latest-featured .store-latest-more { color: #2997ff; }
.store-latest-featured img { width: 210px; height: 210px; }
.store-products { padding-top: 36px; scroll-margin-top: 76px; }
.store-products-filtered { padding-top: 48px; }
.store-product-section { padding-bottom: 72px; }
.store-plan-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 20px; }
.store-card-skeleton { min-height: 600px; border-radius: 18px; }
.store-price-list { display: flex; flex-direction: column; gap: 8px; border-radius: 18px; padding: 16px; background: var(--ui-bg-elevated); }
.store-help { padding-top: 8px; padding-bottom: 80px; }
.store-help-grid { display: grid; grid-template-columns: repeat(3,minmax(0,1fr)); gap: 20px; margin-top: 28px; }
.store-help-card { display: flex; flex-direction: column; min-height: 270px; padding: 30px; border-radius: 18px; background: var(--ui-bg-elevated); }
.store-help-card h3 { font-size: 23px; line-height: 1.3; font-weight: 600; letter-spacing: -.03em; margin-top: 17px; }
.store-help-card p { font-size: 14px; line-height: 1.65; color: var(--ui-text-muted); margin-top: 10px; margin-bottom: 20px; }
.store-help-card .store-text-link { margin-top: auto; font-size: 13px; }
.store-catalog :is(button, a, input):focus-visible { outline: 3px solid #2997ff; outline-offset: 4px; }
@media (max-width: 1050px) { .store-hero-inner { gap: 24px; } .store-plan-grid { grid-template-columns: repeat(2,minmax(0,1fr)); } .store-section-head h2, .store-help h2 { font-size: 31px; } }
@media (max-width: 600px) {
  .store-width { width: calc(100% - 40px); }
  .store-hero-inner { width: calc(100% - 40px); min-height: 580px; grid-template-columns: 1fr; gap: 0; text-align: center; padding-top: 35px; }
  .store-hero-copy { padding: 0; }
  .store-hero-eyebrow { font-size: 11px; margin-bottom: 16px; }
  .store-hero h1 { font-size: 49px; line-height: 1.02; max-width: 340px; margin: auto; }
  .store-hero-subtitle { font-size: 17px; margin-top: 18px; }
  .store-hero-price { font-size: 15px; margin-top: 14px; }
  .store-hero-price span { font-size: 11px; }
  .store-hero-actions { justify-content: center; margin-top: 19px; gap: 22px; }
  .store-button { min-height: 37px; padding: 8px 19px; font-size: 13px; }
  .store-hero-art { width: 285px; margin-top: -5px; }
  .store-category-section { padding-top: 22px; padding-bottom: 23px; }
  .store-category-rail { justify-content: flex-start; gap: 13px; margin-inline: -20px; padding-inline: 20px; }
  .store-category { min-width: 70px; font-size: 11px; }
  .store-category-tile { width: 58px; height: 58px; border-radius: 14px; }
  .store-category-tile img { width: 48px; height: 48px; }
  .store-search { margin-top: 7px; }
  .store-section-head { align-items: flex-start; gap: 12px; margin-bottom: 22px; }
  .store-section-head h2, .store-help h2 { font-size: 28px; line-height: 1.25; }
  .store-section-head h2 span, .store-help h2 span { margin-left: 0; display: block; }
  .store-product-section > .store-section-head { flex-direction: column; gap: 10px; }
  .store-product-section > .store-section-head h2 { width: 100%; }
  .store-section-head > .store-text-link { font-size: 12px; margin-top: 0; }
  .store-latest { padding-top: 42px; padding-bottom: 8px; }
  .store-carousel-controls { padding-top: 4px; }
  .store-latest-track { gap: 14px; padding-inline: 20px; scroll-padding-inline: 20px; }
  .store-latest-card { flex-basis: 260px; min-height: 360px; padding: 24px; }
  .store-latest-featured { flex-basis: 300px; }
  .store-products, .store-products-filtered { padding-top: 34px; }
  .store-product-section { padding-bottom: 46px; }
  .store-plan-grid { grid-template-columns: minmax(0,1fr); gap: 16px; }
  .store-help { padding-top: 4px; padding-bottom: 50px; }
  .store-help-grid { grid-template-columns: 1fr; gap: 14px; margin-top: 22px; }
  .store-help-card { min-height: 230px; padding: 26px; }
}
@media (prefers-reduced-motion: reduce) { *, *::before, *::after { scroll-behavior: auto !important; transition: none !important; } }
</style>
