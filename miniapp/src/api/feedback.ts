import http from './request'

export interface Feedback {
  id: number
  user_id: number
  username: string
  category: string
  title: string
  description: string
  status: 'pending' | 'processing' | 'resolved' | 'closed'
  admin_reply: string
  created_at: string
  updated_at: string
}

export const feedbackApi = {
  /** 提交反馈 */
  create(data: { category: string; title: string; description: string }) {
    return http.post<Feedback>('/user/feedbacks', data)
  },

  /** 我的反馈列表 */
  myFeedbacks() {
    return http.get<Feedback[]>('/user/feedbacks')
  },
}
