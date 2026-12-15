<template>
  <el-card shadow="never">
    <template #header>
      <div style="display: flex; justify-content: space-between; align-items: center;">
        <span>Omnia 独立代理组件（{{ activeId }}）</span>
        <el-tag :type="installed ? 'success' : 'info'">
          {{ installed ? '已安装（独立运行）' : '未安装（可选组件）' }}
        </el-tag>
      </div>
    </template>
    <el-alert
      v-if="!installed"
      title="Omnia 未安装 — Nexvia 基础网络与安全功能保持完全独立运行"
      type="info"
      :closable="false"
      description="请前往「系统管理 → 组件管理中心」从本地 ISO 组件仓或官方源按需安装代理服务组件，并选择 sing-box 最新稳定版（推荐）或测试版。"
    />
    <OmniaWorkspace
      v-else
      :active-id="activeId"
      :contract-version="contractVersion"
      :role="role"
    />
  </el-card>
</template>

<script setup lang="ts">
import OmniaWorkspace from './OmniaWorkspace.vue'

defineProps<{
  activeId: string
  installed: boolean
  contractVersion: string
  role?: string
}>()
</script>
