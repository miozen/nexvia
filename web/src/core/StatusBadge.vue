<template>
  <span class="nx-status-badge" :class="`tone-${tone}`">
    <svg v-if="tone === 'ok'" class="nx-status-ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <circle cx="8" cy="8" r="6" />
      <path d="M5.4 8.2l1.8 1.8 3.5-3.7" />
    </svg>
    <svg v-else-if="tone === 'warn'" class="nx-status-ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <path d="M8 2.4L14 13H2L8 2.4z" />
      <path d="M8 6.4v2.8M8 11.2h.01" />
    </svg>
    <svg v-else-if="tone === 'err'" class="nx-status-ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <circle cx="8" cy="8" r="6" />
      <path d="M5.8 5.8l4.4 4.4M10.2 5.8l-4.4 4.4" />
    </svg>
    <svg v-else-if="tone === 'info'" class="nx-status-ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <circle cx="8" cy="8" r="6" />
      <path d="M8 7.2v3.2M8 5.2h.01" />
    </svg>
    <svg v-else class="nx-status-ico" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <circle cx="8" cy="8" r="5.5" />
      <path d="M5.6 8h4.8" />
    </svg>
    <span>{{ label }}</span>
  </span>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    label: string
    tone?: 'ok' | 'warn' | 'err' | 'info' | 'neutral'
  }>(),
  { tone: 'neutral' },
)
</script>

<style scoped>
.nx-status-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 12px;
  font-weight: 500;
  line-height: 1.25;
  white-space: nowrap;
  border-radius: 4px;
  padding: 3px 8px;
}

.nx-status-ico {
  width: 12px;
  height: 12px;
  flex: none;
}

.tone-ok {
  color: #15703d;
  background: #e8f5ec;
}

.tone-warn {
  color: #9a5800;
  background: #fff2db;
}

.tone-err {
  color: #b42318;
  background: #fce8e7;
}

.tone-info {
  color: #235ac3;
  background: #e9efff;
}

.tone-neutral {
  color: #5b6b7d;
  background: #edf1f5;
}
</style>
