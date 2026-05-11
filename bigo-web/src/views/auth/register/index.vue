<template>
  <div class="flex w-full h-screen">
    <LoginLeftView />

    <div class="relative flex-1">
      <AuthTopBar />

      <div class="auth-right-wrap">
        <div class="form">
          <h3 class="title">创建 Bigo 账号</h3>
          <p class="sub-title">注册后可直接使用同一套后端接口</p>

          <ElForm ref="formRef" :model="formData" :rules="rules" class="mt-7.5">
            <ElFormItem prop="account">
              <ElInput
                class="custom-height"
                v-model.trim="formData.account"
                placeholder="手机号/邮箱/账号"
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
              />
            </ElFormItem>

            <ElFormItem prop="code">
              <ElInput
                class="custom-height"
                v-model.trim="formData.code"
                placeholder="验证码（后端当前可填任意非空）"
                @keyup.enter="register"
              />
            </ElFormItem>

            <div style="margin-top: 18px">
              <ElButton class="w-full custom-height" type="primary" :loading="loading" @click="register">
                注册并登录
              </ElButton>
            </div>

            <div class="mt-5 text-sm text-g-600">
              <span>已有账号？</span>
              <RouterLink class="text-theme" :to="{ name: 'Login' }">返回登录</RouterLink>
            </div>
          </ElForm>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { fetchRegister } from '@/api/auth'
  import { useUserStore } from '@/store/modules/user'
  import type { FormInstance, FormRules } from 'element-plus'

  defineOptions({ name: 'Register' })

  const userStore = useUserStore()
  const router = useRouter()
  const formRef = ref<FormInstance>()
  const loading = ref(false)

  const formData = reactive({
    account: '',
    password: '',
    code: '8888'
  })

  const rules = computed<FormRules>(() => ({
    account: [{ required: true, message: '请输入账号', trigger: 'blur' }],
    password: [
      { required: true, message: '请输入密码', trigger: 'blur' },
      { min: 6, message: '密码至少6位', trigger: 'blur' }
    ],
    code: [{ required: true, message: '请输入验证码', trigger: 'blur' }]
  }))

  const register = async () => {
    if (!formRef.value) {
      return
    }

    await formRef.value.validate()
    loading.value = true

    try {
      const result = await fetchRegister({
        account: formData.account,
        password: formData.password,
        code: formData.code
      })

      const roles = result.user?.roles?.length ? result.user.roles : ['R_USER']
      const permissions = result.user?.permissions?.length ? result.user.permissions : []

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

      ElMessage.success('注册成功，已自动登录')
      router.push('/user/home')
    } finally {
      loading.value = false
    }
  }
</script>

<style scoped>
  @import '../login/style.css';
</style>
