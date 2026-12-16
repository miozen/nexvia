import { createApp, defineComponent, h, ref } from 'vue'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import '../../styles/theme.css'
import OmniaWorkspace from './OmniaWorkspace.vue'

const tabs = [
  { id: 'PRO-01', label: '概览' },
  { id: 'PRO-02', label: '核心与面板' },
  { id: 'PRO-03', label: '订阅管理' },
  { id: 'PRO-04', label: '节点管理' },
  { id: 'PRO-05', label: '策略组' },
  { id: 'PRO-06', label: 'Profile' },
  { id: 'PRO-07', label: '规则集' },
  { id: 'PRO-08', label: '代理 DNS' },
  { id: 'PRO-09', label: '诊断与连接' },
  { id: 'PRO-10', label: '通知与调度' },
]

const StandaloneShell = defineComponent({
  name: 'NexProxyStandaloneShell',
  setup() {
    const activeId = ref('PRO-01')
    const uiVer = (import.meta as any).env?.VITE_NEXPROXY_VERSION || '1.0.0-1'
    return () =>
      h('div', { style: 'max-width: 1200px; margin: 0 auto; padding: 16px; font-family: system-ui, sans-serif;' }, [
        h('div', { style: 'display:flex; justify-content:space-between; align-items:center; margin-bottom:14px; border-bottom:1px solid #e5e7eb; padding-bottom:10px;' }, [
          h('strong', { style: 'font-size:18px;' }, `NexProxy 独立业务界面 (${uiVer})`),
          h('span', { style: 'font-size:12px; color:#6b7280;' }, 'D99 独立前端产物 · 零核心重编升级'),
        ]),
        h('div', { style: 'display:flex; gap:6px; flex-wrap:wrap; margin-bottom:14px;' },
          tabs.map((t) =>
            h('button', {
              key: t.id,
              onClick: () => { activeId.value = t.id },
              style: `padding:6px 12px; border-radius:6px; border:1px solid #d1d5db; cursor:pointer; background:${activeId.value === t.id ? '#2563eb' : '#fff'}; color:${activeId.value === t.id ? '#fff' : '#111827'};`,
            }, t.label)
          )
        ),
        h(OmniaWorkspace, { activeId: activeId.value, contractVersion: '1.0.0', role: 'superadmin' }),
      ])
  },
})

createApp(StandaloneShell).use(ElementPlus).mount('#nexproxy-app')
