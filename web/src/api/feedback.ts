import request from './request'

// ===================== User Feedback API =====================

export const feedbackApi = {
  /** Submit a new feedback */
  create(data: { category: string; title: string; description: string }) {
    return request.post('/user/feedbacks', data) as Promise<any>
  },

  /** Get current user's feedbacks */
  myFeedbacks() {
    return request.get('/user/feedbacks') as Promise<any>
  },
}

// ===================== Admin Feedback API =====================

export const adminFeedbackApi = {
  /** List all feedbacks with optional filters */
  list(params?: { category?: string; status?: string; page?: number; page_size?: number }) {
    return request.get('/admin/feedbacks', { params }) as Promise<any>
  },

  /** Get a single feedback */
  get(id: number) {
    return request.get(`/admin/feedbacks/${id}`) as Promise<any>
  },

  /** Update feedback status / admin reply */
  update(id: number, data: { status?: string; admin_reply?: string }) {
    return request.put(`/admin/feedbacks/${id}`, data) as Promise<any>
  },

  /** Delete a feedback */
  delete(id: number) {
    return request.delete(`/admin/feedbacks/${id}`) as Promise<any>
  },
}
