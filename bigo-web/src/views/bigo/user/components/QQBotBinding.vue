<template>
  <ElCard shadow="never">
    <template #header>
      <div class="bot-row">
        <strong>QQ 机器人</strong>
        <ElTag :type="state?.enabled && state?.bound ? 'success' : 'info'" effect="plain">{{
          state?.enabled ? (state.bound ? '已绑定' : '待绑定') : '未启用'
        }}</ElTag>
        <ElButton
          class="right"
          text
          circle
          :icon="Refresh"
          aria-label="刷新 QQ 机器人"
          :loading="busy"
          @click="load"
        />
      </div>
    </template>
    <p v-if="!state?.enabled">由管理员在「配置中心 → QQ 机器人」接入已有的 QQ 官方机器人。</p>
    <template v-else-if="!state.bound">
      <p
        >在 QQ 私聊中发送下方绑定指令。绑定后可直接发图记错题，并默认开启 06:30
        复习卷与学习早报。</p
      >
      <div class="bot-row">
        <code v-if="command">{{ command }}</code>
        <ElButton v-if="command" text type="primary" @click="copy">复制指令</ElButton>
        <ElButton v-if="!command" type="primary" :loading="busy" @click="createCode"
          >生成绑定码</ElButton
        >
        <ElButton v-else :disabled="busy" @click="load">我已发送</ElButton>
      </div>
      <p v-if="command">仅限本人私聊，5 分钟内有效。</p>
    </template>
    <template v-else>
      <p
        >发图默认存入「{{ state.defaultBook || '默认错题本' }}」。发「切换
        高数」换本，「今日」看早报，「复习卷」补领 PDF。</p
      >
      <div class="bot-row"
        ><span>06:30 · 错题复习卷</span
        ><ElSwitch
          class="right"
          aria-label="复习卷"
          :disabled="busy"
          :model-value="state.dailyPdf"
          @change="(v) => change(Boolean(v), !!state?.dailyDigest)"
      /></div>
      <div class="bot-row"
        ><span>06:30 · 学习早报</span
        ><ElSwitch
          class="right"
          aria-label="学习早报"
          :disabled="busy"
          :model-value="state.dailyDigest"
          @change="(v) => change(!!state?.dailyPdf, Boolean(v))"
      /></div>
      <p>按北京时间发送。仅包含已开启定期复习的本，邮箱设置不变。请允许机器人主动发送消息。</p>
      <div v-for="delivery in state.today" :key="delivery.name" class="delivery">
        {{ delivery.name }} · {{ deliveryLabels[delivery.state] || delivery.state }}
        {{ delivery.problem }}
      </div>
      <ElButton :disabled="busy" plain @click="test">测试推送</ElButton>
    </template>
    <ElButton v-if="state?.bound" text type="danger" :disabled="busy" @click="unbind"
      >解除绑定</ElButton
    >
    <p v-if="feedback" role="status">{{ feedback }}</p>
  </ElCard>
</template>
<script setup lang="ts">
  import { Refresh } from '@element-plus/icons-vue'
  import { ElMessageBox } from 'element-plus'
  import {
    qqStatus,
    qqNewCode,
    qqUnbind,
    qqTest,
    qqPreferences,
    type QQBinding
  } from '@/api/qq-bot'
  const state = ref<QQBinding>()
  const command = ref('')
  const feedback = ref('')
  const busy = ref(false)
  const deliveryLabels: Record<string, string> = {
    pending: '待发送',
    running: '发送中',
    sent: 'QQ 已接收',
    retry: '等待重试',
    unknown: '未确认',
    failed: '发送失败'
  }
  let timer: ReturnType<typeof setTimeout> | undefined
  let disposed = false
  function clearCode() {
    clearTimeout(timer)
    command.value = ''
  }
  async function execute(fn: () => Promise<void>) {
    if (busy.value) return
    busy.value = true
    feedback.value = ''
    try {
      await fn()
    } catch (e) {
      feedback.value = e instanceof Error ? e.message : '操作失败，请刷新重试'
    } finally {
      busy.value = false
    }
  }
  function load() {
    return execute(async () => {
      state.value = await qqStatus()
      if (state.value.bound) clearCode()
    })
  }
  function createCode() {
    return execute(async () => {
      const result = await qqNewCode()
      if (disposed) return
      clearCode()
      command.value = '绑定 ' + result.code
      timer = setTimeout(clearCode, result.expiresIn * 1000)
    })
  }
  async function copy() {
    try {
      await navigator.clipboard.writeText(command.value)
      feedback.value = '已复制，请在 QQ 私聊中发送。'
    } catch {
      feedback.value = '请手动复制指令。'
    }
  }
  function change(pdf: boolean, digest: boolean) {
    return execute(async () => {
      await qqPreferences(pdf, digest)
      if (state.value) Object.assign(state.value, { dailyPdf: pdf, dailyDigest: digest })
    })
  }
  function test() {
    return execute(async () => {
      await qqTest()
      feedback.value = 'QQ 已接受测试消息，请查看私聊。'
    })
  }
  async function unbind() {
    try {
      await ElMessageBox.confirm('停止 QQ 推送和收图，已录入的错题会保留。', '解除 QQ 绑定', {
        confirmButtonText: '解除绑定',
        cancelButtonText: '取消'
      })
    } catch {
      return
    }
    await execute(async () => {
      await qqUnbind()
      state.value = await qqStatus()
      clearCode()
    })
  }
  onMounted(load)
  onBeforeUnmount(() => {
    disposed = true
    clearCode()
  })
</script>
<style scoped>
  .bot-row {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
    min-height: 36px;
  }
  .right {
    margin-left: auto;
  }
  code {
    user-select: all;
    letter-spacing: 0.06em;
    padding: 8px 12px;
    background: var(--el-fill-color-light);
    border-radius: 8px;
  }
  .delivery,
  p {
    font-size: 13px;
    line-height: 1.8;
    margin: 0 0 10px;
    color: var(--el-text-color-secondary);
    overflow-wrap: anywhere;
  }
  p[role] {
    color: var(--el-text-color-primary);
    margin: 12px 0 0;
  }
</style>
