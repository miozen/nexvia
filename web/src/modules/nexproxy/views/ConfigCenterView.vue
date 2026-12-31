<template>
  <el-tabs v-model="activeTab">
    <el-tab-pane label="配置模板" name="template">
      <ProfilesView :role="role" />
    </el-tab-pane>
    <el-tab-pane label="订阅管理" name="subscriptions">
      <SubscriptionsView :role="role" />
    </el-tab-pane>
    <el-tab-pane label="规则集" name="rulesets">
      <RuleSetsView :role="role" />
    </el-tab-pane>
    <el-tab-pane label="面板设置" name="panel">
      <CoreTunView :role="role" />
    </el-tab-pane>
  </el-tabs>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import CoreTunView from './CoreTunView.vue'
import ProfilesView from './ProfilesView.vue'
import RuleSetsView from './RuleSetsView.vue'
import SubscriptionsView from './SubscriptionsView.vue'

const props = defineProps<{ role?: string; initialTab?: string }>()
const activeTab = ref(props.initialTab || 'template')

watch(
  () => props.initialTab,
  (val) => {
    if (val) activeTab.value = val
  }
)
</script>
