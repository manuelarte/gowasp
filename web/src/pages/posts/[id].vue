<script lang="ts">
  import { usePost } from '@/loaders/post'
  import { usePostComments } from '@/loaders/postComments'
  // eslint-disable-next-line unicorn/prefer-export-from
  export { usePost, usePostComments }
</script>

<script setup lang="ts">
  // eslint-disable-next-line import/first
  import type { Comment } from '@/models/posts.model'
  // eslint-disable-next-line import/first
  import { getInitials } from '@/models/users.model'

  const {
    data: post,
    isLoading: isLoadingPost,
    error: errorPost,
  } = usePost()

  const {
    data: csrfPostCommentsPageAndUsers,
    isLoading: isLoadingComments,
    error: errorComments,
    reload: reloadComments,
  } = usePostComments()

  function getUserInitials (userId: number): string {
    const user = csrfPostCommentsPageAndUsers.value.users[userId]
    return getInitials(user)
  }

  function onCommentSaved (_: Comment) {
    commentSavedSnackbar.value = true
    reloadComments()
  }

  const commentSavedSnackbar = ref(false)
</script>

<template>
  <article class="post-page">
    <v-skeleton-loader v-if="isLoadingPost" class="post-skeleton" type="heading, paragraph@4" />
    <v-alert v-else-if="errorPost" type="error" variant="tonal">Unable to load this post.</v-alert>
    <header v-else class="article-header">
      <v-btn class="back-button" prepend-icon="mdi-arrow-left" to="/" variant="text">
        Back to posts
      </v-btn>
      <p class="article-kicker">GOWASP article</p>
      <h1>{{ post.title }}</h1>
    </header>

    <v-card v-if="!isLoadingPost && !errorPost" class="article-content" elevation="0">
      <v-card-text>{{ post.content }}</v-card-text>
    </v-card>

    <section class="comments-section">
      <v-skeleton-loader v-if="isLoadingComments" type="article@2" />
      <template v-else>
        <div class="comments-heading">
          <p class="article-kicker">Discussion</p>
          <h2>
            Comments
            <span>{{ csrfPostCommentsPageAndUsers.commentsPage?.data.length ?? 0 }}</span>
          </h2>
        </div>

        <div class="comment-list">
          <v-card
            v-for="comment in csrfPostCommentsPageAndUsers.commentsPage?.data ?? []"
            :key="comment.id"
            class="comment-card"
            elevation="0"
          >
            <template #prepend>
              <v-avatar color="primary" size="44">
                <span class="text-body-1 font-weight-bold">{{ getUserInitials(comment.userId) }}</span>
              </v-avatar>
            </template>
            <template #title>
              <span class="comment-author">{{ csrfPostCommentsPageAndUsers.users[comment.userId].username }}</span>
            </template>
            <template #subtitle>
              {{ comment.postedAt }}
            </template>

            <!-- eslint-disable-next-line vue/no-v-text-v-html-on-component -->
            <v-card-text class="comment-text" v-html="comment.comment" />
          </v-card>
        </div>

        <AddComment
          class="comment-form"
          :csrf="csrfPostCommentsPageAndUsers.csrf"
          :post="post"
          @comment:saved="onCommentSaved"
        />
      </template>
    </section>
  </article>
  <v-snackbar
    v-model="commentSavedSnackbar"
    color="primary"
    timeout="1000"
  >
    Comment saved
  </v-snackbar>
</template>

<style scoped lang="sass">
.post-page
  max-width: 820px
  margin: 0 auto

.post-skeleton
  border: 1px solid rgba(var(--v-theme-primary), .12)
  border-radius: 18px

.article-header
  position: relative
  padding: 28px 32px 32px
  border: 1px solid rgba(var(--v-theme-primary), .14)
  border-radius: 22px
  background: linear-gradient(135deg, rgba(var(--v-theme-primary), .12), rgba(var(--v-theme-surface), .75))

  h1
    max-width: 700px
    font-size: clamp(2.25rem, 6vw, 4.25rem)
    line-height: 1
    letter-spacing: -.04em
    margin: 12px 0 0

.back-button
  margin: -12px 0 18px -12px
  color: rgba(var(--v-theme-on-surface), .68)
  text-transform: none
  letter-spacing: 0

.article-kicker
  color: rgb(var(--v-theme-primary))
  font-size: .72rem
  font-weight: 800
  letter-spacing: .14em
  text-transform: uppercase
  margin: 0

.article-content
  border: 1px solid rgba(var(--v-theme-primary), .12)
  border-radius: 18px
  margin-top: 18px
  background: rgba(var(--v-theme-surface), .82)

  :deep(.v-card-text)
    color: rgba(var(--v-theme-on-surface), .82)
    font-size: 1.08rem
    line-height: 1.82
    padding: 32px
    white-space: pre-wrap

.comments-section
  margin-top: 38px

.comments-heading
  margin-bottom: 14px

  h2
    font-size: 1.55rem
    margin: 4px 0 0

    span
      display: inline-grid
      width: 28px
      height: 28px
      place-items: center
      border-radius: 50%
      color: rgb(var(--v-theme-primary))
      background: rgba(var(--v-theme-primary), .12)
      font-size: .78rem
      vertical-align: middle

.comment-list
  display: flex
  flex-direction: column
  gap: 10px

.comment-card
  border: 1px solid rgba(var(--v-theme-primary), .12)
  border-radius: 16px
  background: rgba(var(--v-theme-surface), .78)

.comment-author
  font-weight: 800

.comment-text
  color: rgba(var(--v-theme-on-surface), .78)
  line-height: 1.7
  padding-top: 8px

.comment-form
  margin-top: 14px

@media (max-width: 600px)
  .article-header
    padding: 22px 20px 26px

  .article-content :deep(.v-card-text)
    padding: 24px 20px
</style>
