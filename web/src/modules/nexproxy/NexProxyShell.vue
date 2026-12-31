<template>
  <div class="np-shell">
    <ProxyOverviewView
      v-if="activeId === 'PRO-01'"
      :role="role"
      @switch-tab="handleJump"
    />
    <ProxyPanelView v-else-if="activeId === 'PRO-02'" :role="role" />
    <ConfigCenterView v-else-if="activeId === 'PRO-03'" :role="role" :initial-tab="configSubTab" />
    <MaintenanceView v-else-if="activeId === 'PRO-04'" :role="role" :initial-tab="maintSubTab" />
    <ProxyOverviewView v-else :role="role" @switch-tab="handleJump" />
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import ConfigCenterView from './views/ConfigCenterView.vue'
import MaintenanceView from './views/MaintenanceView.vue'
import ProxyOverviewView from './views/ProxyOverviewView.vue'
import ProxyPanelView from './views/ProxyPanelView.vue'

defineProps<{
  activeId: string
  contractVersion: string
  role?: string
}>()

const emit = defineEmits<{
  (e: 'switch-tab', id: string): void
}>()

const configSubTab = ref('template')
const maintSubTab = ref('logs')

function handleJump(target: string) {
  if (target.startsWith('PRO-03:')) {
    configSubTab.value = target.split(':')[1] || 'template'
    emit('switch-tab', 'PRO-03')
    return
  }
  if (target.startsWith('PRO-04:')) {
    maintSubTab.value = target.split(':')[1] || 'logs'
    emit('switch-tab', 'PRO-04')
    return
  }
  emit('switch-tab', target)
}
</script>
