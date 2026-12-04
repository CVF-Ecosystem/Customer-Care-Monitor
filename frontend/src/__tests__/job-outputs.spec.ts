// @vitest-environment happy-dom
import { describe, it, expect, vi, afterEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createMemoryHistory } from 'vue-router'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createI18n } from 'vue-i18n'
import viMessages from '../i18n/vi'
import StepOutput from '../components/JobWizard/StepOutput.vue'
import JobEdit from '../views/Jobs/JobEdit.vue'

const g = globalThis as unknown as { visualViewport?: unknown }
g.visualViewport ??= { width: 1280, height: 800, offsetLeft: 0, offsetTop: 0, pageLeft: 0, pageTop: 0, scale: 1, addEventListener() {}, removeEventListener() {} }

const get = vi.fn()
const put = vi.fn()
const post = vi.fn()
vi.mock('../api', () => ({ default: { get: (...args: unknown[]) => get(...args), put: (...args: unknown[]) => put(...args), post: (...args: unknown[]) => post(...args) } }))
const saved = { id: 'j1', name: 'Existing', input_channel_ids: '[]', outputs_version: 'v1', outputs: JSON.stringify([
  { id: 'one', type: 'telegram', chat_id: 'chat-a', template: 'default', secret_configured: true },
  { id: 'two', type: 'telegram', chat_id: 'chat-b', template: 'default', secret_configured: true },
]) }
const wrappers: Array<{ unmount: () => void }> = []
async function mountAt(component: any, props: Record<string, unknown> = {}) {
  const pinia = createPinia(); setActivePinia(pinia)
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:tenantId/jobs/:jobId/edit', component }] })
  await router.push('/t1/jobs/j1/edit'); await router.isReady()
  const w = mount(component, { props, global: { plugins: [pinia, router, createVuetify({ components, directives }), createI18n({ legacy: false, locale: 'vi', messages: { vi: viMessages } })] } })
  wrappers.push(w); await flushPromises(); return w
}
afterEach(() => { wrappers.splice(0).forEach(w => w.unmount()); get.mockReset(); put.mockReset(); post.mockReset() })

describe('job output credential editing', () => {
  it('loads saved outputs without filling credential fields and retains IDs while editing', async () => {
    const form = { outputs: saved.outputs, output_edit_mode: true, outputs_dirty: false }
    const w = await mountAt(StepOutput, { form, 'onUpdate:form': () => {} })
    expect(w.findAll('[data-testid="output-secret-configured"]')).toHaveLength(2)
    expect(w.findAll('input[type="password"]')).toHaveLength(0)
    expect(w.findAll('[data-testid="jw-output-tested"]')).toHaveLength(0)
    await w.findAll('[data-testid="output-down"]')[0].trigger('click')
    await flushPromises()
    const result = JSON.parse(form.outputs)
    expect(form.outputs_dirty).toBe(true)
    expect(result.map((o: any) => o.id)).toEqual(['two', 'one'])
    expect(result.map((o: any) => o.secret_action)).toEqual(['keep', 'keep'])
    expect(JSON.stringify(result)).not.toContain('bot_token')
  })
  it('shows saved credentials without claiming a saved email was tested', async () => {
    const form = { outputs: JSON.stringify([{ id: 'mail', type: 'email', smtp_host: 'mail.example', smtp_port: 587, smtp_user: 'user', from: 'a@example.test', to: 'b@example.test', secret_configured: true }]), output_edit_mode: true, outputs_dirty: false }
    const w = await mountAt(StepOutput, { form, 'onUpdate:form': () => {} })
    expect(w.find('[data-testid="output-secret-configured"]').exists()).toBe(true)
    expect(w.find('[data-testid="jw-output-tested"]').exists()).toBe(false)
    expect(w.find('[data-testid="jw-email-unsupported"]').exists()).toBe(true)
  })
  it('clears the conflict after retry and saves changes against the refreshed version', async () => {
    let reads = 0
    get.mockImplementation((url: string) => Promise.resolve({ data: url === '/tenants/t1' ? { output_timezone: 'Asia/Ho_Chi_Minh' } : { ...saved, outputs_version: ++reads === 1 ? 'v1' : 'v2' } }))
    put.mockRejectedValueOnce({ response: { status: 409 } }).mockResolvedValueOnce({ data: {} })
    const w = await mountAt(JobEdit)
    const vm = w.vm as any
    vm.form.outputs_dirty = true
    await w.find('[data-testid="jw-save"]').trigger('click'); await flushPromises()
    expect(w.find('[data-testid="jw-save-error"]').text()).toContain(viMessages.jw_output_conflict)
    await w.find('[data-testid="jw-save-error"] button').trigger('click'); await flushPromises()
    expect(w.find('[data-testid="jw-save-error"]').exists()).toBe(false)
    expect(vm.form.outputs_version).toBe('v2')
    vm.form.outputs_dirty = true
    vm.form.outputs = JSON.stringify([{ id: 'two', type: 'telegram', chat_id: 'updated', secret_configured: true, secret_action: 'keep' }])
    await w.find('[data-testid="jw-save"]').trigger('click'); await flushPromises()
    expect(put.mock.calls[1][1].outputs_version).toBe('v2')
    expect(put.mock.calls[1][1].outputs[0].chat_id).toBe('updated')
  })
  it('normalizes SMTP port and permits an unauthenticated new email output', async () => {
    const form = { outputs: '[]', output_edit_mode: true, outputs_dirty: false }
    const w = await mountAt(StepOutput, { form, 'onUpdate:form': () => {} })
    const vm = w.vm as any
    vm.addOutput()
    Object.assign(vm.outputs[0], { type: 'email', smtp_host: 'mail.example', smtp_port: '587', smtp_user: '', from: 'a@example.test', to: 'b@example.test' })
    await flushPromises()
    const output = JSON.parse(form.outputs)[0]
    expect(output.smtp_port).toBe(587)
    expect(output.secret_action).toBe('clear')
    expect(output).not.toHaveProperty('bot_token')
  })
  it('ignores a delayed send result when the target has changed', async () => {
    let resolve!: () => void
    post.mockReturnValue(new Promise<void>(r => { resolve = r }))
    const form = { outputs: '[]', output_edit_mode: false, outputs_dirty: false, outputs_validated: false }
    const w = await mountAt(StepOutput, { form, 'onUpdate:form': () => {} })
    const vm = w.vm as any
    vm.addOutput(); Object.assign(vm.outputs[0], { bot_token: 'synthetic-token', chat_id: 'old' })
    const pending = vm.testSend(0)
    vm.outputs[0].chat_id = 'new'
    resolve(); await pending; await flushPromises()
    expect(form.outputs_validated).toBe(false)
  })
  it('omits outputs when saving other fields and sends IDs and version for an output change', async () => {
    get.mockImplementation((url: string) => Promise.resolve({ data: url === '/tenants/t1' ? { output_timezone: 'Asia/Ho_Chi_Minh' } : saved })); put.mockResolvedValue({ data: {} })
    const w = await mountAt(JobEdit)
    const vm = w.vm as any
    vm.form.name = 'Changed'; await vm.saveJob(); await flushPromises()
    expect(put.mock.calls[0][1]).not.toHaveProperty('outputs')
    expect(put.mock.calls[0][1]).not.toHaveProperty('outputs_version')
    vm.form.outputs_dirty = true
    vm.form.outputs = JSON.stringify([{ id: 'two', type: 'telegram', chat_id: 'chat-b', secret_configured: true, secret_action: 'keep' }])
    await vm.saveJob(); await flushPromises()
    expect(put.mock.calls[1][1].outputs_version).toBe('v1')
    expect(put.mock.calls[1][1].outputs).toEqual([{ id: 'two', type: 'telegram', chat_id: 'chat-b', secret_action: 'keep' }])
  })
})
