// @vitest-environment happy-dom
import { afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createRouter, createMemoryHistory } from 'vue-router'
import { createVuetify } from 'vuetify'
import * as components from 'vuetify/components'
import * as directives from 'vuetify/directives'
import { createI18n } from 'vue-i18n'
import viMessages from '../i18n/vi'
import { instantToWallMinute, outputTuple, wallMinuteToInstant } from '../utils/outputSchedule'
import JobCreate from '../views/Jobs/JobCreate.vue'
import JobEdit from '../views/Jobs/JobEdit.vue'

const get = vi.fn(); const post = vi.fn(); const put = vi.fn()
vi.mock('../api', () => ({ default: { get: (...args: unknown[]) => get(...args), post: (...args: unknown[]) => post(...args), put: (...args: unknown[]) => put(...args) } }))
const g = globalThis as unknown as { visualViewport?: unknown }
g.visualViewport ??= { width: 1280, height: 800, offsetLeft: 0, offsetTop: 0, pageLeft: 0, pageTop: 0, scale: 1, addEventListener() {}, removeEventListener() {} }
const wrappers: Array<{ unmount: () => void }> = []
let zone: string | null = 'Asia/Ho_Chi_Minh'
let job: Record<string, unknown> = {}
async function screen(component: any, edit = false) {
  const pinia = createPinia(); setActivePinia(pinia)
  get.mockImplementation((url: string) => Promise.resolve({ data: url === '/tenants/t1' ? { output_timezone: zone } : job }))
  post.mockResolvedValue({ data: {} }); put.mockResolvedValue({ data: {} })
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: edit ? '/:tenantId/jobs/:jobId/edit' : '/:tenantId/jobs/new', component }, { path: '/:path(.*)*', component: { template: '<div />' } }] })
  await router.push(edit ? '/t1/jobs/j1/edit' : '/t1/jobs/new'); await router.isReady()
  const w = mount(component, { global: { plugins: [pinia, router, createVuetify({ components, directives }), createI18n({ legacy: false, locale: 'vi', messages: { vi: viMessages } })] } })
  wrappers.push(w); await flushPromises(); return w
}
afterEach(() => { wrappers.splice(0).forEach(w => w.unmount()); get.mockReset(); post.mockReset(); put.mockReset(); zone = 'Asia/Ho_Chi_Minh'; job = {} })

describe('output schedule', () => {
  it('create_one_time_workspace_zone', async () => {
    const w = await screen(JobCreate); const vm = w.vm as any
    Object.assign(vm.form, { output_schedule: 'scheduled', output_at: '2027-02-03T09:15' })
    await vm.submitJob(); expect(post.mock.calls[0][1]).toMatchObject({ output_schedule: 'scheduled', output_at: '2027-02-03T02:15:00.000Z', output_cron: '' })
  })
  it('edit_reload_one_time', async () => {
    job = { name: 'Existing', input_channel_ids: '[]', outputs: '[]', output_schedule: 'scheduled', output_at: '2027-02-03T02:15:00Z' }
    const w = await screen(JobEdit, true); const vm = w.vm as any
    expect(vm.form.output_at).toBe('2027-02-03T09:15')
    vm.openPanels = ['schedule']; await flushPromises()
    expect((w.find('input[type="datetime-local"]').element as HTMLInputElement).value).toBe('2027-02-03T09:15')
    await vm.saveJob()
    expect(put.mock.calls[0][1]).not.toHaveProperty('output_at')
  })
  it('midnight_and_custom_cron_preserved', async () => {
    expect(instantToWallMinute('2027-02-02T17:00:00Z', zone)).toBe('2027-02-03T00:00')
    job = { name: 'Existing', input_channel_ids: '[]', outputs: '[]', output_schedule: 'cron', output_cron: '15 1,13 * * 1-5' }
    const w = await screen(JobEdit, true); const vm = w.vm as any
    expect(vm.form.output_cron).toBe('15 1,13 * * 1-5'); await vm.saveJob(); expect(put.mock.calls[0][1]).not.toHaveProperty('output_cron')
  })
  it('dst_gap_and_overlap_rejected', () => {
    expect(wallMinuteToInstant('2027-03-14T02:30', 'America/New_York')).toBeNull()
    expect(wallMinuteToInstant('2027-11-07T01:30', 'America/New_York')).toBeNull()
    expect(wallMinuteToInstant('2027-02-30T01:30', 'America/New_York')).toBeNull()
  })
  it('all_modes_canonical_fields', async () => {
    expect(outputTuple('none', '0 1 * * *', '2027-01-01T01:00', zone)).toEqual({ output_schedule: 'none', output_cron: '', output_at: null })
    expect(outputTuple('instant', 'x', '', zone)).toEqual({ output_schedule: 'instant', output_cron: '', output_at: null })
    expect(outputTuple('cron', '15 1,13 * JAN MON-FRI', '', zone)).toEqual({ output_schedule: 'cron', output_cron: '15 1,13 * JAN MON-FRI', output_at: null })
    expect(outputTuple('cron', '? 1 * * *', '', zone)?.output_cron).toBe('? 1 * * *')
    expect(outputTuple('cron', '61 1 * * *', '', zone)).toBeNull()
    expect(outputTuple('cron', '0 1 * * *', '', null)).toBeNull()
    expect(outputTuple('scheduled', '', '2027-02-03T09:15', zone)?.output_at).toBe('2027-02-03T02:15:00.000Z')
    job = { name: 'Existing', input_channel_ids: '[]', outputs: '[]', output_schedule: 'instant' }
    const w = await screen(JobEdit, true); const vm = w.vm as any
    Object.assign(vm.form, { output_schedule: 'cron', output_cron: '0 1 31 2 *' })
    put.mockRejectedValueOnce({ response: { status: 400, data: { error: 'invalid_output_schedule' } } })
    await vm.saveJob(); await flushPromises()
    expect(w.text()).toContain(viMessages.output_schedule_invalid); expect(vm.saveConflict).toBe(false)
  })
  it('timezone_unavailable_no_guess', async () => {
    zone = null; const w = await screen(JobCreate); const vm = w.vm as any
    Object.assign(vm.form, { output_schedule: 'scheduled', output_at: '2027-02-03T09:15' }); await vm.submitJob(); expect(post).not.toHaveBeenCalled()
    job = { name: 'Existing', input_channel_ids: '[]', outputs: '[]', output_schedule: 'scheduled', output_at: '2027-02-03T02:15:00Z' }
    const edit = await screen(JobEdit, true); await (edit.vm as any).saveJob(); expect(put.mock.calls[0][1]).not.toHaveProperty('output_at')
  })
  it('analysis_fields_unchanged', async () => {
    const w = await screen(JobCreate); const vm = w.vm as any
    Object.assign(vm.form, { schedule_type: 'cron', schedule_cron: '0 7 * * *', output_schedule: 'none' }); await vm.submitJob()
    expect(post.mock.calls[0][1]).toMatchObject({ schedule_type: 'cron', schedule_cron: '0 7 * * *', output_schedule: 'none' })
    job = { name: 'Existing', input_channel_ids: '[]', outputs: '[]', schedule_type: 'cron', schedule_cron: '0 7 * * *', output_schedule: 'instant' }
    const edit = await screen(JobEdit, true); const editVm = edit.vm as any
    editVm.form.output_schedule = 'none'; await editVm.saveJob()
    expect(put.mock.calls[0][1]).toMatchObject({ output_schedule: 'none' })
    expect(put.mock.calls[0][1]).not.toHaveProperty('schedule_type')
    expect(put.mock.calls[0][1]).not.toHaveProperty('schedule_cron')
  })
  it('stale_f01_output_version_still_conflicts', async () => {
    job = { name: 'Existing', input_channel_ids: '[]', outputs: '[]', outputs_version: 'old', output_schedule: 'instant' }
    const w = await screen(JobEdit, true); const vm = w.vm as any
    vm.form.outputs_dirty = true; put.mockRejectedValueOnce({ response: { status: 409 } }); await vm.saveJob()
    expect(put.mock.calls[0][1].outputs_version).toBe('old'); expect(vm.saveConflict).toBe(true)
  })
})
