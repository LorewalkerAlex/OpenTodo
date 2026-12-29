// @vitest-environment happy-dom
import 'fake-indexeddb/auto'
import { renderToStaticMarkup } from 'react-dom/server'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { openAssistantWith, resetAssistantStatus, setAssistantStatus, type AssistantStatus } from '../lib/assistantStatus'
import { resetSkills } from '../lib/assistantSkills'
import { saveThread } from '../lib/assistant'
import { db } from '../lib/db'
import type { User } from '../lib/types'
import { click, flush, render, waitFor } from '../ui/test-utils'
import { AssistantConsent } from './assistant/AssistantConsent'
import { AssistantPanel } from './assistant/AssistantPanel'
import { AssistantPanelBody, type PanelViewProps } from './assistant/AssistantPanelBody'
import { setFrameOut, setFrameState, type FrameChrome } from './nativeFrame'
import { navigate } from './router'
import { Shell } from './Shell'
import { TabBar } from './TabBar'

const noop = () => {}
const external: AssistantStatus = {
  available: true, enabled: true, external: true, reason: '', provider: 'compatible', provider_label: 'Eureka', model: '', consented: true,
  disclosure_version: 1, fields: [], allow_member_keys: false, own_key_set: false, operator_key_set: true,
}
const user = { id: 'u1', email: 'a@example.com', name: 'Ada', role: 'member', created_at: 0 } as unknown as User
let turns: Record<string, unknown>[] = []

beforeEach(async () => {
  await db.delete()
  await db.open()
  resetAssistantStatus()
  resetSkills([{ id: 'plan-week', name: 'Plan my week', description: 'd', example: 'Plan my week', result: 'changes' }])
  turns = []
  vi.stubGlobal('fetch', vi.fn(async (path: string, init?: RequestInit) => {
    if (path === '/api/v1/me/assistant') return new Response(JSON.stringify(external), { status: 200 })
    if (path === '/api/v1/assistant/skills') return new Response(JSON.stringify({ skills: [{ id: 'plan-week', name: 'Plan my week', description: 'd', example: 'Plan my week', result: 'changes' }] }), { status: 200 })
    if (path === '/api/v1/assistant/turn') {
      turns.push(JSON.parse(String(init?.body)))
      return new Response('event: text\ndata: {"text":"Done."}\n\nevent: done\ndata: {"stop_reason":"end_turn"}\n\n', { status: 200, headers: { 'Content-Type': 'text/event-stream' } })
    }
    return new Response('{}', { status: 404 })
  }))
})

afterEach(() => {
  resetAssistantStatus()
  setFrameState({ available: false, setting: false, hosted: false, insetBottom: 0 })
  setFrameOut(null)
  vi.unstubAllGlobals()
})

describe('the external Eureka surface', () => {
  it('keeps messages and Copy while removing native agent metadata and actions', () => {
    const props: PanelViewProps = {
      status: external, connected: true, messages: [
        { role: 'user', text: 'Hi', at: 1 },
        { role: 'assistant', text: 'Hello.', status: ['Thinking…'], usage: { input: 1, output: 1 }, at: 2 },
      ],
      streaming: null, announce: '', statusAnnounce: '', review: null, result: null, reviewBusy: false, error: null,
      draft: '', consentBusy: false, consentError: null, threads: null, onToggle: noop, onApply: noop, onDiscard: noop, onUndo: noop, onDraft: noop,
      onSend: noop, onStop: noop, onAccept: noop, onPickThread: noop, canRedo: true, onRegenerate: noop, onEditLast: noop,
    }
    const html = renderToStaticMarkup(<AssistantPanelBody {...props} />)
    expect(html).toContain('data-assistant-copy')
    expect(html).not.toContain('data-assistant-regenerate')
    expect(html).not.toContain('data-assistant-edit')
    expect(html).not.toContain('data-assistant-steps')
    expect(html).not.toContain('tokens')
  })

  it('names Eureka and describes actual writes in consent', () => {
    const html = renderToStaticMarkup(<AssistantConsent status={{ ...external, consented: false }} connected busy={false} error={null} onAccept={noop} />)
    expect(html).toContain('Eureka')
    expect(html).toContain('may read and change')
    expect(html).not.toContain('Changes are only proposed')
    expect(html).not.toContain('echo')
  })

  it('sends only the newest user text and correlation metadata', async () => {
    await saveThread({ id: 'old-thread', title: 'Earlier', provider: 'compatible', created_at: Date.now(), updated_at: Date.now(), usage: { input: 0, output: 0 }, messages: [
      { role: 'user', text: 'old question', at: 1 }, { role: 'assistant', text: 'old answer', at: 2 },
    ] })
    const r = await render(<AssistantPanel onClose={noop} context={() => ({ view: 'today', selected: ['task-1'] })} onApplied={noop} />)
    await flush(20)
    openAssistantWith({ text: 'new question', send: true })
    await waitFor(() => turns.length === 1, 'the external turn')
    expect(turns[0].messages).toEqual([{ role: 'user', text: 'new question' }])
    expect(turns[0]).toMatchObject({ thread_id: 'old-thread' })
    expect(turns[0]).not.toHaveProperty('view')
    expect(turns[0]).not.toHaveProperty('selected')
    expect(turns[0]).not.toHaveProperty('skill')
    expect(turns[0]).not.toHaveProperty('workday')
    expect(turns[0]).not.toHaveProperty('open_proposal')
    await r.unmount()
  })
})

describe('Eureka destinations', () => {
  it('puts Eureka in the phone tab bar in place of Projects', async () => {
    setAssistantStatus(external)
    const r = await render(<TabBar route={{ view: 'inbox' }} onSearch={noop} />)
    expect(document.querySelector('[data-tab="ask"]')).not.toBeNull()
    expect(document.querySelector('[data-tab="projects"]')).toBeNull()
    await r.unmount()
  })

  it('reuses the desktop primary destinations and Web chrome in a hosted frame', async () => {
    const reports: FrameChrome[] = []
    setFrameOut({ chrome: (c) => reports.push(c), setting: noop })
    setFrameState({ available: true, setting: true, hosted: true, insetBottom: 64 })
    setAssistantStatus(external)
    navigate({ view: 'inbox' })
    const r = await render(<Shell user={user} onLogout={noop} />)
    await waitFor(() => !!document.querySelector('nav[data-sidebar-primary] [data-destination="ask"]'), 'the desktop Eureka destination')
    const primary = [...document.querySelectorAll('nav[data-sidebar-primary] [data-destination]')].map((el) => el.getAttribute('data-destination'))
    expect(primary).toEqual(['inbox', 'today', 'upcoming', 'anytime', 'day', 'ask'])
    expect(document.querySelector('[data-tab="ask"]')).not.toBeNull()
    expect(reports.at(-1)?.shown).toBe(false)
    await click(document.querySelector('[data-sidebar-more-menu] button[aria-haspopup="menu"]')!)
    await waitFor(() => !!document.querySelector('[role="menu"] [data-menu-label="Views"]'), 'Views in More')
    await r.unmount()
  })
})
