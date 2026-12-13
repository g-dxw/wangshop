<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AdminProduct, AdminProductSKU, AdminStockSourceConfig, AdminStockSourceProduct, AdminStockSourceSKU } from '@/api/types'
import { Button } from '@/components/ui/button'
import { Dialog, DialogDescription, DialogFooter, DialogHeader, DialogScrollContent, DialogTitle } from '@/components/ui/dialog'
import { Label } from '@/components/ui/label'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { getLocalizedText } from '@/utils/format'
import { notifyError, notifySuccess } from '@/utils/notify'

const props = defineProps<{ modelValue: boolean; productId: number | null }>()
const emit = defineEmits<{ 'update:modelValue': [value: boolean]; success: [] }>()
const { t } = useI18n()
const loading = ref(false)
const submitting = ref(false)
const errorMessage = ref('')
const operationError = ref('')
const sourceError = ref('')
const sourceURL = ref('')
const loadedSourceURL = ref('')
const sourceLoading = ref(false)
const clearingBinding = ref(false)
const product = ref<AdminProduct | null>(null)
const sourceProducts = ref<AdminStockSourceProduct[]>([])
const sourceSlug = ref('__none__')
const skuSelections = ref<Record<number, string>>({})
const config = ref<AdminStockSourceConfig | null>(null)
let loadVersion = 0
let sourceRequestVersion = 0

const normalizeSourceURL = (value: string) => {
  try {
    const url = new URL(value.trim())
    if (!['http:', 'https:'].includes(url.protocol) || url.username || url.password || url.search || url.hash) return ''
    return url.toString().replace(/\/+$/, '')
  } catch {
    return ''
  }
}

const localSKUs = computed(() => product.value?.skus?.filter((sku) => sku.is_active) || [])
const sourceProduct = computed(() => sourceProducts.value.find((item) => item.slug === sourceSlug.value))
const isManual = computed(() => product.value?.fulfillment_type === 'manual' && !product.value?.is_mapped)
const hasSource = computed(() => sourceSlug.value !== '__none__')
const sourceListCurrent = computed(() => loadedSourceURL.value !== '' && loadedSourceURL.value === normalizeSourceURL(sourceURL.value))
const selectionValid = computed(() => {
  if (!hasSource.value) return true
  if (!sourceProduct.value || localSKUs.value.length === 0) return false
  const selected = localSKUs.value.map((sku) => Number(skuSelections.value[sku.id] || 0))
  return selected.every((id) => sourceProduct.value!.skus.some((sku) => sku.id === id)) && new Set(selected).size === selected.length
})
const canSave = computed(() => !loading.value && !submitting.value && !sourceLoading.value && !errorMessage.value && isManual.value && (
  hasSource.value ? sourceListCurrent.value && selectionValid.value : clearingBinding.value && Boolean(config.value?.source_product_slug)
))

watch(sourceSlug, () => { skuSelections.value = {} }, { flush: 'sync' })
watch(sourceURL, () => {
  ++sourceRequestVersion
  sourceLoading.value = false
  loadedSourceURL.value = ''
  sourceProducts.value = []
  sourceSlug.value = '__none__'
  skuSelections.value = {}
  sourceError.value = ''
  operationError.value = ''
  clearingBinding.value = false
}, { flush: 'sync' })

const formatSKU = (sku: Pick<AdminProductSKU, 'sku_code' | 'spec_values'>) => {
  const specs = Object.entries(sku.spec_values || {}).map(([key, value]) => `${key}: ${getLocalizedText(value)}`).join(' / ')
  return specs || sku.sku_code
}

const formatStock = (sku: AdminStockSourceSKU) => {
  if (!sku.is_active || sku.stock_status === 'out_of_stock' || sku.available === 0) return t('admin.products.stockSource.soldOut')
  if (sku.available === -1) return t('admin.products.stock.unlimited')
  if (sku.quantity_hidden || sku.available === null || sku.available === undefined) return t('admin.products.stockSource.unknownQuantity')
  return t('admin.products.stockSource.available', { count: sku.available })
}

const lastSynced = computed(() => {
  if (!config.value?.last_synced_at) return t('admin.products.stockSource.neverSynced')
  const date = new Date(config.value.last_synced_at)
  return Number.isNaN(date.getTime()) ? config.value.last_synced_at : date.toLocaleString()
})

const showError = (error: unknown) => {
  const known = error as Error & { __notified?: boolean }
  const message = known?.message || t('common.api.requestFailed')
  if (!known?.__notified) notifyError(message)
  return message
}

const fetchSourceProducts = async (savedConfig?: AdminStockSourceConfig) => {
  if (submitting.value || sourceLoading.value || !props.modelValue) return
  const url = normalizeSourceURL(sourceURL.value)
  if (!url) {
    sourceError.value = t('admin.products.stockSource.invalidURL')
    return
  }
  const version = ++sourceRequestVersion
  const ownerVersion = loadVersion
  sourceLoading.value = true
  sourceError.value = ''
  loadedSourceURL.value = ''
  sourceProducts.value = []
  sourceSlug.value = '__none__'
  skuSelections.value = {}
  clearingBinding.value = false
  try {
    const result = await adminAPI.getStockSourceProducts(url)
    if (version !== sourceRequestVersion || ownerVersion !== loadVersion || !props.modelValue || url !== normalizeSourceURL(sourceURL.value)) return
    sourceProducts.value = result.data.data as AdminStockSourceProduct[]
    loadedSourceURL.value = url
    if (savedConfig && normalizeSourceURL(savedConfig.source_url) === url) {
      sourceSlug.value = savedConfig.source_product_slug || '__none__'
      skuSelections.value = Object.fromEntries(savedConfig.sku_mappings.map((item) => [item.local_sku_id, String(item.upstream_sku_id)]))
    }
  } catch (error) {
    if (version === sourceRequestVersion && ownerVersion === loadVersion && props.modelValue) sourceError.value = showError(error)
  } finally {
    if (version === sourceRequestVersion && ownerVersion === loadVersion) sourceLoading.value = false
  }
}

const load = async () => {
  if (!props.modelValue || props.productId === null) return
  const version = ++loadVersion
  const id = props.productId
  loading.value = true
  errorMessage.value = ''
  operationError.value = ''
  sourceError.value = ''
  ++sourceRequestVersion
  sourceLoading.value = false
  sourceURL.value = ''
  loadedSourceURL.value = ''
  sourceProducts.value = []
  clearingBinding.value = false
  product.value = null
  config.value = null
  sourceSlug.value = '__none__'
  skuSelections.value = {}
  try {
    const [productResult, configResult] = await Promise.all([
      adminAPI.getProduct(id), adminAPI.getProductStockSource(id),
    ])
    if (version !== loadVersion || !props.modelValue) return
    product.value = productResult.data.data as AdminProduct
    config.value = configResult.data.data as AdminStockSourceConfig
    sourceURL.value = config.value.source_url || ''
    loading.value = false
    if (sourceURL.value) await fetchSourceProducts(config.value)
  } catch (error) {
    if (version === loadVersion) errorMessage.value = showError(error)
  } finally {
    if (version === loadVersion) loading.value = false
  }
}

watch(() => [props.modelValue, props.productId], () => {
  if (props.modelValue) load()
  else {
    ++loadVersion
    ++sourceRequestVersion
  }
}, { immediate: true })

const setOpen = (open: boolean) => {
  if (!submitting.value) emit('update:modelValue', open)
}

const clearBinding = () => {
  sourceURL.value = ''
  sourceSlug.value = '__none__'
  skuSelections.value = {}
  clearingBinding.value = true
}

const selectSource = (value: unknown) => {
  clearingBinding.value = value === '__none__' && Boolean(config.value?.source_product_slug)
}

const save = async (sync: boolean) => {
  if (!canSave.value || props.productId === null || (sync && !hasSource.value)) return
  const id = props.productId
  submitting.value = true
  operationError.value = ''
  try {
    const result = await adminAPI.updateProductStockSource(id, {
      source_url: hasSource.value ? loadedSourceURL.value : '',
      source_product_slug: hasSource.value ? sourceSlug.value : '',
      sku_mappings: hasSource.value ? localSKUs.value.map((sku) => ({ local_sku_id: sku.id, upstream_sku_id: Number(skuSelections.value[sku.id]) })) : [],
    })
    config.value = result.data.data as AdminStockSourceConfig
    if (sync) {
      const syncResult = await adminAPI.syncProductStock(id)
      config.value = syncResult.data.data as AdminStockSourceConfig
    }
    notifySuccess(t(sync ? 'admin.products.stockSource.syncSuccess' : 'admin.products.stockSource.saveSuccess'))
    emit('success')
    emit('update:modelValue', false)
  } catch (error) {
    operationError.value = showError(error)
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <Dialog :open="modelValue" @update:open="setOpen">
    <DialogScrollContent class="max-w-2xl" @escape-key-down="(event) => { if (submitting) event.preventDefault() }" @interact-outside="(event) => { if (submitting) event.preventDefault() }">
      <div class="space-y-4" :aria-busy="loading || sourceLoading || submitting">
        <DialogHeader>
          <DialogTitle>{{ t('admin.products.stockSource.title') }}</DialogTitle>
          <DialogDescription>{{ t('admin.products.stockSource.description') }}</DialogDescription>
        </DialogHeader>

        <p v-if="loading" class="py-8 text-center text-sm text-muted-foreground" role="status">{{ t('admin.products.stockSource.loading') }}</p>
        <div v-else-if="errorMessage" class="space-y-3">
          <p class="text-sm text-destructive" role="alert">{{ errorMessage }}</p>
          <Button variant="outline" @click="load">{{ t('admin.products.stockSource.retry') }}</Button>
        </div>
        <template v-else-if="product">
          <p class="font-medium break-words">{{ getLocalizedText(product.title) }}</p>
          <p v-if="!isManual" class="rounded-md border border-border bg-muted/40 p-3 text-sm" role="alert">{{ t(product.is_mapped ? 'admin.products.stockSource.mappedHint' : 'admin.products.stockSource.manualRequired') }}</p>
          <div class="space-y-2">
            <Label for="stock-source-url">{{ t('admin.products.stockSource.sourceSite') }}</Label>
            <div class="flex flex-col gap-2 sm:flex-row">
              <Input id="stock-source-url" v-model="sourceURL" type="url" :placeholder="t('admin.products.stockSource.urlPlaceholder')" :disabled="submitting || !isManual" aria-describedby="stock-source-url-hint" @keydown.enter.prevent="fetchSourceProducts()" />
              <Button variant="outline" class="shrink-0" :disabled="submitting || sourceLoading || !isManual || !sourceURL.trim()" :aria-busy="sourceLoading" @click="fetchSourceProducts()">{{ t(sourceLoading ? 'admin.products.stockSource.fetchingProducts' : 'admin.products.stockSource.fetchProducts') }}</Button>
            </div>
            <p id="stock-source-url-hint" class="text-xs leading-relaxed text-muted-foreground">{{ t('admin.products.stockSource.urlHint') }}</p>
            <p v-if="sourceError" class="text-sm text-destructive" role="alert">{{ sourceError }}</p>
            <Button v-if="config?.source_product_slug" variant="outline" size="sm" :disabled="submitting || !isManual" @click="clearBinding">{{ t('admin.products.stockSource.clearSource') }}</Button>
            <p v-if="clearingBinding" class="text-xs text-muted-foreground">{{ t('admin.products.stockSource.clearHint') }}</p>
          </div>
          <div class="space-y-2">
            <Label for="stock-source-product">{{ t('admin.products.stockSource.sourceProduct') }}</Label>
            <Select v-model="sourceSlug" :disabled="submitting || sourceLoading || !sourceListCurrent || !isManual" @update:model-value="selectSource">
              <SelectTrigger id="stock-source-product"><SelectValue :placeholder="t('admin.products.stockSource.chooseProduct')" /></SelectTrigger>
              <SelectContent>
                <SelectItem value="__none__">{{ t('admin.products.stockSource.noSource') }}</SelectItem>
                <SelectItem v-if="hasSource && !sourceProduct" :value="sourceSlug">{{ t('admin.products.stockSource.missingProduct', { slug: sourceSlug }) }}</SelectItem>
                <SelectItem v-for="item in sourceProducts" :key="item.id" :value="item.slug">{{ getLocalizedText(item.title) || item.slug }}</SelectItem>
              </SelectContent>
            </Select>
            <p v-if="sourceListCurrent && sourceProducts.length === 0" class="text-xs text-muted-foreground">{{ t('admin.products.stockSource.noSourceProducts') }}</p>
          </div>
          <div v-if="hasSource && sourceProduct" class="space-y-4 rounded-lg border border-border p-4">
            <p class="text-sm text-muted-foreground">{{ t('admin.products.stockSource.mappingHint') }}</p>
            <div v-for="sku in localSKUs" :key="sku.id" class="space-y-2">
              <Label :for="`stock-source-sku-${sku.id}`">{{ formatSKU(sku) }}</Label>
              <Select v-model="skuSelections[sku.id]" :disabled="submitting || sourceLoading || !sourceListCurrent || !isManual">
                <SelectTrigger :id="`stock-source-sku-${sku.id}`"><SelectValue :placeholder="t('admin.products.stockSource.chooseSKU')" /></SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="sourceSKU in sourceProduct.skus" :key="sourceSKU.id" :value="String(sourceSKU.id)">{{ formatSKU(sourceSKU) }} · {{ formatStock(sourceSKU) }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <p v-if="localSKUs.length === 0" class="text-sm text-destructive">{{ t('admin.products.stockSource.noActiveSKU') }}</p>
            <p v-else-if="!selectionValid" class="text-sm text-muted-foreground">{{ t('admin.products.stockSource.completeMapping') }}</p>
          </div>
          <p class="text-xs text-muted-foreground">{{ t('admin.products.stockSource.lastSynced', { time: lastSynced }) }}</p>
          <p class="rounded-md bg-muted/40 p-3 text-xs leading-relaxed text-muted-foreground">{{ t('admin.products.stockSource.stockHint') }}</p>
        </template>

        <p v-if="operationError" class="text-sm text-destructive" role="alert">{{ operationError }}</p>
        <DialogFooter class="flex-wrap gap-2">
          <Button variant="outline" :disabled="submitting" @click="setOpen(false)">{{ t('admin.common.cancel') }}</Button>
          <Button variant="outline" :disabled="!canSave" @click="save(false)">{{ t('admin.products.stockSource.save') }}</Button>
          <Button :disabled="!canSave || !hasSource" :aria-busy="submitting" @click="save(true)">{{ t(submitting ? 'admin.products.stockSource.syncing' : 'admin.products.stockSource.saveAndSync') }}</Button>
        </DialogFooter>
      </div>
    </DialogScrollContent>
  </Dialog>
</template>
