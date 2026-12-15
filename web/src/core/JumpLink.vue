<template>
  <a
    v-if="external && href"
    :href="href"
    target="_blank"
    rel="noopener noreferrer"
    class="nx-jump-link is-external"
  >
    <span>{{ label }}</span>
    <svg class="nx-jump-ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <path d="M9.5 2.5h4v4" />
      <path d="M6.5 9.5l7-7" />
      <path d="M12.5 9.2v3.3a1 1 0 0 1-1 1h-8a1 1 0 0 1-1-1v-8a1 1 0 0 1 1-1h3.3" />
    </svg>
  </a>
  <button
    v-else
    type="button"
    class="nx-jump-link"
    :class="{ 'is-external': external }"
    @click="$emit('click')"
  >
    <span>{{ label }}</span>
    <svg
      v-if="external"
      class="nx-jump-ico"
      viewBox="0 0 16 16"
      fill="none"
      stroke="currentColor"
      stroke-width="1.6"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      <path d="M9.5 2.5h4v4" />
      <path d="M6.5 9.5l7-7" />
      <path d="M12.5 9.2v3.3a1 1 0 0 1-1 1h-8a1 1 0 0 1-1-1v-8a1 1 0 0 1 1-1h3.3" />
    </svg>
    <svg
      v-else
      class="nx-jump-ico nx-chevron"
      viewBox="0 0 16 16"
      fill="none"
      stroke="currentColor"
      stroke-width="1.75"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      <path d="M6 3.5L10.5 8 6 12.5" />
    </svg>
  </button>
</template>

<script setup lang="ts">
defineProps<{
  label: string
  external?: boolean
  href?: string
}>()

defineEmits<{
  (e: 'click'): void
}>()
</script>

<style scoped>
.nx-jump-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: 0;
  background: transparent;
  color: #3b6fb6;
  font-size: 12.5px;
  font-weight: 500;
  line-height: 1.2;
  padding: 3px 4px;
  border-radius: 4px;
  cursor: pointer;
  text-decoration: none;
  transition: color 0.15s ease, background-color 0.15s ease;
}

.nx-jump-link:hover {
  color: #1d4ed8;
  background: rgba(37, 99, 235, 0.06);
}

.nx-jump-link:focus-visible {
  outline: 2px solid #2563eb;
  outline-offset: 2px;
}

.nx-jump-ico {
  width: 14px;
  height: 14px;
  flex: none;
  transition: transform 0.15s ease;
}

.nx-jump-link:hover .nx-chevron {
  transform: translateX(2px);
}
</style>
