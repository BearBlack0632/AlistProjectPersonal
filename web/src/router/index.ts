import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/user/Login.vue'),
    meta: { requiresAuth: false },
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('@/views/user/Register.vue'),
    meta: { requiresAuth: false },
  },
  // Admin routes
  {
    path: '/admin',
    component: () => import('@/layouts/AdminLayout.vue'),
    meta: { requiresAuth: true, requiresAdmin: true },
    children: [
      { path: '', redirect: '/admin/dashboard' },
      { path: 'dashboard', name: 'Dashboard', component: () => import('@/views/admin/Dashboard.vue') },
      { path: 'users', name: 'AdminUsers', component: () => import('@/views/admin/Users.vue') },
      { path: 'folders', name: 'AdminFolders', component: () => import('@/views/admin/Folders.vue') },
      { path: 'codes', name: 'AdminCodes', component: () => import('@/views/admin/Codes.vue') },
      { path: 'storages', name: 'AdminStorages', component: () => import('@/views/admin/Storages.vue') },
      { path: 'monitor', name: 'AdminMonitor', component: () => import('@/views/admin/Monitor.vue') },
      { path: 'logs', name: 'AdminLogs', component: () => import('@/views/admin/Logs.vue') },
      { path: 'settings', name: 'AdminSettings', component: () => import('@/views/admin/Settings.vue') },
      { path: 'surveys', name: 'AdminSurveys', component: () => import('@/views/admin/Surveys.vue') },
      { path: 'surveys/:id/edit', name: 'AdminSurveyEdit', component: () => import('@/views/admin/SurveyEdit.vue') },
      { path: 'surveys/:id/stats', name: 'AdminSurveyStats', component: () => import('@/views/admin/SurveyStats.vue') },
      { path: 'feedbacks', name: 'AdminFeedbacks', component: () => import('@/views/admin/Feedbacks.vue') },
      { path: 'profile', name: 'AdminProfile', component: () => import('@/views/user/Profile.vue') },
    ],
  },
  // User routes
  {
    path: '/',
    component: () => import('@/layouts/UserLayout.vue'),
    meta: { requiresAuth: true },
    children: [
      { path: '', redirect: '/access' },
      { path: 'files', name: 'FileBrowser', component: () => import('@/views/user/FileBrowser.vue') },
      { path: 'files/preview', name: 'FilePreview', component: () => import('@/views/user/FilePreview.vue') },
      { path: 'profile', name: 'Profile', component: () => import('@/views/user/Profile.vue') },
      { path: 'my-logs', name: 'MyLogs', component: () => import('@/views/user/MyLogs.vue') },
      { path: 'access', name: 'AccessCode', component: () => import('@/views/user/AccessCode.vue') },
      { path: 'surveys', name: 'SurveyList', component: () => import('@/views/user/SurveyList.vue') },
      { path: 'surveys/:id/fill', name: 'SurveyFill', component: () => import('@/views/user/SurveyFill.vue') },
      { path: 'feedback', name: 'Feedback', component: () => import('@/views/user/Feedback.vue') },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

// Navigation guard
router.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('token')
  const userStr = localStorage.getItem('user')

  if (to.meta.requiresAuth && !token) {
    next({ name: 'Login', query: { redirect: to.fullPath } })
    return
  }

  if (to.meta.requiresAdmin && userStr) {
    try {
      const user = JSON.parse(userStr)
      if (user.role !== 'admin') {
        next({ name: 'AccessCode' })
        return
      }
    } catch {
      next({ name: 'Login' })
      return
    }
  }

  // Redirect to home if already logged in and accessing login/register
  if ((to.name === 'Login' || to.name === 'Register') && token) {
    next({ name: 'AccessCode' })
    return
  }

  next()
})

export default router
