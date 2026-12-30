<template>
  <section class="wx-panel" aria-labelledby="weixin-title">
    <div class="wx-top">
      <div class="wx-icon" aria-hidden="true"
        ><ElIcon><ChatDotRound /></ElIcon
      ></div>
      <div class="wx-copy">
        <h2 id="weixin-title">微信发图记错题</h2>
        <p v-if="state?.active">已连接 · 发图存到「{{ state.defaultBook || '默认错题本' }}」</p>
        <p v-else>一次扫码，之后直接把图片发给微信里的机器人。</p>
      </div>
      <ElButton
        v-if="!state?.active"
        class="wx-start"
        type="success"
        :disabled="!!qr || !state"
        :loading="loading"
        @click="start"
      >
        {{ state?.bound ? '重新扫码' : '扫码绑定' }}
      </ElButton>
      <ElButton
        v-else
        circle
        text
        :icon="Refresh"
        aria-label="刷新微信连接状态"
        @click="refresh"
        :loading="loading"
      />
    </div>
    <div v-if="qr" class="wx-pair">
      <img :src="qr" alt="请用自己的微信扫码绑定" :draggable="false" />
      <div class="wx-instructions">
        <strong>{{
          waitingPIN ? '手机端需要验证' : scanned ? '已扫码，请在手机上确认' : '使用微信扫一扫'
        }}</strong>
        <p>仅用自己的微信扫码，确认绑定到当前 Bigo 账号。请勿把二维码转发给他人。</p>
        <ElInput
          v-if="waitingPIN"
          v-model="pin"
          type="password"
          autocomplete="one-time-code"
          inputmode="numeric"
          maxlength="10"
          placeholder="输入微信显示的数字"
          @keydown.enter="confirmPIN"
        />
        <div class="wx-controls">
          <ElButton v-if="waitingPIN" type="success" :disabled="!pin" @click="confirmPIN"
            >确认</ElButton
          >
          <ElButton text @click="stop">取消</ElButton>
        </div>
      </div>
    </div>
    <p v-if="problem || state?.problem" role="alert" class="wx-error">
      {{ problem || state?.problem }}
      <ElButton text type="primary" :disabled="loading" @click="refresh">刷新</ElButton>
    </p>
    <div class="wx-bottom">
      <div>
        <p>直接发题图，无需口令。发「错题本」查看列表，发「切换 高数」更换默认本。</p>
        <p v-if="state?.lastMessage">上次处理：{{ state.lastMessage }}</p>
        <p v-else>仅处理绑定人的机器人私聊。题图会交给 Bigo 已配置的 AI 识别并存入错题本。</p>
      </div>
      <ElButton v-if="state?.bound" text type="danger" :disabled="loading" @click="unbind"
        >解除绑定</ElButton
      >
    </div>
  </section>
</template>
<script setup lang="ts">
  import { ChatDotRound, Refresh } from '@element-plus/icons-vue'
  import { ElMessageBox } from 'element-plus'
  import { wxStatus, wxNewQR, wxPoll, wxUnbind, type WeixinBindingStatus } from '@/api/qq-bot'

  const state = ref<WeixinBindingStatus>()
  const loading = ref(false)
  const problem = ref('')
  const qr = ref('')
  const pin = ref('')
  const scanned = ref(false)
  const waitingPIN = ref(false)
  let session = ''
  let generation = 0
  let timer: ReturnType<typeof setTimeout> | undefined
  let controller: AbortController | undefined
  function stop() {
    generation++
    controller?.abort()
    clearTimeout(timer)
    session = ''
    qr.value = ''
    pin.value = ''
    waitingPIN.value = false
    scanned.value = false
    loading.value = false
  }
  async function refresh() {
    stop()
    const current = generation
    loading.value = true
    problem.value = ''
    try {
      const result = await wxStatus()
      if (current === generation) state.value = result
    } catch (e) {
      if (current === generation)
        problem.value = e instanceof Error ? e.message : '微信状态读取失败'
    } finally {
      if (current === generation) loading.value = false
    }
  }
  async function start() {
    if (loading.value || qr.value) return
    stop()
    const current = generation
    loading.value = true
    problem.value = ''
    try {
      const result = await wxNewQR()
      if (current !== generation) return
      session = result.loginId
      qr.value = result.image
      void poll(current)
    } catch (e) {
      if (current === generation) problem.value = e instanceof Error ? e.message : '二维码获取失败'
    } finally {
      if (current === generation) loading.value = false
    }
  }
  async function poll(current: number) {
    if (current !== generation || !session) return
    controller = new AbortController()
    const code = pin.value
    pin.value = ''
    try {
      const result = await wxPoll(session, code, controller.signal)
      if (current !== generation) return
      if (result.status === 'confirmed') {
        await refresh()
        return
      }
      if (result.status === 'pin') {
        waitingPIN.value = true
        return
      }
      if (result.status === 'scaned') scanned.value = true
      timer = setTimeout(() => void poll(current), 1200)
    } catch (e) {
      if (current !== generation) return
      stop()
      problem.value = e instanceof Error ? e.message : '连接中断，请重新获取二维码'
    }
  }
  function confirmPIN() {
    if (!waitingPIN.value || !pin.value) return
    waitingPIN.value = false
    void poll(generation)
  }
  async function unbind() {
    try {
      await ElMessageBox.confirm('停止接收微信题图？已记录的错题会保留。', '解除微信绑定', {
        confirmButtonText: '解除绑定',
        cancelButtonText: '取消'
      })
    } catch {
      return
    }
    stop()
    loading.value = true
    try {
      await wxUnbind()
      await refresh()
    } catch (e) {
      problem.value = e instanceof Error ? e.message : '请稍后重试'
    } finally {
      loading.value = false
    }
  }
  onMounted(refresh)
  onBeforeUnmount(stop)
</script>
<style scoped lang="scss">
  .wx-panel {
    padding: 22px;
    border-radius: 14px;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    min-width: 0;
  }
  .wx-top,
  .wx-bottom,
  .wx-controls {
    display: flex;
    gap: 12px;
    align-items: center;
    flex-wrap: wrap;
  }
  .wx-copy,
  .wx-bottom > div {
    flex: 1;
    min-width: 150px;
  }
  .wx-icon {
    display: grid;
    place-items: center;
    width: 42px;
    height: 42px;
    border-radius: 13px;
    font-size: 24px;
    color: #0e9257;
    background: #e7f8ef;
  }
  h2 {
    font-size: 17px;
    font-weight: 600;
    margin: 0;
    color: var(--el-text-color-primary);
  }
  p {
    font-size: 13px;
    line-height: 1.7;
    color: var(--el-text-color-secondary);
    margin: 4px 0 0;
    overflow-wrap: anywhere;
  }
  .wx-bottom {
    padding-top: 12px;
    margin-top: 16px;
    border-top: 1px solid var(--el-border-color-lighter);
  }
  .wx-start {
    background: #118755;
    border-color: #118755;
    height: 40px;
  }
  .wx-pair {
    display: flex;
    gap: 24px;
    align-items: center;
    justify-content: center;
    background: var(--el-fill-color-light);
    margin-top: 20px;
    border-radius: 12px;
    padding: 20px;
  }
  .wx-pair img {
    padding: 16px;
    background: #fff;
    width: 210px;
    max-width: 100%;
    border-radius: 12px;
  }
  .wx-instructions {
    max-width: 255px;
    display: grid;
    gap: 8px;
  }
  .wx-error {
    color: var(--el-color-danger);
    margin-top: 12px;
  }
  @media (prefers-reduced-motion: no-preference) {
    .wx-pair {
      animation: wx-in 0.2s ease-out;
    }
  }
  @keyframes wx-in {
    from {
      opacity: 0;
      transform: translateY(-5px);
    }
    to {
      opacity: 1;
      transform: none;
    }
  }
  @media (max-width: 580px) {
    .wx-panel {
      padding: 16px;
    }
    .wx-pair {
      flex-direction: column;
      gap: 16px;
      padding: 16px;
    }
    .wx-start {
      width: 100%;
    }
    .wx-controls {
      justify-content: center;
    }
  }
</style>
