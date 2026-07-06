import request from './request'

export const surveyApi = {
  // Admin survey management
  getSurveys(params?: { page?: number; page_size?: number }) {
    return request.get('/admin/surveys', { params }) as Promise<any>
  },
  getSurvey(id: number) {
    return request.get(`/admin/surveys/${id}`) as Promise<any>
  },
  createSurvey(data: any) {
    return request.post('/admin/surveys', data) as Promise<any>
  },
  updateSurvey(id: number, data: any) {
    return request.put(`/admin/surveys/${id}`, data) as Promise<any>
  },
  deleteSurvey(id: number) {
    return request.delete(`/admin/surveys/${id}`) as Promise<any>
  },
  publishSurvey(id: number) {
    return request.post(`/admin/surveys/${id}/publish`) as Promise<any>
  },
  closeSurvey(id: number) {
    return request.post(`/admin/surveys/${id}/close`) as Promise<any>
  },
  getSurveyStats(id: number) {
    return request.get(`/admin/surveys/${id}/stats`) as Promise<any>
  },
  exportSurveyStats(id: number) {
    return request.get(`/admin/surveys/${id}/stats/export`, { responseType: 'blob' }) as Promise<any>
  },

  // Question management
  batchCreateQuestions(data: { survey_id: number; questions: any[] }) {
    return request.post('/admin/questions/batch', data) as Promise<any>
  },
  updateQuestion(id: number, data: any) {
    return request.put(`/admin/questions/${id}`, data) as Promise<any>
  },
  deleteQuestion(id: number) {
    return request.delete(`/admin/questions/${id}`) as Promise<any>
  },
  reorderQuestions(surveyId: number, order: number[]) {
    return request.put(`/admin/surveys/${surveyId}/questions/reorder`, { order }) as Promise<any>
  },
  importQuestions(surveyId: number, file: File) {
    const formData = new FormData()
    formData.append('file', file)
    formData.append('survey_id', String(surveyId))
    return request.post(`/admin/surveys/${surveyId}/import`, formData, {
      headers: { 'Content-Type': 'multipart/form-data' },
    }) as Promise<any>
  },
  downloadImportTemplate() {
    return request.get('/admin/survey-import/template', { responseType: 'blob' }) as Promise<any>
  },

  // Survey templates
  getSurveyTemplates() {
    return request.get('/admin/survey-templates') as Promise<any>
  },
  getSurveyTemplate(templateId: string) {
    return request.get(`/admin/survey-templates/${templateId}`) as Promise<any>
  },
  applySurveyTemplate(templateId: string, data: { title?: string; description?: string }) {
    return request.post(`/admin/survey-templates/${templateId}/apply`, data) as Promise<any>
  },

  // User survey routes
  getAvailableSurveys() {
    return request.get('/user/surveys') as Promise<any>
  },
  getSurveyDetail(id: number) {
    return request.get(`/user/surveys/${id}`) as Promise<any>
  },
  submitSurvey(data: { survey_id: number; answers: any[] }) {
    return request.post('/user/surveys/submit', data) as Promise<any>
  },
  getMyResponses() {
    return request.get('/user/surveys/my-responses') as Promise<any>
  },
}
