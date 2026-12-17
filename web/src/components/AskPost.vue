<script setup lang="ts">
  import axios from 'axios'
  import { backendClient } from '@/stores/app'

  const props = defineProps<{ postId: number }>()
  const question = ref('Summarize this post in one-two sentences.')
  const answer = ref<string | null>(null)
  const error = ref<string | null>(null)
  const loading = ref(false)

  async function submit () {
    if (!question.value.trim() || question.value.length > 2000 || loading.value) return
    loading.value = true
    answer.value = null
    error.value = null
    try {
      answer.value = await backendClient.askPost(props.postId, question.value)
    } catch (error_) {
      error.value = axios.isAxiosError(error_)
        ? error_.response?.data?.message || error_.message
        : 'Failed to ask the assistant'
    } finally {
      loading.value = false
    }
  }
</script>

<template>
  <v-card class="card ai-card" prepend-icon="mdi-auto-fix" title="Ask AI about this post">
    <v-form @submit.prevent="submit">
      <v-card-text>
        <v-textarea
          v-model="question"
          class="question"
          counter="2000"
          label="Question"
          maxlength="2000"
          rows="2"
        />
        <v-alert v-if="error" :text="error" type="error" variant="tonal" />
        <div v-if="answer" class="answer mt-4">{{ answer }}</div>
      </v-card-text>
      <v-card-actions>
        <v-btn
          :disabled="!question.trim() || loading"
          :loading="loading"
          type="submit"
        >Ask</v-btn>
      </v-card-actions>
    </v-form>
  </v-card>
</template>

<style scoped lang="sass">
.ai-card
  border: 1px solid rgba(var(--v-border-color), var(--v-border-opacity))

.question
  max-width: 40rem

.question :deep(.v-field)
  border: 2px solid transparent
  border-radius: 6px
  background: linear-gradient(rgb(var(--v-theme-surface)), rgb(var(--v-theme-surface))) padding-box, linear-gradient(120deg, #a78bfa, #60a5fa, #c4b5fd) border-box

.answer
  white-space: pre-wrap
</style>
