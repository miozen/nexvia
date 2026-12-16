<template>
  <el-dialog
    :model-value="modelValue"
    title="120 秒高风险配置试生效保护"
    width="min(480px, calc(100vw - 24px))"
    :close-on-click-modal="false"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <p style="margin: 0 0 8px">
      新配置已下发至系统试运行。<strong>剩余确认时间：{{ countdown }} 秒</strong>（超时未确认将由独立后端救援看门狗自动回滚至最近有效配置，前端倒计时仅作展示）。
    </p>
    <div class="nx-notice-bar warn" style="margin: 10px 0">
      会话标识：<span class="nx-mono">{{ trialId }}</span> · 管理入口：<span class="nx-mono">{{ entry }}</span>
    </div>
    <el-form label-position="top" size="small" @submit.prevent="submit">
      <el-form-item label="管理员二次认证密码（防失联保护）" required>
        <el-input
          v-model="password"
          type="password"
          show-password
          placeholder="请输入当前登录密码以确认新配置永久生效"
        />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="$emit('update:modelValue', false)">暂不确认（等待自动回滚）</el-button>
      <el-button type="primary" :loading="busy" :disabled="!password" @click="submit">验证密码并确认生效</el-button>
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'

const props = defineProps<{
  modelValue: boolean
  trialId: string
  entry: string
  countdown: number
  busy?: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [val: boolean]
  confirm: [password: string]
}>()

const password = ref('')

watch(
  () => props.modelValue,
  (open) => {
    if (open) password.value = ''
  },
)

function submit() {
  if (!password.value) return
  emit('confirm', password.value)
}
</script>
