// @vitest-environment happy-dom
// Synthetic HTTP/UI checks only; no AI governance behavior is asserted.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createI18n } from 'vue-i18n'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createMemoryHistory } from 'vue-router'
import viMessages from '../i18n/vi'
import enMessages from '../i18n/en'
import { lightColors } from '../styles/tokens'
import Dashboard from '../views/Dashboard.vue'

const get = vi.fn(), post = vi.fn(), del = vi.fn()
vi.mock('../api', () => ({ default: { get: (...args: unknown[]) => get(...args), post: (...args: unknown[]) => post(...args), delete: (...args: unknown[]) => del(...args) } }))
const g = globalThis as unknown as { visualViewport?: unknown }
g.visualViewport ??= { width: 1280, height: 800, offsetLeft: 0, offsetTop: 0, pageLeft: 0, pageTop: 0, scale: 1, addEventListener() {}, removeEventListener() {} }
const a = 'a'.repeat(64), b = 'b'.repeat(64)
let status: Record<string, unknown>
let role = 'owner'
const mounted: VueWrapper[] = []
async function setup() {
  const pinia = createPinia(); setActivePinia(pinia)
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:tenantId/dashboard', component: Dashboard }] })
  await router.push('/t1/dashboard'); await router.isReady()
  const w = mount(Dashboard, { attachTo: document.body, global: { plugins: [pinia, router, createVuetify({ components, directives, theme: { themes: { light: { colors: lightColors } } } }), createI18n({ legacy: false, locale: 'vi', fallbackLocale: 'en', messages: { vi: viMessages, en: enMessages } })] } })
  mounted.push(w); await flushPromises(); await flushPromises(); return { w, router }
}
async function openDialog(w: VueWrapper) {
  await w.find('[data-testid="demo-reset-open"]').trigger('click'); await flushPromises()
  expect(document.body.querySelector('[data-testid="demo-reset-confirm"]')).not.toBeNull()
}
async function confirm() {
  ;(document.body.querySelector('[data-testid="demo-reset-confirm"]') as HTMLElement).click()
  await flushPromises(); await flushPromises()
}
beforeEach(() => {
  get.mockReset(); post.mockReset(); del.mockReset(); role = 'owner'
  status = { has_data: true, is_demo: true, reset_state: 'ready', reset_witness: a }
  get.mockImplementation((url: string) => {
    if (url.endsWith('/demo/status')) return Promise.resolve({ data: { ...status } })
    if (url.endsWith('/me')) return Promise.resolve({ data: { role, permissions: '{}' } })
    return Promise.resolve({ data: {} })
  })
  post.mockResolvedValue({ data: {} }); del.mockResolvedValue({ data: { status: 'reset' } })
})
afterEach(() => { mounted.splice(0).forEach(w => w.unmount()); document.body.innerHTML = '' })

describe('safe demo reset dashboard', () => {
  it('confirms the import scope and sends the quoted witness on success', async () => {
    const { w } = await setup(); await openDialog(w)
    expect(document.body.textContent).toContain(viMessages.demo_reset_confirmation)
    await confirm()
    expect(del).toHaveBeenCalledTimes(1)
    expect(del).toHaveBeenCalledWith('/tenants/t1/demo/reset', { headers: { 'If-Match': `"${a}"` } })
    expect(w.find('[data-testid="demo-notice"]').text()).toBe(viMessages.demo_reset_done)
  })
  it('keeps the original witness when status changes while the dialog is open', async () => {
    const { w } = await setup(); await openDialog(w)
    status = { has_data: true, is_demo: true, reset_state: 'ready', reset_witness: b }
    await (w.vm as any).loadDemoStatus(); await flushPromises()
    del.mockRejectedValueOnce({ response: { status: 409, data: { error: 'demo_reset_conflict' } } })
    await confirm()
    expect(del.mock.calls[0][1].headers['If-Match']).toBe(`"${a}"`)
    expect(del).toHaveBeenCalledTimes(1)
    expect(w.find('[data-testid="demo-notice"]').text()).toBe(viMessages.demo_reset_conflict)
  })
  it('does not offer destructive action for unavailable provenance or malformed witness', async () => {
    status = { has_data: true, is_demo: true, reset_state: 'provenance_unavailable' }
    const { w } = await setup()
    expect(w.find('[data-testid="demo-unavailable"]').text()).toBe(viMessages.demo_provenance_unavailable)
    expect(w.find('[data-testid="demo-reset-open"]').exists()).toBe(false)
    status = { has_data: true, is_demo: true, reset_state: 'ready', reset_witness: 'invalid' }
    await (w.vm as any).loadDemoStatus(); await flushPromises()
    expect(w.find('[data-testid="demo-reset-open"]').exists()).toBe(false)
    expect(del).not.toHaveBeenCalled()
  })
  it('shows a generic failure for a failed reset and handles an already-absent response', async () => {
    const { w } = await setup(); await openDialog(w)
    del.mockRejectedValueOnce({ response: { status: 500, data: { error: 'internal detail' } } })
    await confirm(); expect(w.find('[data-testid="demo-notice"]').text()).toBe(viMessages.demo_reset_failed)
    expect(w.text()).not.toContain('internal detail')
    await openDialog(w); del.mockResolvedValueOnce({ data: { status: 'already_absent' } })
    await confirm(); expect(w.find('[data-testid="demo-notice"]').text()).toBe(viMessages.demo_reset_done)
  })
  it('invalidates a canceled snapshot even if the retained button is clicked', async () => {
    const { w } = await setup(); await openDialog(w)
    const retained = document.body.querySelector('[data-testid="demo-reset-confirm"]') as HTMLButtonElement
    ;(document.body.querySelector('[data-testid="demo-reset-cancel"]') as HTMLElement).click(); await flushPromises()
    expect(retained.disabled).toBe(true)
    retained.click(); await (w.vm as any).resetDemo(); await flushPromises()
    expect(del).not.toHaveBeenCalled()
  })
  it('invalidates an open confirmation on workspace change before any request', async () => {
    const { w, router } = await setup(); await openDialog(w)
    const retained = document.body.querySelector('[data-testid="demo-reset-confirm"]') as HTMLButtonElement
    status = { has_data: false, is_demo: false, reset_state: 'none' }
    await router.push('/t2/dashboard'); await flushPromises()
    expect(retained.disabled).toBe(true)
    retained.click(); await (w.vm as any).resetDemo(); await flushPromises()
    expect(del).not.toHaveBeenCalled()
  })
  it('does not show or allow import and reset actions to a member', async () => {
    role = 'member'
    const { w } = await setup()
    expect(w.find('[data-testid="demo-reset-open"]').exists()).toBe(false)
    await (w.vm as any).openResetDialog(); await (w.vm as any).resetDemo(); await (w.vm as any).importDemo()
    expect(del).not.toHaveBeenCalled(); expect(post).not.toHaveBeenCalled()
  })
  it('drops a pending reset result after changing workspace', async () => {
    let reject!: (reason: unknown) => void
    del.mockReturnValueOnce(new Promise((_resolve, r) => { reject = r }))
    const { w, router } = await setup(); await openDialog(w)
    ;(document.body.querySelector('[data-testid="demo-reset-confirm"]') as HTMLElement).click(); await flushPromises()
    status = { has_data: false, is_demo: false, reset_state: 'none' }
    await router.push('/t2/dashboard'); await flushPromises()
    reject({ response: { status: 409 } }); await flushPromises()
    expect(w.find('[data-testid="demo-notice"]').exists()).toBe(false)
    expect(w.find('[data-testid="demo-import"]').exists()).toBe(true)
    const retained = document.body.querySelector('[data-testid="demo-reset-confirm"]') as HTMLButtonElement | null
    if (retained) { expect(retained.disabled).toBe(true); retained.click() }
    await (w.vm as any).resetDemo(); await flushPromises()
    expect(del).toHaveBeenCalledTimes(1)
  })
})
