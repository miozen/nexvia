<template>
  <svg
    class="nx-svg-icon"
    :width="size"
    :height="size"
    viewBox="0 0 16 16"
    fill="none"
    stroke="currentColor"
    stroke-width="1.75"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <path v-if="name === 'plus'" d="M8 3.2v9.6M3.2 8h9.6" />
    <path v-else-if="name === 'edit'" d="M11.2 2.8l2 2-7.4 7.4-2.6.6.6-2.6 7.4-7.4z" />
    <path v-else-if="name === 'copy'" d="M5.5 5.5h7v7h-7zM3.5 10.5H3a1 1 0 0 1-1-1v-6a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v.5" />
    <path v-else-if="name === 'delete'" d="M3 4.5h10M6 4.5V3h4v1.5M5 4.5l.6 8.5h4.8l.6-8.5" />
    <path v-else-if="name === 'refresh'" d="M13 8a5 5 0 1 1-1.3-3.4M13 2.5v2.6h-2.6" />
    <path v-else-if="name === 'update'" d="M8 2.5v7.5M5.2 7.2L8 10l2.8-2.8M3 12.5h10" />
    <path v-else-if="name === 'save'" d="M3 2.8h8.2L13 4.6v8.6H3V2.8zM5.5 2.8v3.4h4.5V2.8M5.2 13.2V9.5h5.6v3.7" />
    <path v-else-if="name === 'play'" d="M5 3.5l8 4.5-8 4.5v-9z" />
    <path v-else-if="name === 'stop'" d="M4.2 4.2h7.6v7.6H4.2z" />
    <path v-else-if="name === 'tasks'" d="M3 4h10M3 8h10M3 12h6" />
    <path v-else-if="name === 'import'" d="M8 2.5v7.2M5.5 7.2L8 9.7l2.5-2.5M3 12.5h10" />
    <path v-else-if="name === 'export'" d="M8 9.7V2.5M5.5 5L8 2.5 10.5 5M3 12.5h10" />
    <path v-else d="M8 3.5a4.5 4.5 0 1 0 0 9 4.5 4.5 0 0 0 0-9z" />
  </svg>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    name:
      | 'plus'
      | 'edit'
      | 'copy'
      | 'delete'
      | 'refresh'
      | 'update'
      | 'save'
      | 'play'
      | 'stop'
      | 'tasks'
      | 'import'
      | 'export'
    size?: number
  }>(),
  { size: 14 },
)
</script>

<style scoped>
.nx-svg-icon {
  display: inline-block;
  vertical-align: -2px;
  flex: none;
}
</style>
