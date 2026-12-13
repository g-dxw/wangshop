<template>
  <span class="brand-identity" :class="{ 'brand-identity--custom': customLogo, 'brand-identity--compact': compactOnMobile }">
    <img
      :src="logo"
      :alt="hideCustomName && customLogo ? appStore.siteName : ''"
      class="brand-identity__mark"
      :width="customLogo ? undefined : 44"
      :height="44"
      decoding="async"
    />
    <span v-if="!hideCustomName || !customLogo" class="brand-identity__name">
      {{ appStore.siteName }}<span v-if="!customLogo" class="brand-identity__dot" aria-hidden="true"></span>
    </span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore } from '../stores/app'
import { getImageUrl } from '../utils/image'
import catLogo from '../assets/brand/wangshop-cat.webp'

defineProps<{ hideCustomName?: boolean; compactOnMobile?: boolean }>()

const appStore = useAppStore()
const customLogo = computed(() => String(appStore.config?.brand?.site_logo || '').trim())
const logo = computed(() => customLogo.value ? getImageUrl(customLogo.value) : catLogo)
</script>

<style scoped>
.brand-identity {
  --brand-blue: #2b648d;
  --brand-coral: #ee786f;
  display: inline-flex;
  min-width: 0;
  max-width: 100%;
  align-items: center;
  gap: 0.75rem;
  color: var(--ui-text-primary);
  vertical-align: middle;
}

.brand-identity__mark {
  width: 2.75rem;
  height: 2.75rem;
  flex: none;
  border-radius: 0.75rem;
  object-fit: cover;
  box-shadow: 0 2px 8px color-mix(in srgb, var(--brand-blue) 16%, transparent);
}

.brand-identity--custom .brand-identity__mark {
  width: auto;
  min-width: 0;
  max-width: min(11.25rem, 100%);
  flex-shrink: 1;
  object-fit: contain;
  border-radius: 0;
  box-shadow: none;
}

.brand-identity__name {
  display: block;
  min-width: 0;
  overflow: hidden;
  font-size: 1.25rem;
  line-height: 1.75rem;
  font-weight: 700;
  letter-spacing: -0.04em;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.brand-identity__dot {
  display: inline-block;
  width: 0.375rem;
  height: 0.375rem;
  margin-left: 0.25rem;
  border-radius: 50%;
  background: var(--brand-coral);
}

@media (max-width: 480px) {
  .brand-identity--compact .brand-identity__name {
    display: none;
  }
}
</style>
