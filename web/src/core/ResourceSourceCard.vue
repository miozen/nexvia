<template>
  <el-card shadow="never" class="nx-res-card">
    <div class="nx-res-head">
      <div>
        <div class="nx-res-title">{{ title }}</div>
        <div class="nx-res-sub" v-if="subtitle">{{ subtitle }}</div>
      </div>
      <div class="nx-res-actions">
        <StatusBadge v-if="statusLabel" :tone="statusTone" :label="statusLabel" />
        <slot name="actions" />
      </div>
    </div>
    <div class="nx-res-meta" v-if="version || updatedAt || outboundLabel">
      <span v-if="version">当前版本：<strong class="nx-mono">{{ version }}</strong></span>
      <span v-if="updatedAt">最近更新：<strong class="nx-mono">{{ formatLocalDateTime(updatedAt) }}</strong></span>
      <span v-if="outboundLabel">下载出站：<strong>{{ outboundLabel }}</strong></span>
    </div>
    <slot />
  </el-card>
</template>

<script setup lang="ts">
import StatusBadge from './StatusBadge.vue'
import { formatLocalDateTime } from './time'

withDefaults(
  defineProps<{
    title: string
    subtitle?: string
    version?: string
    updatedAt?: string
    outboundLabel?: string
    statusLabel?: string
    statusTone?: 'ok' | 'warn' | 'err' | 'info' | 'neutral'
  }>(),
  {
    statusTone: 'neutral',
  },
)
</script>

<style scoped>
.nx-res-card { margin-bottom: 12px; }
.nx-res-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 10px; flex-wrap: wrap; }
.nx-res-title { font-size: 14px; font-weight: 600; color: var(--nx-ink); }
.nx-res-sub { font-size: 12px; color: var(--nx-muted); margin-top: 2px; }
.nx-res-actions { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.nx-res-meta { display: flex; gap: 16px; flex-wrap: wrap; margin-top: 10px; font-size: 12px; color: var(--nx-muted); }
</style>
