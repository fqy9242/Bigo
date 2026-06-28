<template>
  <div class="login-page">
    <AuthTopBar />

    <main class="login-shell">
      <section class="login-context" aria-label="Bigo 学习系统概览">
        <div class="brand-row">
          <div class="brand-mark">
            <img src="@imgs/common/logo.png" alt="Bigo logo" />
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
    /* 所有强调色统一跟随系统主题色，不再硬编码蓝色 */
    --accent: var(--el-color-primary);
    --accent-soft: color-mix(in srgb, var(--accent) 10%, var(--default-box-color));
    --accent-border: color-mix(in srgb, var(--accent) 22%, var(--default-box-color));
    --surface: var(--default-box-color);
    --line: var(--default-border);
    --text-strong: var(--art-gray-900);
    --text-muted: var(--art-gray-600);

    position: relative;
    min-height: 100vh;
    /* 左右留白放在 shell 宽度上，page 不设横向 padding，
       否则绝对定位、width:100% 的 AuthTopBar 会被顶出右侧并被裁掉 */
    padding: 64px 0 28px;
    overflow-x: hidden;
    color: var(--text-strong);
    background:
      radial-gradient(
        1200px 620px at 14% -10%,
        color-mix(in srgb, var(--accent) 16%, transparent) 0%,
        transparent 58%
      ),
      var(--default-bg-color);
  }

  .login-shell {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(360px, 420px);
    gap: 20px;
    align-items: stretch;
    width: min(1120px, calc(100% - 56px));
    min-height: min(660px, calc(100vh - 92px));
    margin: 0 auto;
  }

  .login-context,
  .login-panel {
    background: var(--surface);
    border: 1px solid var(--line);
    border-radius: 16px;
    box-shadow: 0 18px 44px color-mix(in srgb, var(--accent) 10%, transparent);
  }

  .login-context {
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    min-width: 0;
    padding: 32px;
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
    width: 46px;
    height: 46px;
    overflow: hidden;
    background: #fff;
    border: 1px solid var(--accent-border);
    border-radius: 12px;
    box-shadow: 0 10px 24px color-mix(in srgb, var(--accent) 14%, transparent);
  }

  .brand-mark img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .brand-name {
    font-size: 18px;
    font-weight: 700;
    line-height: 1.2;
    color: var(--text-strong);
  }

  .brand-meta {
    margin-top: 4px;
    font-size: 12px;
    font-weight: 600;
    color: var(--text-muted);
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
    padding: 0 12px;
    font-size: 12px;
    font-weight: 600;
    color: var(--accent);
    background: var(--accent-soft);
    border: 1px solid var(--accent-border);
    border-radius: 999px;
  }

  .context-copy h1 {
    margin: 16px 0 12px;
    font-size: clamp(30px, 3.6vw, 44px);
    font-weight: 700;
    line-height: 1.15;
    color: var(--text-strong);
  }

  .context-copy p {
    max-width: 560px;
    margin: 0;
    font-size: 15px;
    line-height: 1.8;
    color: var(--text-muted);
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
    padding: 16px;
    background: var(--art-gray-100);
    border: 1px solid var(--line);
    border-radius: 12px;
    transition:
      border-color 0.2s ease,
      transform 0.2s ease,
      box-shadow 0.2s ease;
  }

  .workflow-card:hover {
    border-color: var(--accent-border);
    box-shadow: 0 10px 24px color-mix(in srgb, var(--accent) 12%, transparent);
    transform: translateY(-2px);
  }

  /* 统一为主题色调，去掉原先蓝/绿/紫/橙的拼色 */
  .workflow-icon {
    flex: 0 0 auto;
    width: 36px;
    height: 36px;
    font-size: 18px;
    color: var(--accent);
    background: var(--accent-soft);
    border: 1px solid var(--accent-border);
    border-radius: 10px;
  }

  .workflow-card strong {
    display: block;
    overflow: hidden;
    font-size: 14px;
    font-weight: 600;
    line-height: 1.25;
    color: var(--text-strong);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .workflow-card span {
    display: block;
    margin-top: 5px;
    overflow: hidden;
    font-size: 12px;
    line-height: 1.45;
    color: var(--text-muted);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .system-stats {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 10px;
    padding-top: 20px;
    margin-top: 20px;
    border-top: 1px solid var(--line);
  }

  .system-stat {
    min-width: 0;
  }

  .system-stat span {
    display: block;
    font-size: 12px;
    color: var(--text-muted);
  }

  .system-stat strong {
    display: block;
    margin-top: 8px;
    overflow: hidden;
    font-size: 20px;
    font-weight: 700;
    line-height: 1.1;
    color: var(--text-strong);
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .login-panel {
    display: flex;
    flex-direction: column;
    justify-content: center;
    min-width: 0;
    padding: 36px;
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
    font-size: 28px;
    font-weight: 700;
    line-height: 1.2;
    color: var(--text-strong);
  }

  .panel-subtitle {
    margin: 10px 0 0;
    font-size: 14px;
    line-height: 1.7;
    color: var(--text-muted);
  }

  /* 用户端 / 管理端切换：自定义分段胶囊控件，替代默认的方框单选按钮 */
  .portal-tabs {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 4px;
    width: 100%;
    padding: 4px;
    margin-top: 24px;
    background: var(--art-gray-200);
    border-radius: 12px;
  }

  .portal-tabs :deep(.el-radio-button) {
    width: 100%;
  }

  .portal-tabs :deep(.el-radio-button__inner) {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 100%;
    height: 40px;
    margin: 0 !important;
    padding: 0 12px;
    font-size: 14px;
    font-weight: 600;
    line-height: 1;
    color: var(--text-muted);
    background: transparent;
    border: none;
    border-radius: 9px !important;
    box-shadow: none !important;
    transition:
      color 0.2s ease,
      background-color 0.2s ease,
      box-shadow 0.2s ease;
  }

  .portal-tabs :deep(.el-radio-button__inner:hover) {
    color: var(--text-strong);
  }

  .portal-tabs :deep(.el-radio-button__original-radio:checked + .el-radio-button__inner) {
    color: var(--text-strong);
    background: var(--surface);
    box-shadow: 0 2px 8px color-mix(in srgb, var(--accent) 16%, transparent) !important;
  }

  .admin-note {
    display: flex;
    gap: 8px;
    align-items: center;
    min-height: 40px;
    padding: 10px 12px;
    margin-top: 12px;
    font-size: 13px;
    font-weight: 500;
    line-height: 1.45;
    color: var(--el-color-warning);
    background: color-mix(in srgb, var(--el-color-warning) 12%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--el-color-warning) 26%, var(--surface));
    border-radius: 12px;
  }

  .admin-note .el-icon {
    flex: 0 0 auto;
  }

  .login-form {
    margin-top: 22px;
  }

  .login-form :deep(.el-form-item) {
    margin-bottom: 16px;
  }

  /* 填充式输入框：默认柔和底色，聚焦时收起底色、描出主题色边框 */
  .login-input :deep(.el-input__wrapper) {
    min-height: 48px;
    padding: 0 14px;
    background: var(--art-gray-100);
    border-radius: 12px;
    box-shadow: 0 0 0 1px transparent inset;
    transition:
      box-shadow 0.2s ease,
      background-color 0.2s ease;
  }

  .login-input :deep(.el-input__wrapper:hover) {
    background: var(--art-gray-200);
    box-shadow: 0 0 0 1px var(--accent-border) inset;
  }

  .login-input :deep(.el-input__wrapper.is-focus) {
    background: var(--surface);
    box-shadow: 0 0 0 1px var(--accent) inset;
  }

  .login-input :deep(.el-input__prefix),
  .login-input :deep(.el-input__suffix) {
    color: var(--text-muted);
  }

  .login-submit {
    width: 100%;
    height: 48px;
    margin-top: 8px;
    font-size: 15px;
    font-weight: 600;
    letter-spacing: 1px;
    border-radius: 12px;
    box-shadow: 0 10px 24px color-mix(in srgb, var(--accent) 26%, transparent);
    transition:
      box-shadow 0.2s ease,
      transform 0.1s ease;
  }

  .login-submit:hover {
    box-shadow: 0 12px 28px color-mix(in srgb, var(--accent) 34%, transparent);
  }

  .login-submit:active {
    transform: translateY(1px);
  }

  .register-row {
    display: flex;
    gap: 6px;
    align-items: center;
    justify-content: center;
    margin-top: 20px;
    font-size: 14px;
    color: var(--text-muted);
  }

  .register-link {
    font-weight: 600;
    color: var(--accent);
  }

  /* 暗色模式下灰阶变量自动适配，仅需弱化阴影 */
  .dark .login-context,
  .dark .login-panel {
    box-shadow: none;
  }

  @media (max-width: 980px) {
    .login-page {
      padding: 74px 0 22px;
    }

    .login-shell {
      grid-template-columns: 1fr;
      width: min(1120px, calc(100% - 36px));
      min-height: 0;
    }

    .login-context {
      order: 2;
      gap: 22px;
      padding: 24px;
    }

    .context-copy {
      padding: 12px 0 0;
    }

    .context-copy h1 {
      font-size: 30px;
    }

    .login-panel {
      order: 1;
      padding: 28px 24px;
    }
  }

  @media (max-width: 640px) {
    .login-page {
      padding: 68px 0 16px;
    }

    .login-shell {
      width: min(1120px, calc(100% - 24px));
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
      font-size: 24px;
    }

    .register-row {
      flex-wrap: wrap;
    }
  }
</style>
