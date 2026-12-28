import { AppRouteRecord } from '@/types/router'

export const bigoUserRoutes: AppRouteRecord[] = [
  {
    path: '/user-plans',
    name: 'UserPlans',
    component: '/bigo/user/study-plans',
    meta: {
      title: '学习规划',
      icon: 'ri:route-line',
      roles: ['R_USER', 'R_ADMIN', 'R_SUPER']
    }
  },
  {
    path: '/user-security',
    name: 'UserSecurity',
    component: '/bigo/user/security',
    meta: {
      title: '账号与安全',
      icon: 'ri:shield-keyhole-line',
      isHide: true,
      roles: ['R_USER', 'R_ADMIN', 'R_SUPER']
    }
  },
  {
    path: '/user-home',
    name: 'UserHome',
    component: '/bigo/user/home',
    meta: {
      title: '学习概览',
      icon: 'ri:home-5-line',
      keepAlive: true,
      roles: ['R_USER']
    }
  },
  {
    path: '/user-banks',
    name: 'UserBanks',
    component: '/bigo/user/banks',
    meta: {
      title: '我的题库',
      icon: 'ri:book-2-line',
      keepAlive: true,
      roles: ['R_USER']
    }
  },
  {
    path: '/user-question-search',
    name: 'UserQuestionSearch',
    component: '/bigo/user/question-search',
    meta: {
      title: '搜索题目',
      icon: 'ri:search-2-line',
      isHide: true,
      activePath: '/user-banks',
      keepAlive: true,
      roles: ['R_USER']
    }
  },
  {
    path: '/user-import',
    name: 'UserImport',
    component: '/bigo/user/import',
    meta: {
      title: '导入题库',
      icon: 'ri:file-upload-line',
      isHide: true,
      activePath: '/user-banks',
      keepAlive: true,
      roles: ['R_USER']
    }
  },
  {
    path: '/user-questions',
    name: 'UserQuestions',
    component: '/bigo/admin/questions',
    meta: {
      title: '题目管理',
      icon: 'ri:file-list-3-line',
      isHide: true,
      activePath: '/user-banks',
      keepAlive: true,
      roles: ['R_USER']
    }
  },
  {
    path: '/user-wrong-book',
    name: 'UserWrongBook',
    component: '/bigo/user/wrong-book',
    meta: {
      title: '错题本',
      icon: 'ri:error-warning-line',
      keepAlive: true,
      roles: ['R_USER']
    }
  },
  {
    path: '/user-memory-cards',
    name: 'UserMemoryCards',
    component: '/bigo/user/memory-cards',
    meta: {
      title: '记忆卡片',
      icon: 'ri:stack-line',
      isHide: true,
      activePath: '/user-home',
      roles: ['R_USER', 'R_ADMIN', 'R_SUPER']
    }
  },
  {
    path: '/user-daily-notes',
    name: 'UserDailyNotes',
    component: '/bigo/user/daily-notes',
    meta: {
      title: '每日笔记',
      icon: 'ri:sticky-note-line',
      isHide: true,
      activePath: '/user-home',
      keepAlive: true,
      roles: ['R_USER']
    }
  },
  {
    path: '/user-papers',
    name: 'UserPapers',
    component: '/bigo/user/papers',
    meta: {
      title: '考试中心',
      icon: 'ri:file-paper-2-line',
      keepAlive: true,
      roles: ['R_USER', 'R_ADMIN', 'R_SUPER']
    }
  },
  {
    path: '/user-papers/:paperId(\\d+)',
    name: 'UserPaperDetail',
    component: '/bigo/user/paper-scan',
    meta: {
      title: '试卷详情',
      icon: 'ri:file-paper-2-line',
      isHide: true,
      isHideTab: true,
      activePath: '/user-papers',
      roles: ['R_USER', 'R_ADMIN', 'R_SUPER']
    }
  },
  {
    path: '/user-papers/code/:paperCode',
    name: 'UserPaperCode',
    component: '/bigo/user/paper-scan',
    meta: {
      title: '试卷详情',
      icon: 'ri:file-paper-2-line',
      isHide: true,
      isHideTab: true,
      activePath: '/user-papers',
      roles: ['R_USER', 'R_ADMIN', 'R_SUPER']
    }
  },
  {
    path: '/user-drive',
    name: 'UserDrive',
    component: '/bigo/user/drive',
    meta: {
      title: '学习云盘',
      icon: 'ri:cloud-line',
      keepAlive: true,
      roles: ['R_USER']
    }
  },
  {
    path: '/user-ai',
    name: 'UserAi',
    component: '/bigo/user/ai',
    meta: {
      title: 'AI 助教',
      icon: 'ri:robot-2-line',
      isHide: true,
      isHideTab: true,
      keepAlive: true,
      roles: ['R_USER']
    }
  },
  {
    path: '/paper/scan',
    name: 'PaperScan',
    component: '/bigo/user/paper-scan',
    meta: {
      title: '试卷详情',
      icon: 'ri:qr-scan-2-line',
      isHide: true,
      isHideTab: true,
      activePath: '/user-papers',
      roles: ['R_USER', 'R_ADMIN', 'R_SUPER']
    }
  },
  {
    path: '/user-practice/:bankId',
    name: 'UserPractice',
    component: '/bigo/user/practice',
    meta: {
      title: '刷题练习',
      icon: 'ri:edit-2-line',
      isHide: true,
      keepAlive: true,
      activePath: '/user-banks',
      parentPath: '/user-banks',
      roles: ['R_USER']
    }
  }
]
