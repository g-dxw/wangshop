import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, h, nextTick, ref, type App } from 'vue'
import StockSourceDialog from './StockSourceDialog.vue'
import { adminAPI } from '@/api/admin'
import type { AdminStockSourceProduct } from '@/api/types'
import { notifyError } from '@/utils/notify'

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/api/admin', () => ({ adminAPI: {
  getProduct: vi.fn(), getStockSourceProducts: vi.fn(), getProductStockSource: vi.fn(), updateProductStockSource: vi.fn(), syncProductStock: vi.fn(),
} }))
vi.mock('@/utils/notify', () => ({ notifyError: vi.fn(), notifySuccess: vi.fn() }))
vi.mock('@/utils/format', () => ({ getLocalizedText: (value: unknown) => typeof value === 'string' ? value : (value as Record<string, string> | undefined)?.['zh-CN'] || '' }))
vi.mock('@/components/ui/dialog', async () => {
  const { defineComponent, h } = await import('vue')
  const wrapper = defineComponent({ setup: (_, { slots }) => () => h('div', slots.default?.()) })
  return { Dialog: wrapper, DialogDescription: wrapper, DialogFooter: wrapper, DialogHeader: wrapper, DialogScrollContent: wrapper, DialogTitle: wrapper }
})
vi.mock('@/components/ui/select', async () => {
  const { defineComponent, h, provide, inject } = await import('vue')
  const passthrough = defineComponent({ setup: (_, { slots }) => () => slots.default?.() })
  return {
    Select: defineComponent({
      props: ['modelValue', 'disabled'], emits: ['update:modelValue'],
      setup: (props, { emit, slots }) => {
        provide('selection', props)
        provide('updateSelection', (value: string) => emit('update:modelValue', value))
        return () => slots.default?.()
      },
    }),
    SelectTrigger: defineComponent({ setup: (_, { attrs }) => {
      const props = inject<any>('selection')
      const update = inject<(value: string) => void>('updateSelection')!
      return () => h('select', { ...attrs, value: props.modelValue, disabled: props.disabled, onChange: (event: Event) => update((event.target as HTMLSelectElement).value) }, [h('option', { value: props.modelValue }, props.modelValue)])
    } }),
    SelectValue: passthrough, SelectContent: passthrough,
    SelectItem: defineComponent({ props: ['value'], setup: (props, { slots }) => () => h('span', { 'data-value': props.value }, slots.default?.()) }),
  }
})

let app: App | undefined
let root: HTMLDivElement
const config = { source_url: 'https://catalog.example/', source_product_slug: 'first', sku_mappings: [{ local_sku_id: 7, upstream_sku_id: 17 }, { local_sku_id: 8, upstream_sku_id: 18 }], last_synced_at: null }
const product = { id: 1, title: { 'zh-CN': '本店商品' }, fulfillment_type: 'manual', is_mapped: false, skus: [{ id: 7, sku_code: 'A', is_active: true }, { id: 8, sku_code: 'B', is_active: true }] }
const source = (id: number, slug: string): AdminStockSourceProduct => ({ id, slug, title: { 'zh-CN': slug }, skus: [id + 10, id + 11].map((skuID) => ({ id: skuID, sku_code: `SKU-${skuID}`, is_active: true, spec_values: {}, available: null, quantity_hidden: true, stock_status: 'in_stock' })) })

const mount = (open = ref(true)) => {
  root = document.createElement('div')
  document.body.appendChild(root)
  app = createApp({ render: () => h(StockSourceDialog, { modelValue: open.value, productId: 1 }) })
  app.mount(root)
}
const button = (suffix: string) => [...root.querySelectorAll('button')].find((item) => item.textContent?.trim() === `admin.products.stockSource.${suffix}`)!
const choose = async (id: string, value: string) => {
  const element = root.querySelector<HTMLSelectElement>(`#${id}`)!
  element.add(new Option(value, value))
  element.value = value
  element.dispatchEvent(new Event('change', { bubbles: true }))
  await nextTick()
}
const setURL = async (value: string) => {
  const element = root.querySelector<HTMLInputElement>('#stock-source-url')!
  element.value = value
  element.dispatchEvent(new Event('input', { bubbles: true }))
  await nextTick()
}

beforeEach(() => {
  vi.clearAllMocks()
  vi.mocked(adminAPI.getProduct).mockResolvedValue({ data: { data: product } } as never)
  vi.mocked(adminAPI.getStockSourceProducts).mockResolvedValue({ data: { data: [source(7, 'first'), source(17, 'second')] } } as never)
  vi.mocked(adminAPI.getProductStockSource).mockResolvedValue({ data: { data: config } } as never)
  vi.mocked(adminAPI.updateProductStockSource).mockResolvedValue({ data: { data: config } } as never)
  vi.mocked(adminAPI.syncProductStock).mockResolvedValue({ data: { data: config } } as never)
})
afterEach(() => { app?.unmount(); app = undefined; root?.remove() })

describe('manual inventory stock source', () => {
  it('requires manual delivery before saving or syncing a source', async () => {
    vi.mocked(adminAPI.getProduct).mockResolvedValue({ data: { data: { ...product, fulfillment_type: 'auto' } } } as never)
    mount()
    await vi.waitFor(() => expect(root.textContent).toContain('admin.products.stockSource.manualRequired'))
    expect(button('save').disabled).toBe(true)
    expect(button('saveAndSync').disabled).toBe(true)
    expect(adminAPI.updateProductStockSource).not.toHaveBeenCalled()
  })

  it('clears mappings when the source changes and requires distinct explicit SKU choices', async () => {
    mount()
    await vi.waitFor(() => expect(button('saveAndSync').disabled).toBe(false))
    expect(root.textContent).toContain('admin.products.stockSource.unknownQuantity')
    await choose('stock-source-product', 'second')
    expect(button('saveAndSync').disabled).toBe(true)
    await choose('stock-source-sku-7', '27')
    await choose('stock-source-sku-8', '27')
    expect(button('saveAndSync').disabled).toBe(true)
    await choose('stock-source-sku-8', '28')
    expect(button('saveAndSync').disabled).toBe(false)
    button('saveAndSync').click()
    await vi.waitFor(() => expect(adminAPI.syncProductStock).toHaveBeenCalledWith(1))
    expect(adminAPI.updateProductStockSource).toHaveBeenCalledWith(1, {
      source_url: 'https://catalog.example',
      source_product_slug: 'second', sku_mappings: [{ local_sku_id: 7, upstream_sku_id: 27 }, { local_sku_id: 8, upstream_sku_id: 28 }],
    })
  })

  it('blocks repeated submissions and keeps mappings after a sync failure without duplicate notifications', async () => {
    let finishSave: (value: any) => void = () => {}
    vi.mocked(adminAPI.updateProductStockSource).mockImplementation(() => new Promise((resolve) => { finishSave = resolve }))
    vi.mocked(adminAPI.syncProductStock).mockRejectedValue(Object.assign(new Error('upstream unavailable'), { __notified: true }))
    mount()
    await vi.waitFor(() => expect(button('saveAndSync').disabled).toBe(false))
    button('saveAndSync').click()
    await nextTick()
    expect(button('save').disabled).toBe(true)
    button('syncing').click()
    expect(adminAPI.updateProductStockSource).toHaveBeenCalledTimes(1)
    finishSave({ data: { data: config } })
    await vi.waitFor(() => expect(button('saveAndSync').disabled).toBe(false))
    expect(adminAPI.syncProductStock).toHaveBeenCalledTimes(1)
    expect(notifyError).not.toHaveBeenCalled()
    expect(root.querySelector('[role="alert"]')?.textContent).toBe('upstream unavailable')
    expect(root.querySelector<HTMLSelectElement>('#stock-source-sku-7')?.value).toBe('17')
  })

  it('keeps a failed save visible and allows retry with the same selections', async () => {
    vi.mocked(adminAPI.updateProductStockSource).mockRejectedValueOnce(new Error('source temporarily unavailable'))
    mount()
    await vi.waitFor(() => expect(button('save').disabled).toBe(false))
    button('save').click()
    await vi.waitFor(() => expect(root.querySelector('[role="alert"]')?.textContent).toBe('source temporarily unavailable'))
    expect(button('save').disabled).toBe(false)
    expect(adminAPI.syncProductStock).not.toHaveBeenCalled()
    button('save').click()
    await vi.waitFor(() => expect(adminAPI.updateProductStockSource).toHaveBeenCalledTimes(2))
    expect(root.querySelector('[role="alert"]')).toBeNull()
  })

  it('shows an explicit unlimited quantity before applying the hidden-quantity fallback', async () => {
    const unlimited = source(7, 'first')
    unlimited.skus[0]!.available = -1
    vi.mocked(adminAPI.getStockSourceProducts).mockResolvedValue({ data: { data: [unlimited] } } as never)
    mount()
    await vi.waitFor(() => expect(root.querySelector('[data-value="17"]')?.textContent).toContain('admin.products.stock.unlimited'))
    expect(root.querySelector('[data-value="17"]')?.textContent).not.toContain('admin.products.stockSource.unknownQuantity')
  })

  it('waits for an explicit site on an unbound product and supports retrying a failed catalog fetch', async () => {
    vi.mocked(adminAPI.getProductStockSource).mockResolvedValue({ data: { data: { ...config, source_url: '', source_product_slug: '', sku_mappings: [] } } } as never)
    vi.mocked(adminAPI.getStockSourceProducts).mockRejectedValueOnce(Object.assign(new Error('catalog unavailable'), { __notified: true }))
    mount()
    await vi.waitFor(() => expect(root.querySelector('#stock-source-url')).not.toBeNull())
    expect(adminAPI.getStockSourceProducts).not.toHaveBeenCalled()
    expect(button('save').disabled).toBe(true)
    await setURL('  https://new-shop.example/  ')
    button('fetchProducts').click()
    await vi.waitFor(() => expect(root.querySelector('[role="alert"]')?.textContent).toBe('catalog unavailable'))
    expect(button('fetchProducts').disabled).toBe(false)
    expect(notifyError).not.toHaveBeenCalled()
    button('fetchProducts').click()
    await vi.waitFor(() => expect(root.querySelector('[data-value="first"]')).not.toBeNull())
    expect(root.querySelector('[role="alert"]')).toBeNull()
    expect(adminAPI.getStockSourceProducts).toHaveBeenNthCalledWith(2, 'https://new-shop.example')
    expect(button('save').disabled).toBe(true)
  })

  it('does not reuse mappings when another site returns the same product slug and SKU IDs', async () => {
    mount()
    await vi.waitFor(() => expect(button('saveAndSync').disabled).toBe(false))
    await setURL('https://another-shop.example/')
    expect(root.querySelector('[data-value="first"]')).toBeNull()
    expect(button('save').disabled).toBe(true)
    button('fetchProducts').click()
    await vi.waitFor(() => expect(root.querySelector('[data-value="first"]')).not.toBeNull())
    expect(button('save').disabled).toBe(true)
    await choose('stock-source-product', 'first')
    expect(button('save').disabled).toBe(true)
    await choose('stock-source-sku-7', '17')
    await choose('stock-source-sku-8', '18')
    button('save').click()
    await vi.waitFor(() => expect(adminAPI.updateProductStockSource).toHaveBeenCalledWith(1, {
      source_url: 'https://another-shop.example', source_product_slug: 'first', sku_mappings: config.sku_mappings,
    }))
  })

  it('ignores a catalog response from an earlier site after the URL changes', async () => {
    let finishOld: (value: any) => void = () => {}
    vi.mocked(adminAPI.getStockSourceProducts).mockImplementationOnce(() => new Promise((resolve) => { finishOld = resolve }))
    mount()
    await vi.waitFor(() => expect(adminAPI.getStockSourceProducts).toHaveBeenCalledWith('https://catalog.example'))
    await setURL('https://latest-shop.example')
    button('fetchProducts').click()
    await vi.waitFor(() => expect(root.querySelector('[data-value="first"]')).not.toBeNull())
    finishOld({ data: { data: [source(99, 'old-only')] } })
    await nextTick()
    await nextTick()
    expect(root.querySelector('[data-value="old-only"]')).toBeNull()
    expect(root.querySelector<HTMLInputElement>('#stock-source-url')?.value).toBe('https://latest-shop.example')
    expect(button('save').disabled).toBe(true)
  })

  it('clears a saved binding explicitly without retaining a source URL', async () => {
    mount()
    await vi.waitFor(() => expect(button('saveAndSync').disabled).toBe(false))
    button('clearSource').click()
    await nextTick()
    expect(button('save').disabled).toBe(false)
    expect(button('saveAndSync').disabled).toBe(true)
    button('save').click()
    await vi.waitFor(() => expect(adminAPI.updateProductStockSource).toHaveBeenCalledWith(1, {
      source_url: '', source_product_slug: '', sku_mappings: [],
    }))
  })

  it('ignores a failed catalog request after the dialog closes', async () => {
    let rejectCatalog: (error: Error) => void = () => {}
    vi.mocked(adminAPI.getStockSourceProducts).mockImplementationOnce(() => new Promise((_resolve, reject) => { rejectCatalog = reject }))
    const open = ref(true)
    mount(open)
    await vi.waitFor(() => expect(adminAPI.getStockSourceProducts).toHaveBeenCalled())
    open.value = false
    await nextTick()
    rejectCatalog(new Error('late response'))
    await nextTick()
    await nextTick()
    expect(root.textContent).not.toContain('late response')
    expect(notifyError).not.toHaveBeenCalled()
  })
})
