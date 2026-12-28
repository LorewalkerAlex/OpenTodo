// @vitest-environment happy-dom
import { afterEach, describe, expect, it } from 'vitest'
import { turnClient } from './assistant'

describe('assistant diagnostic client', () => {
  afterEach(() => { delete window.opentodoShell })
  it('reports browser and native shell metadata without methods', () => {
    window.opentodoShell = { bridge: 1, platform: 'android', app: '1.29.0', capabilities: ['reminders'], schema: 2,
      painted: () => { throw new Error('must not call') } }
    const info = turnClient()
    expect(info.user_agent).toBe(navigator.userAgent)
    expect(info.viewport.width).toBe(window.innerWidth)
    expect(info.shell).toEqual({ bridge: 1, platform: 'android', app: '1.29.0', capabilities: ['reminders'], schema: 2 })
    expect(JSON.stringify(info)).not.toContain('painted')
  })
  it('marks an ordinary browser as having no shell', () => {
    expect(turnClient().shell).toBeNull()
  })
})
