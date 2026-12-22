<template>
  <section class="paper-self-assessment" aria-label="作答方式与纸上自评">
    <div class="paper-self-mode">
      <ElSegmented
        :model-value="mode"
        :options="modeOptions"
        :disabled="busy"
        @change="changeMode"
      />
      <span v-if="mode === 'paper'" class="paper-self-hint">纸上做完，直接记录整题对错</span>
    </div>
    <div v-if="mode === 'paper'" class="paper-self-actions">
      <ElButton :disabled="busy" @click="emit('reference')">{{
        referenceVisible ? '收起答案' : '对照答案'
      }}</ElButton>
      <template v-if="!answered || editing">
        <ElButton
          type="success"
          :loading="busy && manualChoice === true"
          :disabled="busy"
          @click="emit('manual', true)"
          >我做对了</ElButton
        >
        <ElButton
          type="danger"
          plain
          :loading="busy && manualChoice === false"
          :disabled="busy"
          @click="emit('manual', false)"
          >我做错了</ElButton
        >
      </template>
      <template v-else>
        <ElTag :type="correct ? 'success' : 'danger'" effect="plain"
          >已记录：{{ correct ? '答对' : '答错' }}</ElTag
        >
        <ElButton link type="primary" :disabled="busy" @click="emit('edit')">修改判定</ElButton>
      </template>
      <span v-if="editing" class="paper-self-hint">重新标记会新增记录，旧记录保留</span>
    </div>
  </section>
</template>

<script setup lang="ts">
  import type { WrittenAnswerMode } from '@/utils/bigo/paper-practice'

  withDefaults(
    defineProps<{
      mode: WrittenAnswerMode
      answered?: boolean
      correct?: boolean
      editing?: boolean
      busy?: boolean
      manualChoice?: boolean
      referenceVisible?: boolean
    }>(),
    { answered: false, correct: false, editing: false, busy: false, referenceVisible: false }
  )
  const emit = defineEmits<{
    (event: 'update:mode', value: WrittenAnswerMode): void
    (event: 'manual', correct: boolean): void
    (event: 'reference'): void
    (event: 'edit'): void
  }>()
  const modeOptions = [
    { label: '纸上作答', value: 'paper' },
    { label: '在线作答', value: 'online' }
  ]
  const changeMode = (value: unknown) =>
    emit('update:mode', value === 'online' ? 'online' : 'paper')
</script>

<style scoped>
  .paper-self-assessment {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
    align-items: center;
    justify-content: space-between;
    padding: 12px;
    margin-bottom: 16px;
    background: var(--el-fill-color-extra-light);
    border: 1px solid var(--el-border-color-light);
    border-radius: 8px;
  }

  .paper-self-mode,
  .paper-self-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
  }

  .paper-self-actions :deep(.el-button) {
    margin-left: 0;
  }

  .paper-self-hint {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }

  @media (width <= 640px) {
    .paper-self-assessment {
      align-items: stretch;
    }

    .paper-self-mode,
    .paper-self-actions {
      width: 100%;
    }

    .paper-self-hint {
      width: 100%;
    }

    .paper-self-actions :deep(.el-button:not(.is-link)) {
      flex: 1;
    }
  }
</style>
