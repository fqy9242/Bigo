<template>
  <div class="ai-chat-composer" @paste="handleImagePaste">
    <div v-if="pendingImage" class="attachment-preview">
      <img
        :src="pendingImage.previewUrl"
        class="attachment-image"
        draggable="false"
        alt="待发送图片"
      />
      <div class="attachment-copy">
        <strong>{{ pendingImage.file.name }}</strong>
        <span :class="['attachment-status', `is-${pendingImage.status}`]">
          {{ attachmentStatusText }}
        </span>
      </div>
      <ElButton
        text
        circle
        title="移除图片"
        aria-label="移除图片"
        :disabled="streaming"
        @click="clearPendingImage"
      >
        <ElIcon><Close /></ElIcon>
      </ElButton>
    </div>

    <ElInput
      v-model="messageText"
      class="composer-input"
      type="textarea"
      :rows="rows"
      :maxlength="4000"
      resize="none"
      :disabled="disabled || streaming"
      :placeholder="placeholder"
      @keydown.enter.exact.prevent="submit"
    />

    <div class="composer-actions">
      <div class="composer-tools">
        <input
          ref="imageInputRef"
          class="image-input"
          type="file"
          accept="image/png,image/jpeg,image/webp,image/gif"
          @change="handleImageInputChange"
        />
        <ElTooltip content="上传图片" placement="top">
          <ElButton
            circle
            text
            title="上传图片"
            aria-label="上传图片"
            :disabled="disabled || streaming"
            @click="imageInputRef?.click()"
          >
            <ElIcon><Picture /></ElIcon>
          </ElButton>
        </ElTooltip>
        <span v-if="pendingImage?.status === 'uploading'" class="uploading-copy">图片上传中</span>
      </div>

      <ElButton
        v-if="streaming"
        type="danger"
        plain
        @click="emit('stop')"
      >
        停止
      </ElButton>
      <ElButton
        v-else
        type="primary"
        :disabled="disabled || !canSend"
        :loading="pendingImage?.status === 'uploading'"
        @click="submit"
      >
        发送
      </ElButton>
    </div>
  </div>
</template>

<script setup lang="ts">
  import { Close, Picture } from '@element-plus/icons-vue'
  import { useAiChatImage } from '@/composables/useAiChatImage'

  defineOptions({ name: 'AiChatComposer' })

  const props = withDefaults(
    defineProps<{
      streaming?: boolean
      disabled?: boolean
      rows?: number
      placeholder?: string
    }>(),
    {
      streaming: false,
      disabled: false,
      rows: 4,
      placeholder: '输入问题'
    }
  )

  const emit = defineEmits<{
    send: [payload: { message: string; imageUrl?: string }]
    stop: []
  }>()

  const messageText = ref('')
  const {
    imageInputRef,
    pendingImage,
    clearPendingImage,
    handleImageInputChange,
    handleImagePaste
  } = useAiChatImage()

  const canSend = computed(
    () =>
      Boolean(messageText.value.trim()) ||
      (pendingImage.value?.status === 'ready' && Boolean(pendingImage.value.uploadedUrl))
  )

  const attachmentStatusText = computed(() => {
    if (pendingImage.value?.status === 'uploading') return '上传中'
    if (pendingImage.value?.status === 'error') return pendingImage.value.error || '上传失败'
    return '已就绪'
  })

  function submit(): void {
    if (props.disabled || props.streaming || !canSend.value) return
    if (pendingImage.value?.status === 'uploading') {
      ElMessage.warning('请等待图片上传完成')
      return
    }

    emit('send', {
      message: messageText.value.trim(),
      imageUrl: pendingImage.value?.uploadedUrl
    })
    messageText.value = ''
    clearPendingImage()
  }

  defineExpose({
    clear: () => {
      messageText.value = ''
      clearPendingImage()
    }
  })
</script>

<style lang="scss" scoped>
  .ai-chat-composer {
    overflow: hidden;
    background: #fff;
    border: 1px solid #d9dee7;
    border-radius: 8px;
    transition:
      border-color 0.2s ease,
      box-shadow 0.2s ease;

    &:focus-within {
      border-color: var(--el-color-primary);
      box-shadow: 0 0 0 3px rgb(37 99 235 / 10%);
    }
  }

  .attachment-preview {
    display: grid;
    grid-template-columns: 48px minmax(0, 1fr) auto;
    gap: 10px;
    align-items: center;
    padding: 10px 12px;
    margin: 10px 10px 0;
    background: #f7f8fa;
    border: 1px solid #e5e7eb;
    border-radius: 6px;
  }

  .attachment-image {
    width: 48px;
    height: 48px;
    object-fit: cover;
    border-radius: 4px;
  }

  .attachment-copy {
    display: flex;
    min-width: 0;
    flex-direction: column;
    gap: 4px;

    strong {
      overflow: hidden;
      font-size: 12px;
      color: #374151;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  }

  .attachment-status {
    font-size: 11px;

    &.is-ready {
      color: #047857;
    }

    &.is-uploading {
      color: #2563eb;
    }

    &.is-error {
      color: #b91c1c;
    }
  }

  .composer-input {
    :deep(.el-textarea__inner) {
      padding: 12px 14px;
      color: #1f2937;
      background: transparent;
      border: 0;
      box-shadow: none;
    }
  }

  .composer-actions {
    display: flex;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
    padding: 8px 10px 10px;
  }

  .composer-tools {
    display: flex;
    gap: 8px;
    align-items: center;
  }

  .image-input {
    display: none;
  }

  .uploading-copy {
    font-size: 12px;
    color: #64748b;
  }

  @media (max-width: 640px) {
    .attachment-preview {
      grid-template-columns: 42px minmax(0, 1fr) auto;
    }

    .attachment-image {
      width: 42px;
      height: 42px;
    }
  }
</style>
