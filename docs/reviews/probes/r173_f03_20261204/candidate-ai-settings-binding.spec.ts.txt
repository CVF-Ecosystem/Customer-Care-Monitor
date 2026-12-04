// @vitest-environment happy-dom
// UI-only interaction checks; mocked responses are not governance evidence.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createI18n } from 'vue-i18n'
import { createRouter, createMemoryHistory } from 'vue-router'
import viMessages from '../i18n/vi'
import enMessages from '../i18n/en'

const get = vi.fn(), post = vi.fn(), put = vi.fn()
vi.mock('../api', () => ({ default: { get: (...a: unknown[]) => get(...a), post: (...a: unknown[]) => post(...a), put: (...a: unknown[]) => put(...a) } }))
import Settings from '../views/Settings.vue'

const viewport = globalThis as unknown as { visualViewport?: unknown }
viewport.visualViewport ??= { width: 1280, height: 800, offsetLeft: 0, offsetTop: 0, pageLeft: 0, pageTop: 0, scale: 1, addEventListener() {}, removeEventListener() {} }
let wrapper: VueWrapper | undefined
let keyState = 'ready'
let effectiveBase = 'https://api.openai.com/v1'
let configuredBase = ''
function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason: unknown) => void
  const promise = new Promise<T>((ok, no) => { resolve = ok; reject = no })
  return { promise, resolve, reject }
}
async function setup() {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:tenantId/settings', component: Settings }] })
  await router.push('/t1/settings'); await router.isReady()
  wrapper = mount(Settings, { attachTo: document.body, global: { plugins: [createVuetify({ components, directives }), createI18n({ legacy: false, locale: 'en', messages: { vi: viMessages, en: enMessages } }), router] } })
  await flushPromises(); await flushPromises()
  return { state: (wrapper.vm as any).$.setupState as any, router }
}
describe('AI settings destination binding', () => {
  beforeEach(() => {
    keyState = 'ready'; effectiveBase = 'https://api.openai.com/v1'; configuredBase = ''; get.mockReset(); post.mockReset(); put.mockReset()
    get.mockImplementation((url: string) => {
      if (url.endsWith('/settings')) return Promise.resolve({ data: { settings: { ai_provider: 'openai', ai_model: 'gpt-5', ai_api_key: '••••••••', ai_base_url: configuredBase }, ai_config_revision: 'r1', ai_key_state: keyState, ai_effective_base_url: effectiveBase, tenant: {} } })
      if (url.endsWith('/settings/ai/models')) return Promise.resolve({ data: { models: [], source: 'static', ai_config_revision: 'r1' } })
      return Promise.resolve({ data: { backend: 'local' } })
    })
    put.mockResolvedValue({ data: { ai_config_revision: 'r2', ai_key_state: 'ready', ai_effective_base_url: effectiveBase } })
  })
  afterEach(() => { wrapper?.unmount(); wrapper = undefined; document.body.innerHTML = '' })
  it('retains a key for a model-only save and sends the saved revision', async () => {
    const { state } = await setup()
    state.aiSettings.model = 'gpt-5-mini'
    await state.saveAI()
    expect(put).toHaveBeenCalledWith('/tenants/t1/settings/ai', expect.objectContaining({ api_key: '', expected_revision: 'r1', model: 'gpt-5-mini' }))
  })
  it('requires a new key for a changed destination and for an unbound saved key', async () => {
    const { state } = await setup()
    state.aiSettings.provider = 'gemini'
    await state.saveAI()
    expect(put).not.toHaveBeenCalled()
    expect(state.canUseSavedKey).toBe(false)
    wrapper?.unmount(); wrapper = undefined
    keyState = 'rebind_required'
    const next = await setup()
    await next.state.saveAI()
    expect(put).not.toHaveBeenCalled()
    expect(wrapper!.find('[data-testid="st-key-reentry"]').exists()).toBe(true)
  })
  it('discards old and wrong-revision test and catalog replies', async () => {
    const { state } = await setup()
    const old = deferred<any>()
    post.mockReturnValueOnce(old.promise)
    const pending = state.testKey()
    state.aiSettings.provider = 'gemini'
    state.aiSettings.provider = 'openai'
    old.resolve({ data: { ai_config_revision: 'r1', message: 'unsafe old response' } })
    await pending; await flushPromises()
    expect(wrapper!.text()).not.toContain('unsafe old response')
    state.aiSettings.provider = 'openai'
    post.mockResolvedValueOnce({ data: { ai_config_revision: 'r2', models: [{ id: 'old', title: 'Wrong revision' }] } })
    await state.refreshModelList(); await flushPromises()
    expect(wrapper!.text()).not.toContain('Wrong revision')
  })
  it('does not let an earlier refresh error or finally overwrite a newer result', async () => {
    const { state } = await setup()
    const first = deferred<any>(), second = deferred<any>()
    post.mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise)
    const a = state.refreshModelList(), b = state.refreshModelList()
    first.reject({ response: { data: { ai_config_revision: 'r1', error: 'old_error' } } })
    await a; await flushPromises()
    expect(state.refreshingModels).toBe(true)
    second.resolve({ data: { ai_config_revision: 'r1', models: [{ id: 'new-model', title: 'Current model' }], source: 'remote' } })
    await b; await flushPromises()
    expect(state.fetchedModels).toEqual([{ id: 'new-model', title: 'Current model' }])
    expect(state.refreshingModels).toBe(false)
    expect(state.snackText).not.toContain('old_error')
  })
  it('drops an in-flight response after tenant change and unmount', async () => {
    const { state, router } = await setup()
    const pending = deferred<any>()
    post.mockReturnValueOnce(pending.promise)
    const call = state.testKey()
    await router.push('/t2/settings'); await flushPromises()
    wrapper?.unmount(); wrapper = undefined
    pending.resolve({ data: { ai_config_revision: 'r1', message: 'old tenant response' } })
    await call
    expect(document.body.textContent).not.toContain('old tenant response')
  })
  it.each(['test', 'refresh'])('settles old %s loading on save without touching a newer action', async (kind) => {
    const { state } = await setup()
    state.aiSettings.model = 'gpt-5-mini'
    const old = deferred<any>(), next = deferred<any>()
    post.mockReturnValueOnce(old.promise).mockReturnValueOnce(next.promise)
    const run = () => kind === 'test' ? state.testKey() : state.refreshModelList()
    const flag = kind === 'test' ? 'testingKey' : 'refreshingModels'
    const first = run()
    expect(state[flag]).toBe(true)
    await state.saveAI(); await flushPromises()
    expect(state[flag]).toBe(false)
    const second = run()
    expect(state[flag]).toBe(true)
    old.resolve({ data: { ai_config_revision: 'r1', message: 'old', models: [{ id: 'old', title: 'old' }] } })
    await first; await flushPromises()
    expect(state[flag]).toBe(true)
    next.resolve({ data: { ai_config_revision: 'r2', models: [], source: 'static' } })
    await second; await flushPromises()
    expect(state[flag]).toBe(false)
  })
  it('blocks invalid edited destinations but accepts the equivalent default', async () => {
    const { state } = await setup()
    state.useCustomBaseUrl = true
    for (const value of [
      'https://api.openai.com/v1?x=1', 'https://api.openai.com/v1#x',
      'https://user@api.openai.com/v1', 'https://api.openai.com/v1//x',
      'https://api.openai.com/v1/../x', 'https://api.openai.com/v1/%2fsecret',
      'https://api.openai.com/v1/%25x', 'https://api.openai.com:0/v1',
      'https://api.openai.com/v1\\x', 'not a url',
    ]) {
      state.aiSettings.baseUrl = value
      expect(state.canUseSavedKey, value).toBe(false)
      state.aiSettings.apiKey = 'synthetic-new-key'
      await state.saveAI()
      expect(put, value).not.toHaveBeenCalled()
    }
    state.aiSettings.apiKey = '••••••••'
    state.aiSettings.baseUrl = 'https://api.openai.com:443/v1/'
    expect(state.canUseSavedKey).toBe(true)
    await state.saveAI()
    expect(put).toHaveBeenCalledWith('/tenants/t1/settings/ai', expect.objectContaining({ api_key: '', expected_revision: 'r1' }))
  })
  it('does not save an old form while the next tenant is loading', async () => {
    const { state, router } = await setup()
    const nextTenant = deferred<any>()
    get.mockImplementation((url: string) => url === '/tenants/t2/settings' ? nextTenant.promise : Promise.resolve({ data: { backend: 'local' } }))
    await router.push('/t2/settings'); await flushPromises()
    state.aiSettings.apiKey = 'synthetic-new-key'
    await state.saveAI()
    expect(put).not.toHaveBeenCalled()
    nextTenant.resolve({ data: { settings: {}, ai_config_revision: '', ai_key_state: 'missing', tenant: {} } })
    await flushPromises()
  })
  it('never erases raw empty userinfo or ambiguous authority into the saved identity', async () => {
    const { state } = await setup()
    state.useCustomBaseUrl = true
    for (const value of [
      'https://@api.openai.com/v1', 'https://user@api.openai.com/v1',
      'https://api.openai.com./v1', 'https://api%2eopenai.com/v1',
      'https://api.openai.com/v1/%2fsecret', 'https://api.openai.com/v1//x',
    ]) {
      state.aiSettings.baseUrl = value
      expect(state.canUseSavedKey, value).toBe(false)
      await state.testKey(); await state.refreshModelList()
      expect(post, value).not.toHaveBeenCalled()
    }
    state.aiSettings.baseUrl = 'HTTPS://API.OPENAI.COM:443/v1/'
    expect(state.canUseSavedKey).toBe(true)
  })
  it.each([
    ['https://127.0.0.1/v1', 'https://2130706433/v1'],
    ['https://127.0.0.1/v1', 'https://0177.0.0.1/v1'],
    ['https://bücher.example/v1', 'https://xn--bcher-kva.example/v1'],
    ['https://[::ffff:127.0.0.1]/v1', 'https://127.0.0.1/v1'],
  ])('does not collapse a raw alternate authority into %s', async (saved, alternate) => {
    effectiveBase = saved; configuredBase = saved
    const { state } = await setup()
    expect(state.canUseSavedKey).toBe(true)
    state.aiSettings.baseUrl = alternate
    expect(state.canUseSavedKey).toBe(false)
  })
  it('keeps an exact unusual saved custom address and treats default toggle as changed', async () => {
    effectiveBase = 'https://custom.example/tenant/@team'; configuredBase = effectiveBase
    const { state } = await setup()
    expect(state.canUseSavedKey).toBe(true)
    state.aiSettings.model = 'gpt-5-mini'
    put.mockResolvedValueOnce({ data: { ai_config_revision: 'r2', ai_key_state: 'ready', ai_effective_base_url: effectiveBase } })
    await state.saveAI()
    expect(put).toHaveBeenCalledWith('/tenants/t1/settings/ai', expect.objectContaining({ api_key: '' }))
    state.useCustomBaseUrl = false
    expect(state.canUseSavedKey).toBe(false)
  })
  it('requires fresh input when the server identity is missing, then accepts a guarded saved base', async () => {
    effectiveBase = ''; configuredBase = ''
    const { state } = await setup()
    expect(state.canUseSavedKey).toBe(false)
    await state.saveAI()
    expect(put).not.toHaveBeenCalled()
    state.aiSettings.apiKey = 'synthetic-new-key'
    put.mockResolvedValueOnce({ data: { ai_config_revision: 'r2', ai_key_state: 'ready', ai_effective_base_url: 'https://api.openai.com/v1' } })
    await state.saveAI(); await flushPromises()
    expect(put).toHaveBeenCalledWith('/tenants/t1/settings/ai', expect.objectContaining({ api_key: 'synthetic-new-key' }))
    expect(state.canUseSavedKey).toBe(true)
  })
  it('allows a valid changed custom destination only with explicit new key and uses returned identity', async () => {
    const { state } = await setup()
    state.useCustomBaseUrl = true
    state.aiSettings.baseUrl = 'https://new.example/v1'
    expect(state.canUseSavedKey).toBe(false)
    await state.saveAI()
    expect(put).not.toHaveBeenCalled()
    state.aiSettings.apiKey = 'synthetic-new-key'
    put.mockResolvedValueOnce({ data: { ai_config_revision: 'r2', ai_key_state: 'ready', ai_effective_base_url: 'https://new.example/v1' } })
    await state.saveAI(); await flushPromises()
    expect(put).toHaveBeenCalledWith('/tenants/t1/settings/ai', expect.objectContaining({ base_url: 'https://new.example/v1', api_key: 'synthetic-new-key' }))
    expect(state.canUseSavedKey).toBe(true)
  })
  it('exact_saved_unusual_authority_retains_key', async () => {
    effectiveBase = 'https://svc.123/v1'; configuredBase = effectiveBase
    put.mockResolvedValueOnce({ data: { ai_config_revision: 'r2', ai_key_state: 'ready', ai_effective_base_url: effectiveBase } })
    const { state } = await setup()
    expect(state.canUseSavedKey).toBe(true)
    state.aiSettings.model = 'gpt-5-mini'
    await state.saveAI(); await flushPromises()
    expect(put).toHaveBeenCalledWith('/tenants/t1/settings/ai', expect.objectContaining({ api_key: '', base_url: effectiveBase, model: 'gpt-5-mini', expected_revision: 'r1' }))
    expect(state.savedAI.revision).toBe('r2')
    expect(state.canUseSavedKey).toBe(true)
    expect(wrapper!.get('[data-testid="st-test-key"]').attributes('disabled')).toBeUndefined()
  })
  it('changed_unusual_authority_requires_reentry', async () => {
    effectiveBase = 'https://svc.123/v1'; configuredBase = effectiveBase
    const { state } = await setup()
    expect(state.canUseSavedKey).toBe(true)
    state.aiSettings.baseUrl = 'https://svc.124/v1'
    expect(state.canUseSavedKey).toBe(false)
    await state.saveAI(); expect(put).not.toHaveBeenCalled()
    state.aiSettings.baseUrl = 'https://new.example/v1'
    await state.saveAI(); expect(put).not.toHaveBeenCalled()
    state.aiSettings.apiKey = 'synthetic-new-key'
    put.mockResolvedValueOnce({ data: { ai_config_revision: 'r2', ai_key_state: 'ready', ai_effective_base_url: 'https://new.example/v1' } })
    await state.saveAI(); await flushPromises()
    expect(put).toHaveBeenCalledWith('/tenants/t1/settings/ai', expect.objectContaining({ api_key: 'synthetic-new-key', base_url: 'https://new.example/v1' }))
    expect(state.canUseSavedKey).toBe(true)
  })
  it('uses a friendly conflict message without exposing server text', async () => {
    const { state } = await setup()
    put.mockRejectedValueOnce({ response: { data: { error: 'ai_settings_conflict', message: 'raw-secret-message' } } })
    await state.saveAI(); await flushPromises()
    expect(state.snackText).toContain('Settings have changed')
    expect(state.snackText).not.toContain('raw-secret-message')
  })
})
