import type { SupervisorStatus } from '@/shared/api/types'
import { fireEvent, screen, waitFor } from '@testing-library/react'
import { mockApi, renderWithClient } from '@/test/render'
import { SupervisorCard } from './supervisor-card'

const supervised: SupervisorStatus = {
  supervised: true,
  version: 'v0.1.1',
  status: 'running',
  current: '0.1.1',
  last_good: '0.1.0',
  available: '0.1.2',
  has_update: true,
  hold: false,
  channel: 'stable',
  last_check: '2026-09-16T00:00:00Z',
  history: [{ version: '0.1.1', at: '2026-09-15T00:00:00Z', result: 'good' }],
}

describe('supervisorCard', () => {
  afterEach(() => vi.restoreAllMocks())

  it('shows lode state and asks lode to upgrade', async () => {
    const api = mockApi({
      'GET /v1/supervisor': () => supervised,
      'POST /v1/supervisor/upgrade': () => ({ ...supervised, status: 'updating', target: '0.1.2' }),
    })
    renderWithClient(<SupervisorCard />)
    expect(await screen.findByText('运行中')).toBeInTheDocument()
    expect(screen.getByText('0.1.1')).toBeInTheDocument()
    expect(screen.getByText('0.1.2')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '升级到 0.1.2' }))
    fireEvent.click(await screen.findByRole('button', { name: '确认' }))
    await waitFor(() => expect(api.calls.some(c => c.method === 'POST' && c.path === '/v1/supervisor/upgrade')).toBe(true))
  })

  it('offers nothing without lode', async () => {
    mockApi({ 'GET /v1/supervisor': () => ({ supervised: false, version: 'v0.1.1', has_update: false, hold: false, history: [] }) })
    renderWithClient(<SupervisorCard />)
    expect(await screen.findByText('v0.1.1')).toBeInTheDocument()
    expect(screen.getByText('当前不由 lode 托管，只显示版本。')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '重启' })).toBeNull()
  })
})
