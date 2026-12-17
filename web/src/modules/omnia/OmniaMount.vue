<template>
  <div class="omnia-shell">
    <div class="nx-pagehead">
      <div>
        <h1>{{ titleText }}</h1>
        <div class="nx-pagehead-sub">独立可选代理服务模块，拥有独立进程、数据、前端交付与备份生命周期；未安装或停用时基础网络与 DNS 保持自治运行。</div>
      </div>
      <div class="nx-pagehead-actions" style="display:flex; align-items:center; gap:8px;">
        <StatusBadge
          :tone="installed ? 'ok' : 'neutral'"
          :label="installed ? '已安装（独立运行）' : '未安装（可选组件）'"
        />
        <a
          v-if="installed"
          :href="standaloneUrl"
          target="_blank"
          rel="noopener noreferrer"
          class="el-button el-button--small"
        >新窗口打开独立界面</a>
      </div>
    </div>

    <el-card v-if="!installed" shadow="never">
      <div class="nx-notice-bar" style="margin-bottom: 12px">
        <span>ⓘ</span>
        <div>
          <strong>{{ componentLabel }} 当前未安装</strong> — NexVia 基础路由、DHCP、DNS 与防火墙均独立运行，不依赖代理组件。
        </div>
      </div>
      <div style="font-size: 13px; color: var(--nx-muted); margin-bottom: 14px">
        如需使用代理分流、订阅转换与节点管理功能，请前往组件管理中心从本地离线仓或受控源按需安装，并独立选择 sing-box 稳定版（推荐）或测试版核心。
      </div>
      <JumpLink label="前往组件管理中心安装" @click="$emit('navigate', 'SYS-03')" />
    </el-card>

    <!-- D102 方案 A / AUD-P1-009: 官方可信签名 NexProxy 通过受控同源磁盘路由 /app-ui/nexproxy/ 独立承载业务前端，移除核心重复内嵌 -->
    <el-card v-else shadow="never" :body-style="{ padding: '0' }">
      <iframe
        :src="standaloneUrl"
        title="NexProxy 独立业务界面"
        style="width: 100%; min-height: 760px; border: none; display: block;"
      />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import JumpLink from '../../core/JumpLink.vue'
import StatusBadge from '../../core/StatusBadge.vue'

const props = defineProps<{
  activeId: string
  installed: boolean
  displayName?: string
  contractVersion: string
  role?: string
}>()

defineEmits<{
  (e: 'navigate', menuId: string): void
}>()

const pageTitles: Record<string, string> = {
  'PRO-01': '代理概览',
  'PRO-02': '核心与 TUN',
  'PRO-03': '订阅管理',
  'PRO-04': '节点管理',
  'PRO-05': '策略组及分流',
  'PRO-06': 'Profile 管理',
  'PRO-07': '规则集',
  'PRO-08': '代理内部 DNS',
  'PRO-09': '面板与诊断',
  'PRO-10': '通知与调度',
}

const componentLabel = computed(() => (props.displayName || 'NexProxy').trim() || 'NexProxy')
const titleText = computed(() => `${componentLabel.value} · ${pageTitles[props.activeId] || '代理服务'}`)
const standaloneUrl = computed(() => `/app-ui/nexproxy/?tab=${encodeURIComponent(props.activeId || 'PRO-01')}`)
</script>
