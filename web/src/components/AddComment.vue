<script setup lang="ts">
  import type { Comment, Post } from '@/models/posts.model'
  import { getInitials } from '@/models/users.model.ts'
  import router from '@/router'
  import { backendClient, useUserStore } from '@/stores/app'

  const props = defineProps({
    post: {
      type: Object as PropType<Post>,
      required: true,
    },
    csrf: {
      type: String,
      required: true,
      validator: (v: string, _) => v.length > 0,
    },
  })

  const emits = defineEmits<{
    // Event to notify the parent component that the comment has been saved.
    'comment:saved': [Comment]
  }>()

  function submit () {
    const newComment = { comment: commentContent.value, userId: user.value!.id, csrf: props.csrf }
    isSaving.value = true
    errorSaving.value = null
    backendClient.postPostComment(props.post.id, newComment)
      .then(c => {
        errorSaving.value = null
        emits('comment:saved', c)
      })
      .catch(error => errorSaving.value = error.message)
      .finally(() => isSaving.value = false)
  }

  // TODO(manuelarte): this is all over the place
  const userStore = useUserStore()
  userStore.$subscribe((_, state) => {
    if (!state.user) {
      router.push('/login')
    }
    user.value = state.user!
  })
  const user = ref(userStore.user!)

  const rules = [(v: string | null) => (v?.length ?? 0) <= 1000 || 'Max 1000 characters']

  const valid = ref(false)
  const isSaving = ref(false)
  const errorSaving = ref<string | null>(null)
  const commentContent = ref('')
</script>

<template>
  <v-card class="add-comment-card" elevation="0">
    <template #prepend>
      <v-avatar id="avatar" color="secondary" size="44">
        <span class="text-body-1 font-weight-bold">{{ getInitials(user) }}</span>
      </v-avatar>
    </template>
    <template #title>
      <span class="comment-form-title">Add a comment</span>
    </template>
    <v-form v-model="valid" :type="submit" @submit.prevent="submit">
      <v-card-text>
        <v-textarea
          v-model="commentContent"
          class="comment-textarea"
          clearable
          counter
          label="Share your thoughts"
          :rules="rules"
          variant="outlined"
        />
      </v-card-text>

      <v-alert
        v-if="errorSaving"
        class="save-error"
        density="compact"
        type="error"
        variant="tonal"
      >
        {{ errorSaving }}
      </v-alert>

      <v-card-actions class="comment-actions">
        <v-spacer />
        <v-btn
          class="save-button"
          color="primary"
          :disabled="!valid || isSaving"
          :loading="isSaving"
          prepend-icon="mdi-send-outline"
          type="submit"
        >
          Post comment
        </v-btn>
      </v-card-actions>
    </v-form>
  </v-card>
</template>

<style scoped lang="sass">
.add-comment-card
  border: 1px solid rgba(var(--v-theme-primary), .12)
  border-radius: 16px
  background: rgba(var(--v-theme-surface), .78)

.comment-form-title
  font-weight: 800

.comment-textarea
  margin-top: 4px

.save-error
  margin: 0 16px

.comment-actions
  padding: 8px 16px 16px

.save-button
  text-transform: none
  letter-spacing: 0
  border-radius: 10px

#avatar
  user-select: none
</style>
