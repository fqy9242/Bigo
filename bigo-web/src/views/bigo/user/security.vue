<template>
  <main v-loading="loading" class="security-page">
    <header><h1>账号与安全</h1></header>
    <WeixinBinding :key="'wx-' + userStore.info.userId" />
    <QQBotBinding :key="'qq-' + userStore.info.userId" />
    <ElCard shadow="never">
      <template #header>找回邮箱</template>
      <p>账号：{{ security.account }}</p
      ><p>当前找回邮箱：{{ security.recoveryEmail || '尚未绑定' }}</p>
      <ElForm label-position="top" class="security-form">
        <ElFormItem label="当前密码"
          ><ElInput
            v-model="bind.password"
            type="password"
            show-password
            autocomplete="current-password"
            :disabled="binding"
        /></ElFormItem>
        <ElFormItem label="找回邮箱"
          ><ElInput
            v-model.trim="bind.email"
            type="email"
            autocomplete="email"
            :disabled="binding || Boolean(bind.challengeId)"
        /></ElFormItem>
        <ElButton :loading="binding" :disabled="cooldown > 0" @click="requestBind">{{
          cooldown ? `${cooldown}秒后重发` : '发送验证邮件'
        }}</ElButton>
        <template v-if="bind.challengeId">
          <ElFormItem label="邮箱验证码" class="mt-4"
            ><ElInput
              v-model.trim="bind.code"
              maxlength="8"
              inputmode="numeric"
              autocomplete="one-time-code"
              :disabled="binding"
          /></ElFormItem>
          <ElButton type="primary" :loading="binding" @click="confirmBind">验证并绑定</ElButton>
          <ElButton :disabled="binding" @click="changeBindEmail">更换邮箱</ElButton>
        </template>
      </ElForm>
    </ElCard>
    <ElCard shadow="never">
      <template #header>修改密码</template>
      <ElForm label-position="top" class="security-form">
        <ElFormItem label="当前密码"
          ><ElInput
            v-model="password.currentPassword"
            type="password"
            show-password
            autocomplete="current-password"
            :disabled="changing"
        /></ElFormItem>
        <ElFormItem label="新密码"
          ><ElInput
            v-model="password.password"
            type="password"
            show-password
            autocomplete="new-password"
            placeholder="至少8位，最长72字节"
            :disabled="changing"
        /></ElFormItem>
        <ElFormItem label="确认新密码"
          ><ElInput
            v-model="password.confirmPassword"
            type="password"
            show-password
            autocomplete="new-password"
            :disabled="changing"
        /></ElFormItem>
        <ElButton type="primary" :loading="changing" @click="changePassword"
          >保存并重新登录</ElButton
        >
      </ElForm>
    </ElCard>
  </main>
</template>
<script setup lang="ts">
  import {
    fetchAccountSecurity,
    fetchRecoveryEmailCode,
    fetchConfirmRecoveryEmail,
    fetchChangePassword
  } from '@/api/auth'
  import { newPasswordError, validRecoveryCode } from '@/utils/bigo/account-recovery'
  import { useUserStore } from '@/store/modules/user'
  import WeixinBinding from './components/WeixinBinding.vue'
  import QQBotBinding from './components/QQBotBinding.vue'
  defineOptions({ name: 'UserSecurity' })
  const userStore = useUserStore(),
    security = ref({ account: '', recoveryEmail: '' })
  const loading = ref(false),
    binding = ref(false),
    changing = ref(false),
    cooldown = ref(0)
  let timer: ReturnType<typeof setInterval> | undefined
  const bind = reactive({ email: '', password: '', code: '', challengeId: '' })
  const password = reactive({ currentPassword: '', password: '', confirmPassword: '' })
  async function load() {
    loading.value = true
    try {
      security.value = await fetchAccountSecurity()
    } finally {
      loading.value = false
    }
  }
  async function requestBind() {
    if (binding.value || cooldown.value) return
    if (!bind.password || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(bind.email))
      return void ElMessage.warning('请填写当前密码和有效邮箱')
    binding.value = true
    try {
      const result = await fetchRecoveryEmailCode(bind.email, bind.password)
      bind.challengeId = result.challengeId
      bind.code = ''
      if (timer) clearInterval(timer)
      cooldown.value = 60
      timer = setInterval(() => {
        cooldown.value = Math.max(0, cooldown.value - 1)
        if (!cooldown.value && timer) clearInterval(timer)
      }, 1000)
      ElMessage.success(result.message)
    } finally {
      binding.value = false
    }
  }
  function changeBindEmail() {
    bind.challengeId = ''
    bind.code = ''
  }
  async function confirmBind() {
    if (binding.value || !bind.challengeId) return
    if (!validRecoveryCode(bind.code)) return void ElMessage.warning('请输入8位邮箱验证码')
    binding.value = true
    try {
      await fetchConfirmRecoveryEmail(bind.challengeId, bind.code)
      bind.password = ''
      bind.code = ''
      bind.challengeId = ''
      await load()
      ElMessage.success('找回邮箱已绑定')
    } finally {
      binding.value = false
    }
  }
  async function changePassword() {
    if (changing.value) return
    if (!password.currentPassword) return void ElMessage.warning('请输入当前密码')
    const error = newPasswordError(password.password, password.confirmPassword)
    if (error) return void ElMessage.warning(error)
    changing.value = true
    try {
      await fetchChangePassword({ ...password })
      password.currentPassword = ''
      password.password = ''
      password.confirmPassword = ''
      ElMessage.success('密码已修改，请重新登录')
      userStore.logOut()
    } finally {
      changing.value = false
    }
  }
  onMounted(load)
  onBeforeUnmount(() => {
    if (timer) clearInterval(timer)
    bind.password = ''
    bind.code = ''
    password.currentPassword = ''
    password.password = ''
    password.confirmPassword = ''
  })
</script>
<style scoped>
  .security-page {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 18px;
    width: min(840px, 100%);
    margin: 0 auto;
    padding: 16px;
  }
  h1 {
    margin: 0;
    font-size: 24px;
  }
  header p {
    color: var(--el-text-color-secondary);
  }
  .security-form {
    width: min(440px, 100%);
    margin-top: 22px;
  }
</style>
