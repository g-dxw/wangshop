import { getImageUrl } from './image'
import chatgpt from '../assets/storefront/category-chatgpt.webp'
import codex from '../assets/storefront/category-codex.webp'
import gemini from '../assets/storefront/category-gemini.webp'
import grok from '../assets/storefront/category-grok.webp'
import gptPlus from '../assets/storefront/gpt-plus.webp'
import gptPro from '../assets/storefront/gpt-pro-5x.webp'
import gpt20x from '../assets/storefront/gpt-pro-20x.webp'
import gptMax from '../assets/storefront/gpt-pro-max.webp'
import grokPlus from '../assets/storefront/grok-plus.webp'
import grokPremium from '../assets/storefront/grok-premium.webp'
import grokSuper from '../assets/storefront/grok-super.webp'
import grokUltra from '../assets/storefront/grok-ultra.webp'

const categoryArt: Record<string, string> = { chatgpt, codex, 'codex-credits': codex, gemini, grok }
const planArt: Record<string, string> = {
  'chatgpt-plus-ph-promo': gptPlus,
  'chatgpt-pro-5x-ph': gptPro,
  'chatgpt-pro-20x-ph': gpt20x,
  'chatgpt-pro-25x-ph': gptMax,
  'grok-plus-us': grokPlus,
  'grok-premium-us': grokPremium,
  'grok-super-us': grokSuper,
  'grok-ultra-us': grokUltra,
  'gemini-ai-pro-monthly': gemini,
  'gemini-ai-ultra-20tb-monthly': gemini,
  'gemini-ai-ultra-30tb-monthly': gemini,
}

// Presentation-only artwork: the catalog's stored covers and product data remain authoritative.
export const categoryArtwork = (category: { slug?: string; icon?: string | null }) => categoryArt[category.slug ?? ''] || (category.icon ? getImageUrl(category.icon) : '')
export const productArtwork = (product: { slug?: string }) => planArt[product.slug ?? ''] || ''
