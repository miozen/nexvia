<template>
  <el-tabs v-model="activeTab">
    <el-tab-pane label="运行日志" name="logs">
      <LogsMaintenanceView :role="role" />
    </el-tab-pane>
    <el-tab-pane label="内核更新" name="core">
      <CoreUpdateView :role="role" />
    </el-tab-pane>
    <el-tab-pane label="通知设置" name="notify">
      <NotifyScheduleView :role="role" />
    </el-tab-pane>
  </el-tabs>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import CoreUpdateView from './CoreUpdateView.vue'
import LogsMaintenanceView from './LogsMaintenanceView.vue'
import NotifyScheduleView from './NotifyScheduleView.vue'

const props = defineProps<{ role?: string; initialTab?: string }>()
const activeTab = ref(props.initialTab || 'logs')

watch(
  () => props.initialTab,
  (val) => {
    if (val) activeTab.value = val
  }
)
</script>
