import { describe, expect, it } from 'vitest'
import type { ServiceApplication } from './index'

describe('idea serviceApplication contract', () => {
  it('keeps visibility explicit', () => {
    const serviceApplication: ServiceApplication = { id: '1', serviceDesk_id: 'w', title: 'Boss', body: '', type: 'mechanic', visibility: 'private', status: 'draft', priority: 5, tags: [], creator_id: 'u', updated_at: new Date(0).toISOString() }
    expect(serviceApplication.visibility).toBe('private')
  })
})
