<template>
  <el-tabs v-model="activeTab">
    <el-tab-pane label="配置模板" name="template">
      <TemplateView :role="role" />
    </el-tab-pane>
    <el-tab-pane label="订阅管理" name="subscriptions">
      <SubscriptionsView :role="role" />
      <MatrixAndSnapshotPanel :role="role" style="margin-top: 14px" />
    </el-tab-pane>
    <el-tab-pane label="规则集" name="rulesets">
      <RuleSetsView :role="role" />
    </el-tab-pane>
    <el-tab-pane label="面板设置" name="panel">
      <PanelSettingsView :role="role" />
    </el-tab-pane>
  </el-tabs>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import MatrixAndSnapshotPanel from './MatrixAndSnapshotPanel.vue'
import PanelSettingsView from './PanelSettingsView.vue'
import RuleSetsView from './RuleSetsView.vue'
import SubscriptionsView from './SubscriptionsView.vue'
import TemplateView from './TemplateView.vue'

const props = defineProps<{ role?: string; initialTab?: string }>()
const activeTab = ref(props.initialTab || 'template')

watch(
  () => props.initialTab,
  (val) => {
    if (val) activeTab.value = val
  }
)
</script>
