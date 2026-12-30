<template>
  <div class="bot-admin" v-loading="loading">
    <header
      ><h1>QQ 机器人</h1
      ><ElTag :type="config?.ready ? 'success' : 'info'" effect="plain">{{
        config?.ready ? '已启用' : '未启用'
      }}</ElTag></header
    >
    <ElCard shadow="never">
      <ElForm label-position="top" @submit.prevent>
        <ElFormItem label="启用 QQ 私聊"
          ><ElSwitch v-model="form.enabled" :disabled="busy"
        /></ElFormItem>
        <ElFormItem label="AppID">
          <ElInput
            v-model.trim="form.appId"
            maxlength="32"
            inputmode="numeric"
            placeholder="QQ 开放平台的应用 ID"
            :disabled="busy"
          />
        </ElFormItem>
        <ElFormItem label="AppSecret">
          <ElInput
            v-model="form.secret"
            type="password"
            autocomplete="new-password"
            maxlength="256"
            :disabled="busy"
            :placeholder="
              config?.secretConfigured ? '已保存，留空沿用原密钥' : '仅首次配置或更换应用时填写'
            "
          />
        </ElFormItem>
        <p v-if="config?.appId && form.appId !== config.appId"
          >切换应用后，需要用户在新机器人中重新绑定。</p
        >
        <ElButton type="primary" :disabled="busy || !config" @click="submit(false)"
          >保存设置</ElButton
        >
        <ElButton :disabled="busy || !config" @click="submit(true)">测试凭据</ElButton>
        <p v-if="feedback" role="status">{{ feedback }}</p>
      </ElForm>
    </ElCard>
    <ElCard shadow="never">
      <template #header>接收单聊事件</template>
      <p>保存并启用后，在 QQ 开放平台配置 HTTPS Webhook，订阅单聊消息 C2C_MESSAGE_CREATE。</p>
      <div class="endpoint"
        ><code>{{ endpoint }}</code
        ><ElButton text type="primary" @click="copy">复制</ElButton></div
      >
      <p>如该机器人已有其他回调，请先确认替换的影响。只处理私聊，不响应群消息。</p>
      <p>凭据测试不发消息。绑定后可在「账号与安全」测试主动推送。</p>
      <ElButton plain @click="router.push({ name: 'UserSecurity' })">前往绑定</ElButton>
    </ElCard>
  </div>
</template>
<script setup lang="ts">
  import { botSettings, saveBotSettings, qqWebhook, type QQSettings } from '@/api/qq-bot'
  const router = useRouter()
  const endpoint = qqWebhook()
  const config = ref<QQSettings>()
  const form = reactive({ enabled: false, appId: '', secret: '' })
  const loading = ref(false),
    busy = ref(false),
    feedback = ref('')
  async function load() {
    loading.value = true
    try {
      config.value = await botSettings()
      Object.assign(form, { enabled: config.value.enabled, appId: config.value.appId, secret: '' })
    } finally {
      loading.value = false
    }
  }
  async function submit(test: boolean) {
    if (busy.value) return
    busy.value = true
    feedback.value = ''
    try {
      const result = await saveBotSettings({ ...form }, test)
      if (!test) {
        config.value = result
        form.secret = ''
      }
      feedback.value = test ? '凭据有效，尚未保存改动。' : '已保存，配置即时生效。'
    } catch (e) {
      feedback.value = e instanceof Error ? e.message : '请检查配置后重试'
    } finally {
      busy.value = false
    }
  }
  async function copy() {
    try {
      await navigator.clipboard.writeText(endpoint)
      ElMessage.success('已复制回调地址')
    } catch {
      ElMessage.info('请选中地址手动复制')
    }
  }
  onMounted(load)
  onBeforeUnmount(() => {
    form.secret = ''
  })
</script>
<style scoped>
  .bot-admin {
    display: grid;
    gap: 18px;
    grid-template-columns: minmax(0, 1fr);
    width: min(760px, 100%);
    padding: 18px;
    margin: auto;
  }
  header,
  .endpoint {
    display: flex;
    gap: 12px;
    align-items: center;
    flex-wrap: wrap;
  }
  h1 {
    font-size: 22px;
    font-weight: 600;
  }
  p {
    font-size: 14px;
    line-height: 1.8;
    color: var(--el-text-color-regular);
    margin: 10px 0;
  }
  code {
    flex: 1;
    overflow-wrap: anywhere;
    user-select: all;
  }
  .endpoint {
    border-radius: 10px;
    padding: 10px 14px;
    background: var(--el-fill-color-light);
  }
</style>
