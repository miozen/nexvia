<template>
  <div class="np-shell">
    <ProxyOverviewView v-if="activeId === 'PRO-01'" :role="role" @switch-tab="(id) => emit('switch-tab', id)" />
    <CoreTunView v-else-if="activeId === 'PRO-02'" :role="role" />
    <SubscriptionsView v-else-if="activeId === 'PRO-03'" :role="role" />
    <NodesView v-else-if="activeId === 'PRO-04'" :role="role" />
    <SelectorsView v-else-if="activeId === 'PRO-05'" :role="role" />
    <ProfilesView v-else-if="activeId === 'PRO-06'" :role="role" />
    <RuleSetsView v-else-if="activeId === 'PRO-07'" :role="role" />
    <DiagnosticsView v-else-if="activeId === 'PRO-09'" :role="role" />
    <NotifyScheduleView v-else-if="activeId === 'PRO-10'" :role="role" />
    <ProxyOverviewView v-else :role="role" @switch-tab="(id) => emit('switch-tab', id)" />
  </div>
</template>

<script setup lang="ts">
import CoreTunView from './views/CoreTunView.vue'
import DiagnosticsView from './views/DiagnosticsView.vue'
import NodesView from './views/NodesView.vue'
import NotifyScheduleView from './views/NotifyScheduleView.vue'
import ProfilesView from './views/ProfilesView.vue'
import ProxyOverviewView from './views/ProxyOverviewView.vue'
import RuleSetsView from './views/RuleSetsView.vue'
import SelectorsView from './views/SelectorsView.vue'
import SubscriptionsView from './views/SubscriptionsView.vue'

defineProps<{
  activeId: string
  contractVersion: string
  role?: string
}>()

const emit = defineEmits<{
  (e: 'switch-tab', id: string): void
}>()
</script>
