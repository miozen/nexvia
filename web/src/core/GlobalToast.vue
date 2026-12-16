<template>
  <teleport to="body">
    <div class="nx-toast-portal" aria-live="polite" aria-atomic="false">
      <div
        v-for="item in toastState.visible"
        :key="item.id"
        class="nx-toast-card"
        :class="`nx-toast-${item.level}`"
        role="status"
        tabindex="0"
        @mouseenter="pauseToast(item.id)"
        @mouseleave="resumeToast(item.id)"
        @focusin="pauseToast(item.id)"
        @focusout="resumeToast(item.id)"
      >
        <span class="nx-toast-icon" aria-hidden="true">
          <svg v-if="item.level === 'success'" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
            <circle cx="8" cy="8" r="6.5" /><path d="M5.2 8.2 7.1 10.1 11 6" />
          </svg>
          <svg v-else-if="item.level === 'warning'" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
            <path d="M8 2.2 14.2 13H1.8L8 2.2Z" /><path d="M8 6.3v3.2M8 11.4h.01" />
          </svg>
          <svg v-else-if="item.level === 'error' || item.level === 'critical'" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
            <circle cx="8" cy="8" r="6.5" /><path d="M5.7 5.7 10.3 10.3M10.3 5.7 5.7 10.3" />
          </svg>
          <svg v-else-if="item.level === 'task'" class="nx-toast-spin" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round">
            <path d="M8 2a6 6 0 1 1-5.2 3" />
          </svg>
          <svg v-else viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
            <circle cx="8" cy="8" r="6.5" /><path d="M8 7.2v3.6M8 5.2h.01" />
          </svg>
        </span>

        <div class="nx-toast-body">
          <div class="nx-toast-title-row">
            <span class="nx-toast-title">{{ item.title }}</span>
            <span v-if="item.count > 1" class="nx-toast-count">×{{ item.count }}</span>
          </div>
          <div v-if="item.detail" class="nx-toast-detail">{{ item.detail }}</div>
          <div v-if="item.actionLabel && item.onAction" class="nx-toast-actions">
            <button type="button" class="nx-toast-action-btn" @click="runAction(item)">
              {{ item.actionLabel }}
            </button>
          </div>
        </div>

        <button
          type="button"
          class="nx-toast-close"
          :title="item.level === 'task' ? '隐藏提示（不取消后台任务）' : '关闭提示'"
          aria-label="关闭消息"
          @click="dismissToast(item.id)"
        >
          ×
        </button>
      </div>
    </div>
  </teleport>
</template>

<script setup lang="ts">
import { toastState, pauseToast, resumeToast, dismissToast, type ToastItem } from './notify'

function runAction(item: ToastItem) {
  if (item.onAction) {
    item.onAction()
  }
}
</script>

<style scoped>
.nx-toast-portal {
  position: fixed;
  top: 16px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 4000;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  width: min(520px, calc(100vw - 24px));
  pointer-events: none;
}

.nx-toast-card {
  pointer-events: auto;
  width: 100%;
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 11px 14px;
  border-radius: 8px;
  border: 1px solid #d7e0eb;
  background: #ffffff;
  color: #1e293b;
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.14);
  font-size: 13px;
  line-height: 1.45;
  outline: none;
}

.nx-toast-card:focus-visible {
  box-shadow: 0 0 0 2px #2563eb, 0 8px 24px rgba(15, 23, 42, 0.16);
}

.nx-toast-success { border-color: #b7e4c7; background: #f3fbf6; color: #14532d; }
.nx-toast-info    { border-color: #c7d9f8; background: #f4f8ff; color: #1e3a5f; }
.nx-toast-warning { border-color: #f3d59b; background: #fffaf0; color: #7c4700; }
.nx-toast-error   { border-color: #f4b7b4; background: #fff5f5; color: #991b1b; }
.nx-toast-critical { border-color: #dc2626; background: #fef2f2; color: #7f1d1d; box-shadow: 0 10px 28px rgba(185, 28, 28, 0.22); }
.nx-toast-task    { border-color: #bfdbfe; background: #eff6ff; color: #1e40af; }

.nx-toast-icon {
  width: 16px;
  height: 16px;
  flex: none;
  margin-top: 2px;
}

.nx-toast-icon svg {
  width: 16px;
  height: 16px;
  display: block;
}

.nx-toast-spin {
  animation: nx-toast-rotate 1s linear infinite;
}

@keyframes nx-toast-rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.nx-toast-body {
  flex: 1;
  min-width: 0;
}

.nx-toast-title-row {
  display: flex;
  align-items: center;
  gap: 6px;
  font-weight: 600;
  word-break: break-word;
}

.nx-toast-count {
  font-size: 11px;
  padding: 0 6px;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.1);
  font-weight: 600;
}

.nx-toast-detail {
  margin-top: 3px;
  font-size: 12px;
  opacity: 0.9;
  word-break: break-word;
}

.nx-toast-actions {
  margin-top: 6px;
}

.nx-toast-action-btn {
  border: none;
  background: transparent;
  color: #2563eb;
  font-size: 12px;
  font-weight: 600;
  padding: 0;
  cursor: pointer;
  text-decoration: underline;
}

.nx-toast-close {
  border: none;
  background: transparent;
  color: inherit;
  opacity: 0.65;
  font-size: 17px;
  line-height: 1;
  padding: 0 2px;
  cursor: pointer;
  flex: none;
}

.nx-toast-close:hover {
  opacity: 1;
}
</style>
