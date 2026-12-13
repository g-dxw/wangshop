import { describe, expect, it } from 'vitest'
import i18n from './index'

describe('stock source translations', () => {
  for (const locale of ['zh-CN', 'zh-TW', 'en-US'] as const) {
    it(`provides inventory actions and guidance under admin.products for ${locale}`, () => {
      for (const name of ['title', 'description', 'sourceSite', 'urlPlaceholder', 'urlHint', 'fetchProducts', 'fetchingProducts', 'invalidURL', 'clearSource', 'clearHint', 'noSourceProducts', 'loading', 'retry', 'sourceProduct', 'chooseProduct', 'noSource', 'missingProduct', 'chooseSKU', 'mappingHint', 'noActiveSKU', 'completeMapping', 'lastSynced', 'neverSynced', 'stockHint', 'save', 'saveAndSync', 'saveSuccess', 'syncSuccess', 'syncing', 'syncStock', 'manualRequired', 'mappedHint', 'soldOut', 'unknownQuantity', 'available', 'convertManual', 'convertAllManual', 'manualConfirm', 'batchSyncResult', 'batchManualResult', 'progress', 'loadingProducts', 'failureHint']) {
        expect(i18n.global.te(`admin.products.stockSource.${name}`, locale)).toBe(true)
      }
    })
  }
})
