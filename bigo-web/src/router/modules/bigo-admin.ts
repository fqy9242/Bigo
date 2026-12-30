import { AppRouteRecord } from '@/types/router'

export const bigoAdminRoutes: AppRouteRecord = {
  path: '/admin',
  name: 'BigoAdmin',
  component: '/index/index',
  meta: {
    title: '配置中心',
    icon: 'ri:settings-3-line',
    roles: ['R_ADMIN', 'R_SUPER']
  },
  children: [
    {
      path: 'dashboard',
      name: 'AdminDashboard',
      component: '/bigo/admin/dashboard',
      meta: {
        title: '管理概览',
        icon: 'ri:dashboard-line',
        keepAlive: true,
        roles: ['R_ADMIN', 'R_SUPER']
      }
    },
    {
      path: 'banks',
      name: 'AdminBanks',
      component: '/bigo/admin/banks',
      meta: {
        title: '题库管理',
        icon: 'ri:stack-line',
        keepAlive: true,
        roles: ['R_ADMIN', 'R_SUPER']
      }
    },
    {
      path: 'questions',
      name: 'AdminQuestions',
      component: '/bigo/admin/questions',
      meta: {
        title: '题目管理',
        icon: 'ri:file-list-3-line',
        keepAlive: true,
        roles: ['R_ADMIN', 'R_SUPER']
      }
    },
    {
      path: 'grading-rules',
      name: 'AdminGradingRules',
      component: '/bigo/admin/grading-rules',
      meta: {
        title: '阅卷规则',
        icon: 'ri:scales-3-line',
        keepAlive: true,
        roles: ['R_ADMIN', 'R_SUPER']
      }
    },
    {
      path: 'drive',
      name: 'AdminDrive',
      component: '/bigo/admin/drive-settings',
      meta: {
        title: '云盘设置',
        icon: 'ri:cloud-line',
        keepAlive: true,
        roles: ['R_ADMIN', 'R_SUPER']
      }
    },
    {
      path: 'ai-settings',
      name: 'AdminAISettings',
      component: '/bigo/admin/ai-settings',
      meta: {
        title: 'AI 设置',
        icon: 'ri:brain-line',
        keepAlive: true,
        roles: ['R_ADMIN', 'R_SUPER']
      }
    },
    {
      path: 'qq-bot',
      name: 'AdminQQBot',
      component: '/bigo/admin/qq-bot',
      meta: {
        title: 'QQ 机器人',
        icon: 'ri:qq-line',
        roles: ['R_ADMIN', 'R_SUPER']
      }
    },
    {
      path: 'email-settings',
      name: 'AdminEmailSettings',
      component: '/bigo/admin/email-settings',
      meta: {
        title: '邮件设置',
        icon: 'ri:mail-settings-line',
        keepAlive: true,
        roles: ['R_ADMIN', 'R_SUPER']
      }
    },
    {
      path: 'translation-settings',
      name: 'AdminTranslationSettings',
      component: '/bigo/admin/translation-settings',
      meta: {
        title: '翻译设置',
        icon: 'ri:translate-2',
        keepAlive: true,
        roles: ['R_ADMIN', 'R_SUPER']
      }
    },
    {
      path: 'shortcut-settings',
      name: 'AdminShortcutSettings',
      component: '/bigo/admin/shortcut-settings',
      meta: {
        title: '快捷键配置',
        icon: 'ri:keyboard-box-line',
        keepAlive: true,
        roles: ['R_ADMIN', 'R_SUPER']
      }
    }
  ]
}
