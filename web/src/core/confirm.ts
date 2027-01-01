import { ElMessageBox } from 'element-plus/es/components/message-box/index'

export interface DangerConfirmOptions {
  title: string
  message: string
  confirmText?: string
  cancelText?: string
}

/**
 * Standardized independent confirmation dialog for destructive or high-risk actions (C16 / UI-G09).
 * Returns true if confirmed, false if cancelled.
 */
export async function confirmDanger(opts: DangerConfirmOptions): Promise<boolean> {
  try {
    await ElMessageBox.confirm(opts.message, opts.title, {
      type: 'warning',
      confirmButtonText: opts.confirmText || '确认删除',
      cancelButtonText: opts.cancelText || '取消',
      confirmButtonClass: 'el-button--danger',
      closeOnClickModal: false,
      closeOnPressEscape: true,
      autofocus: false,
    })
    return true
  } catch {
    return false
  }
}

export async function confirmUnsavedLeave(message = '当前表单有未保存的更改，离开将丢失已编辑内容，是否确认放弃？'): Promise<boolean> {
  try {
    await ElMessageBox.confirm(message, '未保存更改确认', {
      type: 'warning',
      confirmButtonText: '放弃更改',
      cancelButtonText: '继续编辑',
      closeOnClickModal: false,
    })
    return true
  } catch {
    return false
  }
}
