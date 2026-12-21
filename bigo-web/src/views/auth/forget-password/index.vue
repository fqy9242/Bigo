<template>
  <div class="recovery-page">
    <AuthTopBar />
    <main class="recovery-card">
      <h1>找回密码</h1>
      <p class="hint">通过找回邮箱验证身份，重新设置登录密码。</p>
      <ElForm label-position="top" @submit.prevent="submit">
        <ElFormItem label="账号"
          ><ElInput
            v-model.trim="account"
            placeholder="请输入登录账号"
            autocomplete="username"
            :disabled="Boolean(challengeId) || busy"
            @keyup.enter="submit"
        /></ElFormItem>
        <template v-if="challengeId">
          <ElAlert :title="requestMessage" type="info" :closable="false" class="mb-4" />
          <ElFormItem label="邮箱验证码"
            ><ElInput
              v-model.trim="code"
              placeholder="8位验证码"
              maxlength="8"
              inputmode="numeric"
              autocomplete="one-time-code"
              :disabled="busy"
          /></ElFormItem>
          <ElFormItem label="新密码"
            ><ElInput
              v-model="password"
              type="password"
              show-password
              autocomplete="new-password"
              placeholder="至少8位，最长72字节"
              :disabled="busy"
          /></ElFormItem>
          <ElFormItem label="确认新密码"
            ><ElInput
              v-model="confirmation"
              type="password"
              show-password
              autocomplete="new-password"
              :disabled="busy"
              @keyup.enter="submit"
          /></ElFormItem>
        </template>
        <ElButton class="submit-button" type="primary" :loading="busy" @click="submit">{{
          challengeId ? '重置密码' : '获取邮箱验证码'
        }}</ElButton>
        <div v-if="challengeId" class="secondary-actions">
          <ElButton link :disabled="busy || cooldown > 0" @click="requestCode">{{
            cooldown ? `${cooldown}秒后重发` : '重新获取验证码'
          }}</ElButton>
          <ElButton link :disabled="busy" @click="changeAccount">修改账号</ElButton>
        </div>
      </ElForm>
      <p class="hint small"
        >邮箱账号可直接找回；其他账号请先在头像菜单的“账号与安全”中绑定找回邮箱。</p
      >
      <RouterLink :to="{ name: 'Login', query: { account } }">返回登录</RouterLink>
    </main>
  </div>
</template>
<script setup lang="ts">
  import { fetchPasswordResetCode, fetchResetPassword } from '@/api/auth'
  import { newPasswordError, validRecoveryCode } from '@/utils/bigo/account-recovery'
  defineOptions({ name: 'ForgetPassword' })
  const route = useRoute()
  const router = useRouter()
  const account = ref(typeof route.query.account === 'string' ? route.query.account : '')
  const code = ref(''),
    password = ref(''),
    confirmation = ref(''),
    challengeId = ref(''),
    requestMessage = ref('')
  const busy = ref(false),
    cooldown = ref(0)
  let timer: ReturnType<typeof setInterval> | undefined
  function startCooldown() {
    if (timer) clearInterval(timer)
    cooldown.value = 60
    timer = setInterval(() => {
      cooldown.value = Math.max(0, cooldown.value - 1)
      if (!cooldown.value && timer) clearInterval(timer)
    }, 1000)
  }
  async function requestCode() {
    if (busy.value || cooldown.value) return
    if (!account.value.trim()) return void ElMessage.warning('请输入登录账号')
    busy.value = true
    try {
      const result = await fetchPasswordResetCode(account.value.trim())
      challengeId.value = result.challengeId
      requestMessage.value = result.message
      code.value = ''
      startCooldown()
    } finally {
      busy.value = false
    }
  }
  function changeAccount() {
    challengeId.value = ''
    code.value = ''
    password.value = ''
    confirmation.value = ''
  }
  async function submit() {
    if (busy.value) return
    if (!challengeId.value) return requestCode()
    if (!validRecoveryCode(code.value)) return void ElMessage.warning('请输入8位邮箱验证码')
    const error = newPasswordError(password.value, confirmation.value)
    if (error) return void ElMessage.warning(error)
    busy.value = true
    try {
      await fetchResetPassword({
        challengeId: challengeId.value,
        code: code.value,
        password: password.value,
        confirmPassword: confirmation.value
      })
      password.value = ''
      confirmation.value = ''
      code.value = ''
      ElMessage.success('密码已重置，请使用新密码登录')
      await router.replace({ name: 'Login', query: { account: account.value } })
    } finally {
      busy.value = false
    }
  }
  onBeforeUnmount(() => {
    if (timer) clearInterval(timer)
    password.value = ''
    confirmation.value = ''
    code.value = ''
  })
</script>
<style scoped>
  .recovery-page {
    min-height: 100vh;
    padding: 100px 16px 40px;
    background: var(--el-bg-color-page);
  }
  .recovery-card {
    width: min(420px, 100%);
    margin: 0 auto;
    padding: 28px;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-light);
    border-radius: 12px;
  }
  h1 {
    margin: 0 0 10px;
    font-size: 24px;
  }
  .hint {
    margin: 0 0 24px;
    color: var(--el-text-color-secondary);
    line-height: 1.7;
  }
  .small {
    margin-top: 20px;
    font-size: 12px;
  }
  .submit-button {
    width: 100%;
  }
  .secondary-actions {
    display: flex;
    justify-content: space-between;
    margin-top: 12px;
  }
  @media (max-width: 480px) {
    .recovery-card {
      padding: 20px;
    }
  }
</style>
