<template>
  <div class="flex w-full h-screen">
    <LoginLeftView />

    <div class="relative flex-1">
      <AuthTopBar />

      <div class="auth-right-wrap">
        <div class="form">
          <h3 class="title">Bigo 登录</h3>
          <p class="sub-title">连接 Bigo 后端服务，进入用户端与管理端</p>

          <ElRadioGroup v-model="loginPortal" class="portal-tabs" style="margin-top: 16px">
            <ElRadioButton label="user">用户登录</ElRadioButton>
            <ElRadioButton label="admin">管理员登录</ElRadioButton>
          </ElRadioGroup>

          <ElAlert
            v-if="loginPortal === 'admin'"
            type="warning"
            :closable="false"
            show-icon
            class="mt-3"
            title="管理员登录由后端 RBAC 校验"
          />

          <ElForm ref="formRef" :model="formData" :rules="rules" style="margin-top: 18px">
            <ElFormItem prop="account">
              <ElInput
                class="custom-height"
                v-model.trim="formData.account"
                placeholder="手机号/邮箱/账号"
                @keyup.enter="handleSubmit"
              />
            </ElFormItem>

            <ElFormItem prop="password">
              <ElInput
                class="custom-height"
                v-model.trim="formData.password"
                placeholder="请输入密码"
                type="password"
                autocomplete="off"
                show-password
                @keyup.enter="handleSubmit"
              />
            </ElFormItem>

            <div style="margin-top: 28px">
              <ElButton
                class="w-full custom-height"
                type="primary"
                :loading="loading"
                @click="handleSubmit"
              >
                {{ loginPortal === 'admin' ? '管理员登录' : '登录' }}
              </ElButton>
            </div>

            <div class="mt-5 text-sm text-gray-600">
              <span>没有账号？</span>
              <RouterLink class="text-theme" :to="{ name: 'Register' }">立即注册</RouterLink>
            </div>
          </ElForm>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { fetchLogin } from '@/api/auth'
  import { useUserStore } from '@/store/modules/user'
  import { HttpError } from '@/utils/http/error'
  import { ElMessage, ElNotification, type FormInstance, type FormRules } from 'element-plus'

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
  @import './style.css';

  .portal-tabs :deep(.el-radio-button__inner) {
    min-width: 110px;
    text-align: center;
  }
</style>

