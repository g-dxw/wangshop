<template>
  <!-- row：列表模式的表格行。列宽与 ProductCatalog 里的表头保持一致（见 rowColsClass） -->
  <article
    v-if="row"
    class="prow group relative cursor-pointer items-center gap-x-4 rounded-2xl bg-secondary/60 p-2 md:pr-3 focus-visible:outline-2 focus-visible:outline-primary max-md:flex max-md:gap-3 md:px-3"
    :class="[rowColsClass, soldOut && 'opacity-55']"
    :style="{ '--h': hue }"
    role="link"
    tabindex="0"
    @click="$emit('click', product.slug)"
    @keydown.enter="$emit('click', product.slug)"
  >
    <div class="flex min-w-0 items-center gap-3 max-md:flex-1">
      <div
        class="relative grid h-14 w-14 shrink-0 place-items-center overflow-hidden rounded-xl md:h-16 md:w-16"
        :class="[hasImage ? 'bg-muted' : 'bg-[hsl(var(--h)_62%_94%)] dark:bg-[hsl(var(--h)_32%_17%)]', soldOut && 'grayscale']"
      >
        <img v-if="hasImage" :src="displayImageSrc" :alt="title" loading="lazy" decoding="async" class="absolute inset-0 h-full w-full object-cover" @error="handleImageError" />
        <span v-else aria-hidden="true" class="text-xl font-extrabold text-[hsl(var(--h)_55%_38%)] dark:text-[hsl(var(--h)_55%_76%)]">{{ monogram }}</span>
      </div>
      <div class="min-w-0">
        <h3 class="flex items-center gap-2 text-sm font-semibold leading-snug md:text-[15px]">
          <span class="line-clamp-2 md:line-clamp-1">{{ title }}</span>
          <span v-if="flag" class="pcard-flag shrink-0 max-md:hidden" :class="flag.class">{{ flag.label }}</span>
        </h3>
        <!-- 小屏没有独立的列，交付方式和库存并到标题下面 -->
        <p v-if="description" class="mt-0.5 truncate text-[13px] text-muted-foreground max-md:hidden">{{ description }}</p>
        <p class="mt-1 flex items-center gap-1.5 truncate text-xs text-muted-foreground empty:hidden">
          <span class="inline-flex min-w-0 items-center gap-1 overflow-hidden whitespace-nowrap md:hidden">
            <Zap v-if="product.fulfillment_type === 'auto'" class="h-3 w-3 shrink-0 fill-current text-warm" aria-hidden="true" />
            {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
          </span>
          <span class="shrink-0 md:hidden" :class="stock.text">{{ getStockStatusLabel(product) }}</span>
          <span v-for="(tag, tagIndex) in (product.tags ?? []).slice(0, maxTags)" :key="tagIndex" class="truncate rounded bg-card px-1.5 leading-5 max-md:hidden">
            {{ tag }}
          </span>
        </p>
      </div>
    </div>

    <span class="max-md:hidden">
      <span
        class="inline-flex h-6 items-center gap-1 rounded-full bg-card px-2.5 text-xs font-medium text-foreground"
      >
        <Zap v-if="product.fulfillment_type === 'auto'" class="h-3 w-3 shrink-0 fill-current text-warm" aria-hidden="true" />
        {{ getFulfillmentTypeLabel(product.fulfillment_type) }}
      </span>
    </span>

    <span class="flex min-w-0 items-center gap-1.5 text-[13px] max-md:hidden" :class="stock.text">
      <span class="h-1.5 w-1.5 shrink-0 rounded-full" :class="stock.dot" aria-hidden="true"></span>
      <span class="truncate">{{ getStockStatusLabel(product) }}</span>
    </span>

    <div class="flex shrink-0 flex-col items-end tabular-nums">
      <span v-if="price.discounted" class="theme-price-original text-[11px] leading-tight"
        :aria-label="t('products.originalPriceAria', { price: formatPrice(product.price_amount, siteCurrency) })">
        {{ formatPrice(product.price_amount, siteCurrency) }}
      </span>
      <span class="flex items-baseline gap-1 whitespace-nowrap" :class="price.class" :aria-label="price.aria">
        <b class="text-[19px] font-bold leading-tight tracking-tight">{{ formatPrice(price.amount, '') }}</b>
        <span v-if="siteCurrency" class="text-[11px] font-semibold text-muted-foreground">{{ siteCurrency }}</span>
      </span>
    </div>

    <button
      type="button"
      class="prow-buy inline-flex h-9 shrink-0 items-center justify-center gap-1.5 rounded-full bg-foreground text-[13px] font-semibold text-background disabled:pointer-events-none disabled:bg-secondary disabled:text-muted-foreground max-md:w-9"
      :aria-label="t('products.quickBuyAria')"
      :disabled="soldOut"
      @click.stop="$emit('quickBuy', product)"
      @keydown.enter.stop
    >
      <ShoppingCart v-if="!soldOut" class="h-4 w-4 md:h-3.5 md:w-3.5" />
      <span class="max-md:hidden">{{ soldOut ? t('quickBuy.soldOut') : t('products.quickBuy') }}</span>
    </button>
  </article>

  <article
    v-else-if="showcase"
    class="showcase-card relative flex h-full min-w-0 cursor-pointer flex-col"
    :class="{ 'showcase-card-sold-out': soldOut }"
    :style="{ '--h': hue }"
    role="link"
    tabindex="0"
    :aria-label="title"
    @click="$emit('click', product.slug)"
    @keydown.enter.self.prevent="$emit('click', product.slug)"
  >
    <span v-if="flag" class="pcard-flag showcase-flag" :class="flag.class">{{ flag.label }}</span>

    <div class="showcase-art" :class="{ 'showcase-art-cover': !hasShowcaseArtwork }">
      <img
        v-if="hasShowcaseArtwork"
        :src="showcaseArtwork"
        :alt="title"
        width="132"
        height="132"
        loading="lazy"
        decoding="async"
        class="showcase-illustration"
        @error="artworkErrored = true"
      />
      <img
        v-else-if="hasImage"
        :src="displayImageSrc"
        :alt="title"
        loading="lazy"
        decoding="async"
        class="absolute inset-0 h-full w-full object-cover"
        @error="handleImageError"
      />
      <span v-else class="showcase-monogram" aria-hidden="true">{{ monogram }}</span>
    </div>

    <p v-if="categoryName" class="showcase-category">{{ categoryName }}</p>
    <h3 class="showcase-title line-clamp-2">{{ title }}</h3>
    <p v-if="description" class="showcase-description line-clamp-2">{{ description }}</p>

    <div class="showcase-price tabular-nums">
      <span class="flex flex-wrap items-baseline gap-x-2" :class="price.class" :aria-label="price.aria">
        <b>{{ formatPrice(price.amount, '') }}</b>
        <span v-if="siteCurrency" class="showcase-currency">{{ siteCurrency }}</span>
      </span>
      <span
        v-if="price.discounted"
        class="theme-price-original text-xs"
        :aria-label="t('products.originalPriceAria', { price: formatPrice(product.price_amount, siteCurrency) })"
      >
        {{ formatPrice(product.price_amount, siteCurrency) }}
      </span>
    </div>

    <div class="showcase-divider" aria-hidden="true"></div>

    <ul class="showcase-facts">
      <li v-if="showcaseTags.length">
        <Tag class="showcase-fact-icon" aria-hidden="true" />
        <span class="line-clamp-2">{{ showcaseTags.join(' · ') }}</span>
      </li>
      <li v-if="showSpecsAndFulfillment && showcaseSpecs.length">
        <Layers3 class="showcase-fact-icon" aria-hidden="true" />
        <span class="line-clamp-2">{{ showcaseSpecs.join(' / ') }}</span>
      </li>
      <li v-if="showSpecsAndFulfillment">
        <component :is="product.fulfillment_type === 'auto' ? Zap : PackageCheck" class="showcase-fact-icon" aria-hidden="true" />
        <span>{{ getFulfillmentTypeLabel(product.fulfillment_type) }}</span>
      </li>
      <li :class="stock.text">
        <span class="showcase-stock-dot" :class="stock.dot" aria-hidden="true"></span>
        <span>{{ getStockStatusLabel(product) }}</span>
      </li>
    </ul>

    <div class="showcase-actions mt-auto">
      <button
        type="button"
        class="showcase-buy"
        :disabled="soldOut"
        @click.stop="$emit('quickBuy', product)"
        @keydown.enter.stop
      >
        {{ soldOut ? t('quickBuy.soldOut') : t('quickBuy.buyNow') }}
        <ArrowRight v-if="!soldOut" class="h-4 w-4" aria-hidden="true" />
      </button>
      <a
        :href="`/products/${encodeURIComponent(product.slug)}`"
        class="showcase-details"
        @click="handleShowcaseDetailsClick"
        @keydown.enter.stop
      >
        {{ t('products.viewDetails') }}
        <ChevronRight class="h-3.5 w-3.5" aria-hidden="true" />
      </a>
    </div>
  </article>

  <!-- 封面铺满卡片图片区；lead 为分类首位的大卡 -->
  <article
    v-else
    class="pcard theme-float group relative flex h-full cursor-pointer flex-col rounded-[22px] bg-card p-1.5 text-card-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
    :class="[lead && 'col-span-2 max-md:flex-row md:row-span-2 md:p-2', soldOut && 'opacity-60']"
    :style="{ '--h': hue }"
    role="link"
    tabindex="0"
    @click="$emit('click', product.slug)"
    @keydown.enter="$emit('click', product.slug)"
  >
    <div
      class="relative grid shrink-0 place-items-center overflow-hidden rounded-2xl"
      :class="[
        lead ? 'max-md:aspect-square max-md:w-[42%] md:min-h-32 md:flex-1' : 'aspect-[16/10]',
        hasImage ? 'bg-muted' : 'bg-[hsl(var(--h)_62%_94%)] dark:bg-[hsl(var(--h)_32%_17%)]',
        soldOut && 'grayscale',
      ]"
    >
      <!-- 绝对定位：不让图片的原始尺寸撑高卡片 -->
      <img v-if="hasImage" :src="displayImageSrc" :alt="title" loading="lazy" decoding="async"
        class="absolute inset-0 h-full w-full object-cover"
        @error="handleImageError" />
      <span v-else role="img" :aria-label="title"
        class="font-extrabold tracking-tighter text-[hsl(var(--h)_55%_38%)] dark:text-[hsl(var(--h)_55%_76%)]"
        :class="lead ? 'text-6xl md:text-8xl' : 'text-[44px]'">
        {{ monogram }}
      </span>

      <span v-if="flag" class="pcard-flag absolute left-2 top-2" :class="flag.class">{{ flag.label }}</span>
    </div>

    <div class="flex min-w-0 flex-1 flex-col px-2.5 pb-2 pt-3" :class="lead && 'md:flex-none md:px-3.5 md:pb-3 md:pt-4'">
      <h3 class="line-clamp-2 text-sm font-semibold leading-snug" :class="lead && 'max-md:text-base md:line-clamp-1 md:text-xl md:tracking-tight'">
        {{ title }}
      </h3>
      <p v-if="lead && description" class="mt-1 hidden truncate text-[13px] text-muted-foreground md:block">
        {{ description }}
      </p>
      <div class="mt-1 flex flex-wrap items-center justify-between gap-x-2 text-xs text-muted-foreground">
        <span class="inline-flex min-w-0 items-center gap-1">
          <Zap v-if="product.fulfillment_type === 'auto'" class="h-3 w-3 shrink-0 fill-current text-warm" aria-hidden="true" />
          <span class="shrink-0">{{ getFulfillmentTypeLabel(product.fulfillment_type) }}</span>
          <span v-for="(tag, tagIndex) in (product.tags ?? []).slice(0, maxTags)" :key="tagIndex"
            class="min-w-0 truncate rounded bg-secondary px-1.5 leading-5">
            {{ tag }}
          </span>
        </span>
        <span v-if="product.stock_status === 'low_stock'" class="shrink-0 font-medium text-warning">
          {{ getStockStatusLabel(product) }}
        </span>
      </div>

      <div class="mt-auto flex items-end justify-between gap-2 pt-3">
        <div class="flex min-w-0 flex-col tabular-nums">
          <span v-if="price.discounted" class="theme-price-original truncate text-[11px] leading-tight"
            :aria-label="t('products.originalPriceAria', { price: formatPrice(product.price_amount, siteCurrency) })">
            {{ formatPrice(product.price_amount, siteCurrency) }}
          </span>
          <span class="flex items-baseline gap-1 whitespace-nowrap" :class="price.class" :aria-label="price.aria">
            <b class="text-[19px] font-bold leading-tight tracking-tight" :class="lead && 'md:text-[28px]'">{{ formatPrice(price.amount, '') }}</b>
            <span v-if="siteCurrency" class="text-[11px] font-semibold text-muted-foreground" :class="lead && 'md:text-[13px]'">{{ siteCurrency }}</span>
          </span>
        </div>
        <button
          v-if="lead"
          type="button"
          class="h-8 shrink-0 whitespace-nowrap rounded-full bg-foreground px-3 text-[13px] font-semibold text-background transition-opacity hover:opacity-85 disabled:opacity-40 md:h-10 md:px-5 md:text-sm"
          :disabled="soldOut"
          @click.stop="$emit('quickBuy', product)"
          @keydown.enter.stop
        >
          {{ t('quickBuy.buyNow') }}
        </button>
        <button
          v-else
          type="button"
          class="pcard-cart grid h-[34px] w-[34px] shrink-0 place-items-center rounded-full bg-secondary text-foreground transition-colors hover:bg-foreground hover:text-background disabled:pointer-events-none"
          :aria-label="t('products.quickBuyAria')"
          :disabled="soldOut"
          @click.stop="$emit('quickBuy', product)"
          @keydown.enter.stop
        >
          <ShoppingCart class="h-4 w-4" />
        </button>
      </div>
    </div>
  </article>
</template>

<script lang="ts">
/** 列表模式的列：商品 | 交付方式 | 库存 | 价格 | 购买。表头和每一行共用，才能对齐 */
export const rowColsClass = 'md:grid md:grid-cols-[minmax(0,1fr)_6.5rem_8.5rem_8rem_5.25rem]'
</script>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { computed, ref, watch } from 'vue'
import { ArrowRight, ChevronRight, Layers3, PackageCheck, ShoppingCart, Tag, Zap } from 'lucide-vue-next'
import { getFirstImageUrl, getImageUrl, placeholderHue } from '../utils/image'
import { formatSkuSpecValues } from '../utils/sku'
import { useLocalized, useProductLabels } from '../composables/useProduct'

const props = withDefaults(defineProps<{
  product: any
  maxTags?: number
  /** 分类首位的大卡：占 2 列 2 行，带描述和购买按钮 */
  lead?: boolean
  /** 列表模式的表格行，需放在使用 rowColsClass 表头的容器里 */
  row?: boolean
  /** 首页的方案式商品展示卡，不影响列表和原有商品网格 */
  showcase?: boolean
  showSpecsAndFulfillment?: boolean
  /** 独立商品插画；未提供或加载失败时继续使用铺满的原商品封面 */
  showcaseArtwork?: string
}>(), {
  maxTags: 2,
  lead: false,
  row: false,
  showcase: false,
  showSpecsAndFulfillment: true,
  showcaseArtwork: '',
})

const emit = defineEmits<{
  click: [slug: string]
  quickBuy: [product: any]
}>()

const { t, locale } = useI18n()
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const { getFulfillmentTypeLabel, getStockStatusLabel, isSoldOut, hasPromotionPrice, getPromotionPriceAmount, hasPromotionRules, hasWholesalePrices, getCardExclusivePrice } = useProductLabels()
const exclusivePrice = computed(() => getCardExclusivePrice(props.product))

const title = computed(() => getLocalizedText(props.product.title))
const soldOut = computed(() => isSoldOut(props.product))
const description = computed(() => getLocalizedText(props.product.description))
const categoryName = computed(() => getLocalizedText(props.product?.category?.name))
const showcaseTags = computed(() => Array.isArray(props.product?.tags)
  ? props.product.tags.filter((tag: unknown) => typeof tag === 'string' && tag.trim()).slice(0, props.maxTags)
  : [])
const showcaseSpecs = computed(() => {
  if (!Array.isArray(props.product?.skus)) return []
  const labels = props.product.skus
    .filter((sku: any) => sku?.is_active !== false)
    .map((sku: any) => formatSkuSpecValues(sku?.spec_values, locale.value))
    .filter(Boolean)
  return [...new Set<string>(labels)].slice(0, 2)
})

const artworkErrored = ref(false)
const hasShowcaseArtwork = computed(() => Boolean(props.showcaseArtwork?.trim()) && !artworkErrored.value)
watch(() => props.showcaseArtwork, () => { artworkErrored.value = false })

const handleShowcaseDetailsClick = (event: MouseEvent) => {
  event.stopPropagation()
  if (event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
  event.preventDefault()
  emit('click', props.product.slug)
}

const price = computed(() => {
  const p = props.product
  if (exclusivePrice.value !== null) {
    return { amount: exclusivePrice.value, discounted: true, class: 'text-amber-600 dark:text-amber-300', aria: undefined }
  }
  if (hasPromotionPrice(p)) {
    const amount = getPromotionPriceAmount(p)
    return { amount, discounted: true, class: 'theme-price-promotion', aria: t('products.promotionPriceAria', { price: formatPrice(amount, siteCurrency.value) }) }
  }
  return { amount: p.price_amount, discounted: false, class: soldOut.value ? 'text-muted-foreground' : '', aria: t('products.priceAria', { price: formatPrice(p.price_amount, siteCurrency.value) }) }
})

// 封面左上角只放一个最重要的优惠标记
const deal = computed(() => {
  const p = props.product
  if (exclusivePrice.value !== null) return { label: t('products.memberPriceTag'), class: 'bg-amber-400 text-black' }
  if (hasPromotionPrice(p)) return { label: t('products.promotionTag'), class: 'bg-danger text-white' }
  if (hasWholesalePrices(p)) return { label: t('products.wholesaleTag'), class: 'bg-success text-white' }
  if (hasPromotionRules(p)) return { label: t('products.promotionBadge'), class: 'bg-warm text-white' }
  return null
})

const flag = computed(() => soldOut.value
  ? { label: t('products.stockStatus.outOfStock'), class: 'bg-foreground text-background' }
  : deal.value)

const stock = computed(() => ({
  low_stock: { text: 'font-medium text-warning', dot: 'bg-warning' },
  out_of_stock: { text: 'text-muted-foreground', dot: 'bg-muted-foreground/50' },
} as Record<string, { text: string; dot: string }>)[props.product?.stock_status] ?? { text: 'text-muted-foreground', dot: 'bg-success' })

// 无图时用标题首字，托盘和字的色相由商品 id 派生
const monogram = computed(() => Array.from(title.value.trim())[0] ?? '')
const hue = computed(() => placeholderHue(props.product?.id))

const imageErrored = ref(false)
const attemptIdx = ref(0)

const imageCandidates = computed<string[]>(() => {
  const arr: string[] = []
  const primary = getFirstImageUrl(props.product?.images)
  if (primary) arr.push(primary)
  const categoryIcon = props.product?.category?.icon
  if (categoryIcon) {
    const resolved = getImageUrl(categoryIcon)
    if (resolved && resolved !== primary) arr.push(resolved)
  }
  return arr
})

const displayImageSrc = computed(() => imageCandidates.value[attemptIdx.value] ?? '')
const hasImage = computed(() => Boolean(displayImageSrc.value) && !imageErrored.value)

watch(imageCandidates, () => {
  attemptIdx.value = 0
  imageErrored.value = false
}, { deep: true })

const handleImageError = () => {
  if (attemptIdx.value < imageCandidates.value.length - 1) {
    attemptIdx.value++
  } else {
    imageErrored.value = true
  }
}
</script>

<style scoped>
.showcase-card {
  min-height: 610px;
  padding: 30px 24px 24px;
  border: 1px solid #eceef2;
  border-radius: 18px;
  background: #fff;
  color: #20232b;
  transition: border-color 240ms cubic-bezier(0.32, 0.72, 0, 1), box-shadow 240ms cubic-bezier(0.32, 0.72, 0, 1);
}

.showcase-card:focus-visible {
  outline: 3px solid #6399f7;
  outline-offset: 4px;
}

.showcase-card-sold-out .showcase-art { filter: grayscale(1); }
.showcase-flag { position: absolute; top: 12px; right: 12px; z-index: 1; }

.showcase-art {
  position: relative;
  display: grid;
  height: 132px;
  flex: none;
  place-items: center;
  overflow: hidden;
  margin-bottom: 24px;
}

.showcase-illustration { width: 132px; height: 132px; object-fit: contain; }
.showcase-art-cover { border-radius: 12px; background: hsl(var(--h) 62% 94%); }
.showcase-monogram { font-size: 48px; font-weight: 700; color: hsl(var(--h) 55% 38%); }
.showcase-category { margin-bottom: 6px; color: #6b7280; font-size: 12px; line-height: 18px; }
.showcase-title { margin: 0; font-size: 20px; font-weight: 700; line-height: 28px; letter-spacing: -0.02em; overflow-wrap: anywhere; }
.showcase-description { min-height: 42px; margin-top: 10px; color: #6b7280; font-size: 13px; line-height: 21px; }
.showcase-price { display: flex; min-height: 42px; flex-direction: column; justify-content: center; margin-top: 20px; }
.showcase-price b { font-size: 28px; font-weight: 600; line-height: 36px; letter-spacing: -0.025em; }
.showcase-currency { color: #6b7280; font-size: 12px; line-height: 18px; }
.showcase-divider { height: 1px; flex: none; margin: 20px 0; background: #eef0f4; }
.showcase-facts { display: flex; flex-direction: column; gap: 10px; margin: 0; padding: 0; list-style: none; font-size: 13px; line-height: 20px; }
.showcase-facts li { display: flex; align-items: flex-start; gap: 10px; min-width: 0; }
.showcase-fact-icon { width: 16px; height: 16px; flex: none; margin-top: 2px; color: #8a95a6; }
.showcase-stock-dot { width: 6px; height: 6px; flex: none; margin: 7px 5px 0; border-radius: 50%; }
.showcase-actions { padding-top: 24px; text-align: center; }
.showcase-buy { display: flex; width: 100%; min-height: 44px; align-items: center; justify-content: center; gap: 8px; padding: 10px 12px; border-radius: 8px; background: #2f73df; color: white; font-size: 14px; font-weight: 600; line-height: 20px; transition: background-color 200ms cubic-bezier(0.32, 0.72, 0, 1), transform 200ms cubic-bezier(0.32, 0.72, 0, 1); }
.showcase-buy:active:not(:disabled) { transform: translateY(1px); }
.showcase-buy:disabled { cursor: not-allowed; background: #edf0f5; color: #969ca7; }
.showcase-details { display: inline-flex; min-height: 36px; align-items: center; justify-content: center; gap: 2px; margin-top: 4px; padding: 4px 8px; color: #6b7280; font-size: 12px; line-height: 20px; text-decoration: none; }
.showcase-buy:focus-visible, .showcase-details:focus-visible { outline: 3px solid #6399f7; outline-offset: 3px; }

@media (hover: hover) {
  .showcase-card:hover { border-color: #d3e1f7; box-shadow: 0 16px 40px -24px rgba(42, 72, 124, 0.25); }
  .showcase-buy:hover:not(:disabled) { background: #2563c9; }
  .showcase-details:hover { color: #3478e6; }
}

.dark .showcase-card { border-color: #313131; background: #181818; color: #f4f4f5; }
.dark .showcase-category, .dark .showcase-description, .dark .showcase-currency, .dark .showcase-details { color: #a1a7b2; }
.dark .showcase-divider { background: #313131; }
.dark .showcase-buy:disabled { background: #313131; color: #a1a7b2; }

.pcard {
  transition: transform 250ms var(--ui-ease-out), box-shadow 250ms;
}

@media (hover: hover) {
  .pcard:hover {
    transform: translateY(-3px);
    box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05), 0 24px 44px -18px rgba(0, 0, 0, 0.26);
  }
  .dark .pcard:hover {
    box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.16), 0 24px 44px -18px rgba(0, 0, 0, 0.8);
  }
  .pcard:hover .pcard-cart:not(:disabled) {
    background: var(--ui-text-primary);
    color: var(--ui-bg-page);
  }
}

.prow {
  transition: background-color 200ms, box-shadow 200ms, transform 200ms var(--ui-ease-out);
}
@media (hover: hover) {
  .prow:hover {
    background: var(--color-card);
    transform: translateY(-1px);
    box-shadow: 0 1px 2px rgba(0, 0, 0, 0.05), 0 14px 28px -16px rgba(0, 0, 0, 0.22);
  }
  .dark .prow:hover {
    background: var(--color-secondary);
    box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.12);
  }
}
.prow-buy {
  transition: transform 200ms var(--ui-ease-out);
}
@media (hover: hover) {
  .prow:hover .prow-buy:not(:disabled) {
    transform: scale(1.06);
  }
}

.pcard-flag {
  border-radius: 999px;
  padding: 0 0.5rem;
  font-size: 11px;
  font-weight: 700;
  line-height: 22px;
}

@media (prefers-reduced-motion: reduce) {
  .showcase-card,
  .showcase-buy,
  .pcard {
    transition: none;
  }
  .showcase-buy:active:not(:disabled) { transform: none; }
}
</style>
