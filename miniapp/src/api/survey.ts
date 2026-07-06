import http from './request'

export interface Survey {
  id: number
  title: string
  description: string
  status: 'draft' | 'published' | 'closed'
  start_at: string | null
  end_at: string | null
  max_responses: number
  allow_anonymous: boolean
  created_by: number
  created_at: string
}

export interface Question {
  id: number
  survey_id: number
  question_type: 'text' | 'single' | 'multiple' | 'rating' | 'date'
  title: string
  description: string
  options: string
  required: boolean
  sort_order: number
}

export interface SurveyDetail extends Survey {
  questions: Question[]
}

export const surveyApi = {
  /** 可用问卷列表 */
  list() {
    return http.get<Survey[]>('/user/surveys')
  },

  /** 问卷详情（含题目） */
  getDetail(id: number) {
    return http.get<SurveyDetail>(`/user/surveys/${id}`)
  },

  /** 提交问卷答案 */
  submit(data: {
    survey_id: number
    answers: Array<{ question_id: number; answer_text?: string; answer_value?: string }>
  }) {
    return http.post('/user/surveys/submit', data)
  },

  /** 我的问卷回复 */
  myResponses() {
    return http.get('/user/surveys/my-responses')
  },
}
