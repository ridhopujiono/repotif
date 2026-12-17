import { apiFetch, apiFetchPaginated, buildQuery } from './client'
import type {
  Announcement,
  Course,
  PaginationMeta,
  Prodi,
  User,
  UserRole,
} from '../types/api'

export const adminApi = {
  // Prodi
  createProdi(payload: { code: string; name: string }): Promise<Prodi> {
    return apiFetch<Prodi>('/prodi', { method: 'POST', body: JSON.stringify(payload) })
  },
  updateProdi(id: string, payload: { code: string; name: string }): Promise<Prodi> {
    return apiFetch<Prodi>(`/prodi/${id}`, { method: 'PUT', body: JSON.stringify(payload) })
  },
  deleteProdi(id: string): Promise<{ message: string }> {
    return apiFetch<{ message: string }>(`/prodi/${id}`, { method: 'DELETE' })
  },

  // Courses
  createCourse(payload: {
    prodi_id: string
    code: string
    name: string
    semester: number
  }): Promise<Course> {
    return apiFetch<Course>('/courses', { method: 'POST', body: JSON.stringify(payload) })
  },
  updateCourse(
    id: string,
    payload: { prodi_id: string; code: string; name: string; semester: number },
  ): Promise<Course> {
    return apiFetch<Course>(`/courses/${id}`, { method: 'PUT', body: JSON.stringify(payload) })
  },
  deleteCourse(id: string): Promise<{ message: string }> {
    return apiFetch<{ message: string }>(`/courses/${id}`, { method: 'DELETE' })
  },

  // Announcements
  listAnnouncements(isPublished?: boolean): Promise<Announcement[]> {
    return apiFetch<Announcement[]>(
      `/announcements${buildQuery({ is_published: isPublished })}`,
    )
  },
  createAnnouncement(payload: {
    title: string
    content: string
    is_published: boolean
  }): Promise<Announcement> {
    return apiFetch<Announcement>('/announcements', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
  },
  updateAnnouncement(
    id: string,
    payload: { title: string; content: string; is_published: boolean },
  ): Promise<Announcement> {
    return apiFetch<Announcement>(`/announcements/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    })
  },
  deleteAnnouncement(id: string): Promise<{ message: string }> {
    return apiFetch<{ message: string }>(`/announcements/${id}`, { method: 'DELETE' })
  },

  // Users
  listUsers(params: {
    role?: UserRole | ''
    is_active?: string
    q?: string
    page?: number
    per_page?: number
  }): Promise<{ data: User[]; meta: PaginationMeta }> {
    return apiFetchPaginated<User>(`/users${buildQuery(params)}`)
  },
  createUser(payload: {
    name: string
    email: string
    identifier: string
    password: string
    role: UserRole
    prodi_id?: string | null
    is_active?: boolean
  }): Promise<User> {
    return apiFetch<User>('/users', { method: 'POST', body: JSON.stringify(payload) })
  },
  updateUser(
    id: string,
    payload: {
      name: string
      email: string
      identifier: string
      role: UserRole
      prodi_id?: string | null
    },
  ): Promise<User> {
    return apiFetch<User>(`/users/${id}`, { method: 'PUT', body: JSON.stringify(payload) })
  },
  updateUserStatus(id: string, is_active: boolean): Promise<User> {
    return apiFetch<User>(`/users/${id}/status`, {
      method: 'PATCH',
      body: JSON.stringify({ is_active }),
    })
  },
  resetUserPassword(id: string, new_password: string): Promise<{ message: string }> {
    return apiFetch<{ message: string }>(`/users/${id}/reset-password`, {
      method: 'POST',
      body: JSON.stringify({ new_password }),
    })
  },
}
