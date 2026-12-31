import { createApp, defineComponent, h, onMounted, ref } from 'vue'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
import '../../styles/theme.css'
import { apiRequest, setCSRFToken, type SessionInfo } from '../../core/api'
import NexProxyShell from './NexProxyShell.vue'

const tabs = [
  { id: 'PRO-01', label: '概览' },
  { id: 'PRO-02', label: '核心与 TUN' },
  { id: 'PRO-03', label: '订阅管理' },
  { id: 'PRO-04', label: '节点管理' },
  { id: 'PRO-05', label: '策略组' },
  { id: 'PRO-06', label: 'Profile' },
  { id: 'PRO-07', label: '规则集' },
  { id: 'PRO-08', label: '代理 DNS' },
  { id: 'PRO-09', label: '诊断与连接' },
  { id: 'PRO-10', label: '通知与调度' },
]

const validTabIds = new Set(tabs.map((t) => t.id))

const StandaloneApp = defineComponent({
  name: 'NexProxyStandaloneApp',
  setup() {
    const params = new URLSearchParams(window.location.search)
    const initialTab = params.get('tab') || 'PRO-01'
    const activeId = ref(validTabIds.has(initialTab) ? initialTab : 'PRO-01')
    const uiVer = (import.meta as any).env?.VITE_NEXPROXY_VERSION || '1.0.0-1'
    const role = ref<'superadmin' | 'operator' | 'readonly'>('readonly')
    const sessionReady = ref(false)
    const authError = ref('')

    onMounted(async () => {
      try {
        const me = await apiRequest<SessionInfo>('/api/v1/auth/me')
        role.value = me.role || 'readonly'
        if (me.csrf_token) {
          setCSRFToken(me.csrf_token)
        }
        sessionReady.value = true
      } catch (e: any) {
        authError.value = e?.message || '未登录或会话已失效，请先登录 NexVia 管理后台'
      }
    })

    return () =>
      h('div', { style: 'max-width: 1200px; margin: 0 auto; padding: 16px; font-family: system-ui, sans-serif;' }, [
        h('div', { style: 'display:flex; justify-content:space-between; align-items:center; margin-bottom:14px; border-bottom:1px solid #e5e7eb; padding-bottom:10px;' }, [
          h('strong', { style: 'font-size:18px;' }, `NexProxy 代理服务 (${uiVer})`),
          h('span', { style: 'font-size:12px; color:#6b7280;' }, `独立业务前端 · 当前角色：${role.value}`),
        ]),
        authError.value
          ? h('div', { style: 'padding:12px; border:1px solid #fca5a5; background:#fef2f2; color:#991b1b; border-radius:6px;' }, [
              authError.value,
              h('a', { href: '/', style: 'margin-left:10px; color:#2563eb;' }, '返回 NexVia 登录'),
            ])
          : !sessionReady.value
            ? h('div', { style: 'padding:16px; color:#6b7280;' }, '正在校验 NexVia 会话与权限...')
            : h('div', [
                h('div', { style: 'display:flex; gap:6px; flex-wrap:wrap; margin-bottom:14px;' },
                  tabs.map((t) =>
                    h('button', {
                      key: t.id,
                      onClick: () => { activeId.value = t.id },
                      style: `padding:6px 12px; border-radius:6px; border:1px solid #d1d5db; cursor:pointer; background:${activeId.value === t.id ? '#2563eb' : '#fff'}; color:${activeId.value === t.id ? '#fff' : '#111827'};`,
                    }, t.label)
                  )
                ),
                h(NexProxyShell, {
                  activeId: activeId.value,
                  contractVersion: '1.0.0',
                  role: role.value,
                  'onSwitch-tab': (id: string) => {
                    if (validTabIds.has(id)) activeId.value = id
                  },
                }),
              ]),
      ])
  },
})

createApp(StandaloneApp).use(ElementPlus).mount('#nexproxy-app')
