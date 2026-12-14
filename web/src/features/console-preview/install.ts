import { pricingPreviewData } from '@/features/pricing/preview-data'
import { api } from '@/lib/http-client'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

export function installConsolePreview() {
  const user = {
    id: 1,
    username: 'preview',
    display_name: 'Alphast Preview',
    role: ROLE.USER,
    group: 'default',
    quota: 0,
    used_quota: 0,
    request_count: 0,
  }
  const now = Math.floor(Date.now() / 1000)
  useAuthStore.getState().auth.setBundle({
    user,
    access_token: 'preview-only',
    token_type: 'Bearer',
    access_expires_at: now + 86400,
    session: {
      sid: 'console-preview',
      current: true,
      login_method: 'preview',
      ip: '',
      user_agent: '',
      created_at: now,
      last_active_at: now,
      expires_at: now + 86400,
    },
  })

  const list = { items: [], total: 0, page: 1, page_size: 20 }
  const models = pricingPreviewData.data.map((model) => model.model_name)
  const fixtures: Record<string, unknown> = {
    '/api/setup': { status: true },
    '/api/status': {
      system_name: 'Alphast',
      customer_self_register_enabled: true,
      quota_per_unit: 500000,
      display_in_currency: true,
    },
    '/api/user/self': user,
    '/api/user/self/customer': {
      customer: null,
      role: '',
      workspaces: [],
      is_admin: false,
      current_workspace_id: 0,
    },
    '/api/user/models': models,
    '/api/user/self/models': models,
    '/api/user/self/groups': { default: { desc: 'Default', ratio: 1 } },
    '/api/user/topup/info': { pay_methods: [], amount_options: [] },
    '/api/notice': '',
    '/api/token/auto-groups': [],
  }

  api.defaults.adapter = async (config) => {
    const path = (config.url ?? '').split('?')[0].replace(/\/$/, '')
    if (path === '/api/pricing' && config.method === 'get') {
      return {
        config,
        headers: {},
        status: 200,
        statusText: 'OK',
        data: pricingPreviewData,
      }
    }
    const read = config.method === 'get' || config.method === 'head'
    let data = fixtures[path]
    if (data === undefined) {
      if (
        path.startsWith('/api/token') ||
        path.startsWith('/api/log') ||
        path.startsWith('/api/task') ||
        path.includes('/topup/')
      ) {
        data = path.endsWith('/stat') ? { quota: 0, rpm: 0, tpm: 0 } : list
      } else {
        data = []
      }
    }

    return {
      config,
      headers: {},
      status: 200,
      statusText: 'OK',
      data: read
        ? { success: true, data }
        : {
            success: false,
            message: 'Live actions are unavailable in this preview.',
          },
    }
  }
}
