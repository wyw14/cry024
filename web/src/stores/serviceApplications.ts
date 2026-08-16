import { defineStore } from 'pinia'
import { api } from '../services/api'
import type { ServiceApplication, Page } from '../types'

export const useServiceApplicationsStore = defineStore('serviceApplications', {
  state: () => ({ items: [] as ServiceApplication[], loading: false, query: '' }),
  actions: {
    async search(serviceDeskID: string) {
      this.loading = true
      try {
        const { data } = await api.get<Page<ServiceApplication>>(`/serviceDesks/${serviceDeskID}/serviceApplications`, { params: { q: this.query, page: 1, page_size: 50 } })
        this.items = data.items
      } finally { this.loading = false }
    },
    async create(serviceDeskID: string, serviceApplication: Pick<ServiceApplication, 'title'|'body'|'type'|'visibility'|'priority'|'tags'>) {
      const { data } = await api.post(`/serviceDesks/${serviceDeskID}/serviceApplications`, serviceApplication, { headers: { 'Idempotency-Key': crypto.randomUUID() } })
      this.items.unshift(data)
    }
  }
})
