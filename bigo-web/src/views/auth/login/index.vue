<template>
  <div class="login-page">
    <AuthTopBar />

    <main class="login-shell">
      <section class="login-context" aria-label="Bigo 学习系统概览">
        <div class="brand-row">
          <div class="brand-mark">
            <ElIcon><Collection /></ElIcon>
          </div>
          <div>
            <div class="brand-name">Bigo 学习系统</div>
            <div class="brand-meta">Question Bank Console</div>
          </div>
        </div>

        <div class="context-copy">
          <span class="context-kicker">学习工作台</span>
          <h1>题库、刷题、AI 解析统一入口</h1>
          <p>面向日常刷题、错题复盘、试卷导出和题库维护的轻量化学习系统。</p>
        </div>

        <div class="workflow-panel">
          <div v-for="item in workflowCards" :key="item.title" class="workflow-card">
            <ElIcon class="workflow-icon">
              <component :is="item.icon" />
            </ElIcon>
            <div>
              <strong>{{ item.title }}</strong>
              <span>{{ item.desc }}</span>
            </div>
          </div>
        </div>

        <div class="system-stats" aria-label="系统能力">
          <div v-for="item in systemStats" :key="item.label" class="system-stat">
            <span>{{ item.label }}</span>
            <strong>{{ item.value }}</strong>
          </div>
        </div>
      </section>

      <section class="login-panel" aria-label="登录表单">
        <div class="panel-heading">
          <div>
            <span class="panel-kicker">账号登录</span>
            <h2>Bigo 登录</h2>
          </div>
          <ElTag size="small" effect="light" round>
            {{ loginPortal === 'admin' ? '管理端' : '用户端' }}
          </ElTag>
        </div>

        <p class="panel-subtitle">
          {{ loginPortal === 'admin' ? '进入题库管理与系统维护后台' : '进入刷题、笔记与试卷导出工作台' }}
        </p>

        <ElRadioGroup v-model="loginPortal" class="portal-tabs">
          <ElRadioButton label="user">用户登录</ElRadioButton>
          <ElRadioButton label="admin">管理员登录</ElRadioButton>
        </ElRadioGroup>

        <div v-if="loginPortal === 'admin'" class="admin-note">
          <ElIcon><Lock /></ElIcon>
          <span>管理员入口会继续由后端 RBAC 校验权限</span>
        </div>

        <ElForm ref="formRef" :model="formData" :rules="rules" class="login-form">
          <ElFormItem prop="account">
            <ElInput
              v-model.trim="formData.account"
              class="login-input"
              placeholder="手机号/邮箱/账号"
              :prefix-icon="User"
              @keyup.enter="handleSubmit"
            />
          </ElFormItem>

          <ElFormItem prop="password">
            <ElInput
              v-model.trim="formData.password"
              class="login-input"
              placeholder="请输入密码"
              type="password"
              autocomplete="off"
              show-password
              :prefix-icon="Lock"
              @keyup.enter="handleSubmit"
            />
          </ElFormItem>

          <ElButton
            class="login-submit"
            type="primary"
            :loading="loading"
            @click="handleSubmit"
          >
            {{ loginPortal === 'admin' ? '进入管理端' : '进入学习平台' }}
          </ElButton>

          <div class="register-row">
            <span>没有账号？</span>
            <RouterLink class="register-link" :to="{ name: 'Register' }">立即注册</RouterLink>
          </div>
        </ElForm>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
  import { fetchLogin } from '@/api/auth'
  import { useUserStore } from '@/store/modules/user'
  import { HttpError } from '@/utils/http/error'
  import { ElMessage, ElNotification, type FormInstance, type FormRules } from 'element-plus'
  import {
    Collection,
    DataAnalysis,
    DocumentChecked,
    Files,
    Lock,
    Notebook,
    User
  } from '@element-plus/icons-vue'

  defineOptions({ name: 'Login' })

  type LoginPortal = 'user' | 'admin'

  const userStore = useUserStore()
  const router = useRouter()
  const route = useRoute()
  const formRef = ref<FormInstance>()
  const loading = ref(false)
  const loginPortal = ref<LoginPortal>('user')

  const formData = reactive({
    account: '',
    password: ''
  })

  const workflowCards = [
    {
      title: '题库结构',
      desc: '科目、章节、题库分层维护',
      icon: Files
    },
    {
      title: '智能刷题',
      desc: '练习、笔记、解析持续沉淀',
      icon: Notebook
    },
    {
      title: '试卷导出',
      desc: '按题型与章节比例灵活组卷',
      icon: DocumentChecked
    },
    {
      title: 'AI 解析',
      desc: '解析缓存后全员复用',
      icon: DataAnalysis
    }
  ]

  const systemStats = [
    {
      label: '学习路径',
      value: '清晰'
    },
    {
      label: '题目资产',
      value: '可复用'
    },
    {
      label: '复盘记录',
      value: '可沉淀'
    }
  ]

  const rules = computed<FormRules>(() => ({
    account: [{ required: true, message: '请输入账号', trigger: 'blur' }],
    password: [{ required: true, message: '请输入密码', trigger: 'blur' }]
  }))

  const hasAdminAccess = (roles: string[]): boolean => {
    return roles.includes('R_ADMIN') || roles.includes('R_SUPER')
  }

  const handleSubmit = async () => {
    if (!formRef.value) {
      return
    }

    try {
      await formRef.value.validate()
      loading.value = true

      const result = await fetchLogin({
        account: formData.account,
        password: formData.password,
        loginType: loginPortal.value === 'admin' ? 'admin' : 'password'
      })

      const roles = result.user?.roles?.length ? result.user.roles : ['R_USER']
      const permissions = result.user?.permissions?.length ? result.user.permissions : []

      if (loginPortal.value === 'admin' && !hasAdminAccess(roles)) {
        ElMessage.error('当前账号没有管理端权限')
        return
      }

      userStore.setToken(result.token)
      userStore.setUserInfo({
        buttons: permissions,
        roles,
        userId: result.user?.id || 0,
        userName: result.user?.name || formData.account,
        email: result.user?.account || '',
        avatar: result.user?.avatar
      })
      userStore.setLoginStatus(true)
      userStore.checkAndClearWorktabs()

      ElNotification({
        title: '登录成功',
        message: loginPortal.value === 'admin' ? '欢迎进入 Bigo 管理端' : '欢迎进入 Bigo 学习平台',
        type: 'success',
        duration: 2200
      })

      const redirect = route.query.redirect as string | undefined
      const isAdminPortal = loginPortal.value === 'admin'
      const defaultPath = isAdminPortal ? '/admin/dashboard' : '/user/home'
      const targetPath = isAdminPortal ? defaultPath : (redirect || defaultPath)
      router.push(targetPath)
    } catch (error) {
      if (error instanceof HttpError && error.code === 404) {
        ElMessage.error('登录接口不存在，请检查 API 地址配置（VITE_API_URL / VITE_API_PROXY_URL）')
      } else if (!(error instanceof HttpError)) {
        console.error('[Login] Unexpected error:', error)
      }
    } finally {
      loading.value = false
    }
  }
</script>

<style scoped>
  .login-page {
    position: relative;
    min-height: 100vh;
    padding: 64px 28px 28px;
    overflow-x: hidden;
    color: #111827;
    background:
      linear-gradient(180deg, rgba(239, 246, 255, 0.72) 0%, rgba(246, 248, 251, 0) 42%),
      #f6f8fb;
  }

  .login-shell {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(360px, 430px);
    gap: 18px;
    align-items: stretch;
    width: min(1120px, 100%);
    min-height: min(660px, calc(100vh - 92px));
    margin: 0 auto;
  }

  .login-context,
  .login-panel {
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 8px;
    box-shadow: 0 14px 34px rgba(15, 23, 42, 0.06);
  }

  .login-context {
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    min-width: 0;
    padding: 28px;
    overflow: hidden;
  }

  .brand-row {
    display: flex;
    gap: 12px;
    align-items: center;
  }

  .brand-mark {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 44px;
    height: 44px;
    font-size: 22px;
    color: #1d4ed8;
    background: #eff6ff;
    border: 1px solid #dbeafe;
    border-radius: 8px;
  }

  .brand-name {
    font-size: 18px;
    font-weight: 800;
    line-height: 1.2;
    color: #111827;
  }

  .brand-meta {
    margin-top: 4px;
    font-size: 12px;
    font-weight: 700;
    color: #64748b;
    letter-spacing: 0;
  }

  .context-copy {
    max-width: 620px;
    padding: 54px 0 38px;
  }

  .context-kicker,
  .panel-kicker {
    display: inline-flex;
    align-items: center;
    height: 28px;
    padding: 0 10px;
    font-size: 12px;
    font-weight: 700;
    color: #1d4ed8;
    background: #eff6ff;
    border: 1px solid #dbeafe;
    border-radius: 999px;
  }

  .context-copy h1 {
    margin: 16px 0 10px;
    font-size: clamp(32px, 4vw, 48px);
    font-weight: 850;
    line-height: 1.12;
    letter-spacing: 0;
    color: #0f172a;
  }

  .context-copy p {
    max-width: 560px;
    margin: 0;
    font-size: 15px;
    line-height: 1.8;
    color: #64748b;
  }

  .workflow-panel {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 12px;
    margin-top: auto;
  }

  .workflow-card {
    display: flex;
    gap: 12px;
    align-items: center;
    min-width: 0;
    min-height: 82px;
    padding: 14px;
    background: #f9fafb;
    border: 1px solid #edf0f3;
    border-radius: 8px;
  }

  .workflow-icon {
    flex: 0 0 auto;
    width: 34px;
    height: 34px;
    font-size: 18px;
    color: #2563eb;
    background: #eff6ff;
    border: 1px solid #dbeafe;
    border-radius: 8px;
  }

  .workflow-card:nth-child(2) .workflow-icon {
    color: #0f766e;
    background: #ecfdf5;
    border-color: #ccfbf1;
  }

  .workflow-card:nth-child(3) .workflow-icon {
    color: #7c3aed;
    background: #f5f3ff;
    border-color: #ede9fe;
  }

  .workflow-card:nth-child(4) .workflow-icon {
    color: #b45309;
    background: #fffbeb;
    border-color: #fde68a;
  }

  .workflow-card strong {
    display: block;
    overflow: hidden;
    font-size: 14px;
    font-weight: 800;
    line-height: 1.25;
    color: #111827;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .workflow-card span {
    display: block;
    margin-top: 5px;
    overflow: hidden;
    font-size: 12px;
    line-height: 1.45;
    color: #64748b;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .system-stats {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 10px;
    padding-top: 18px;
    margin-top: 18px;
    border-top: 1px solid #eef2f7;
  }

  .system-stat {
    min-width: 0;
  }

  .system-stat span {
    display: block;
    font-size: 12px;
    color: #64748b;
  }

  .system-stat strong {
    display: block;
    margin-top: 7px;
    overflow: hidden;
    font-size: 20px;
    font-weight: 850;
    line-height: 1.1;
    color: #111827;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .login-panel {
    display: flex;
    flex-direction: column;
    justify-content: center;
    min-width: 0;
    padding: 34px;
  }

  .panel-heading {
    display: flex;
    gap: 12px;
    align-items: flex-start;
    justify-content: space-between;
    min-width: 0;
  }

  .panel-heading h2 {
    margin: 14px 0 0;
    font-size: 30px;
    font-weight: 850;
    line-height: 1.2;
    letter-spacing: 0;
    color: #111827;
  }

  .panel-subtitle {
    margin: 10px 0 0;
    font-size: 14px;
    line-height: 1.7;
    color: #64748b;
  }

  .portal-tabs {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    width: 100%;
    margin-top: 22px;
  }

  .portal-tabs :deep(.el-radio-button) {
    flex: 1;
  }

  .portal-tabs :deep(.el-radio-button__inner) {
    width: 100%;
    height: 40px;
    padding: 0 12px;
    font-weight: 700;
    line-height: 38px;
    text-align: center;
  }

  .admin-note {
    display: flex;
    gap: 8px;
    align-items: center;
    min-height: 40px;
    padding: 9px 12px;
    margin-top: 12px;
    font-size: 13px;
    font-weight: 600;
    line-height: 1.45;
    color: #92400e;
    background: #fffbeb;
    border: 1px solid #fde68a;
    border-radius: 8px;
  }

  .admin-note .el-icon {
    flex: 0 0 auto;
  }

  .login-form {
    margin-top: 18px;
  }

  .login-form :deep(.el-form-item) {
    margin-bottom: 18px;
  }

  .login-input :deep(.el-input__wrapper) {
    min-height: 44px;
    border-radius: 8px;
    box-shadow: 0 0 0 1px #e5e7eb inset;
  }

  .login-input :deep(.el-input__wrapper.is-focus) {
    box-shadow: 0 0 0 1px var(--el-color-primary) inset;
  }

  .login-submit {
    width: 100%;
    height: 44px;
    margin-top: 4px;
    font-weight: 800;
    border-radius: 8px;
  }

  .register-row {
    display: flex;
    gap: 6px;
    align-items: center;
    justify-content: center;
    margin-top: 18px;
    font-size: 14px;
    color: #64748b;
  }

  .register-link {
    font-weight: 800;
    color: var(--el-color-primary);
  }

  .dark .login-page {
    color: var(--art-gray-900);
    background:
      linear-gradient(180deg, rgba(37, 99, 235, 0.12) 0%, rgba(7, 7, 7, 0) 44%),
      var(--default-box-color);
  }

  .dark .login-context,
  .dark .login-panel {
    background: var(--default-box-color);
    border-color: var(--art-border-color);
    box-shadow: none;
  }

  .dark .workflow-card {
    background: var(--art-gray-100);
    border-color: var(--art-border-color);
  }

  .dark .context-copy h1,
  .dark .panel-heading h2,
  .dark .brand-name,
  .dark .workflow-card strong,
  .dark .system-stat strong {
    color: var(--art-gray-900);
  }

  @media (max-width: 980px) {
    .login-page {
      padding: 74px 18px 22px;
    }

    .login-shell {
      grid-template-columns: 1fr;
      min-height: 0;
    }

    .login-context {
      order: 2;
      gap: 22px;
      padding: 22px;
    }

    .context-copy {
      padding: 12px 0 0;
    }

    .context-copy h1 {
      font-size: 32px;
    }

    .login-panel {
      order: 1;
      padding: 26px 22px;
    }
  }

  @media (max-width: 640px) {
    .login-page {
      padding: 68px 12px 16px;
    }

    .workflow-panel,
    .system-stats {
      grid-template-columns: 1fr;
    }

    .workflow-card {
      min-height: 72px;
    }

    .panel-heading {
      align-items: flex-start;
    }

    .panel-heading h2 {
      font-size: 26px;
    }

    .register-row {
      flex-wrap: wrap;
    }
  }
</style>

