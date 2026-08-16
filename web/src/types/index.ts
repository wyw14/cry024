export type ServiceApplicationVisibility = 'public' | 'serviceDesk' | 'private'
export type ServiceApplicationStatus = 'draft' | 'published' | 'archived'

export interface User { id: string; email: string; display_name: string; role: 'platform_admin' | 'user' }
export interface ServiceApplication {
  id: string
  serviceDesk_id: string
  title: string
  body: string
  type: string
  visibility: ServiceApplicationVisibility
  status: ServiceApplicationStatus
  priority: number
  tags: string[]
  creator_id: string
  updated_at: string
}
export interface Page<T> { items: T[]; page: number; page_size: number }
