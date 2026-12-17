<script setup lang="ts">
  import type { Page } from '@/models/http.model'
  import type { Post } from '@/models/posts.model'
  import router from '@/router'
  import { backendClient, useUserStore } from '@/stores/app.ts'

  const client = backendClient

  // TODO(manuelarte): this is all over the place
  const userStore = useUserStore()
  userStore.$subscribe((_, state) => {
    if (!state.user) {
      router.push('/login')
    }
    user.value = state.user
  })

  const user = ref(userStore.user)

  const loadingIntro = ref(true)
  const intro = ref<string | null>(null)

  const page = ref(1)
  const loadingPosts = ref(true)
  const postsPage = ref<Page<Post> | null>(null)
  const errorLoadingPostPage = ref<string | null>(null)
  const placeholderCount = computed(() =>
    postsPage.value
      ? Math.max(postsPage.value._metadata.size - postsPage.value.data.length, 0)
      : 0
  )

  watch(page, () => {
    loadPosts()
  })

  async function loadPosts () {
    loadingPosts.value = true
    client.getPosts(page.value - 1)
      .then(pp => postsPage.value = pp)
      .catch(error => errorLoadingPostPage.value = error)
      .finally(() => loadingPosts.value = false)
  }

  onMounted(() => {
    loadingIntro.value = true
    client.getStaticPost('intro.txt')
      .then(i => intro.value = i)
      .finally(() => loadingIntro.value = false)

    loadPosts()
  })
</script>

<template>
  <section class="welcome-page">
    <header class="welcome-header">
      <div>
        <p class="eyebrow"><v-icon icon="mdi-shield-check-outline" size="16" /> Security training environment</p>
        <h1>Welcome back, <span>{{ user?.username }}</span></h1>
        <p class="subtitle">Explore vulnerable patterns, understand the risks, and learn how to secure them.</p>
      </div>
      <v-img alt="GoWASP mascot" class="mascot" src="/gowasp.webp" />
    </header>

    <v-alert
      class="lab-warning"
      density="comfortable"
      icon="mdi-information-outline"
      type="warning"
      variant="tonal"
    >
      <template #title>Password</template>
      Stored password value/hash for this session: <code>{{ user?.password }}</code>
    </v-alert>

    <div class="content-grid">
      <v-card class="intro-card" elevation="0">
        <div class="card-heading">
          <div class="heading-icon"><v-icon icon="mdi-book-open-page-variant-outline" /></div>
          <div>
            <p class="eyebrow">Start here</p>
            <h2>Introduction</h2>
          </div>
        </div>
        <v-progress-linear v-if="loadingIntro" color="primary" indeterminate />
        <v-card-text v-else class="intro-text">{{ intro }}</v-card-text>
      </v-card>

      <v-card class="posts-card" elevation="0">
        <div class="card-heading">
          <div class="heading-icon"><v-icon icon="mdi-text-box-outline" /></div>
          <div>
            <p class="eyebrow">Latest activity</p>
            <h2>Posts</h2>
          </div>
        </div>

        <v-skeleton-loader v-if="loadingPosts" type="list-item-two-line@3" />
        <template v-else-if="postsPage">
          <v-list class="post-list" lines="two">
            <v-list-item
              v-for="post in postsPage.data"
              :key="post.id"
              class="post-list-item"
              prepend-icon="mdi-file-document-outline"
              :value="post"
              @click="router.push(`/posts/${post.id}`)"
            >
              <template #prepend>
                <div class="post-icon"><v-icon icon="mdi-file-document-outline" /></div>
              </template>
              <v-list-item-title>{{ post.title }}</v-list-item-title>
              <v-list-item-subtitle>Open article</v-list-item-subtitle>
              <template #append>
                <v-icon icon="mdi-arrow-right" size="18" />
              </template>
            </v-list-item>
            <v-list-item
              v-for="placeholder in placeholderCount"
              :key="`placeholder-${placeholder}`"
              class="post-list-placeholder"
              aria-hidden="true"
              disabled
            />
          </v-list>

          <v-pagination
            v-if="postsPage._metadata?.totalPages > 1"
            v-model="page"
            class="pagination"
            :length="postsPage._metadata.totalPages"
            rounded="circle"
            size="small"
          />
        </template>
      </v-card>
    </div>
  </section>
</template>

<style scoped lang="sass">
.welcome-page
  display: flex
  flex-direction: column
  gap: 24px

.welcome-header
  min-height: 180px
  display: flex
  align-items: center
  justify-content: space-between
  padding: 28px 36px
  border: 1px solid rgba(var(--v-theme-primary), .16)
  border-radius: 24px
  background: linear-gradient(135deg, rgba(var(--v-theme-primary), .12), rgba(var(--v-theme-surface), .75))
  overflow: hidden

.eyebrow
  color: rgb(var(--v-theme-primary))
  font-size: .72rem
  font-weight: 800
  letter-spacing: .13em
  text-transform: uppercase
  margin: 0 0 8px

.welcome-header h1
  font-size: clamp(2rem, 5vw, 3.25rem)
  line-height: 1.05
  margin: 0

  span
    color: rgb(var(--v-theme-primary))

.subtitle
  color: rgba(var(--v-theme-on-surface), .68)
  max-width: 580px
  margin: 14px 0 0

.mascot
  width: 150px
  max-width: 22%
  filter: drop-shadow(0 18px 24px rgba(0, 0, 0, .28))

.lab-warning
  border: 1px solid rgba(var(--v-theme-warning), .22)
  border-radius: 14px

  code
    color: rgb(var(--v-theme-on-surface))
    overflow-wrap: anywhere

.content-grid
  display: grid
  grid-template-columns: 1fr 1.15fr
  gap: 20px

.intro-card, .posts-card
  border: 1px solid rgba(var(--v-theme-primary), .13)
  border-radius: 18px
  background: rgba(var(--v-theme-surface), .82)

.card-heading
  display: flex
  align-items: center
  gap: 12px
  padding: 22px 22px 16px

.heading-icon
  width: 44px
  height: 44px
  display: grid
  place-items: center
  border-radius: 12px
  color: rgb(var(--v-theme-primary))
  background: rgba(var(--v-theme-primary), .12)

.card-heading h2
  font-size: 1.15rem
  margin: 0

.card-heading .eyebrow
  margin-bottom: 2px

.intro-text
  color: rgba(var(--v-theme-on-surface), .76)
  line-height: 1.75
  padding: 8px 22px 24px
  white-space: pre-wrap

.post-list
  padding: 0 10px 10px
  background: transparent

.post-list-placeholder
  min-height: 72px
  margin-bottom: 4px

.post-list-item
  min-height: 72px
  border-radius: 12px
  margin-bottom: 4px
  transition: background .16s ease, transform .16s ease

  &:hover
    background: rgba(var(--v-theme-primary), .08)
    transform: translateX(2px)

.post-icon
  width: 38px
  height: 38px
  display: grid
  place-items: center
  border-radius: 10px
  color: rgb(var(--v-theme-primary))
  background: rgba(var(--v-theme-primary), .10)
  margin-right: 12px

.pagination
  padding: 8px 12px 16px

@media (max-width: 800px)
  .welcome-header
    min-height: 150px
    padding: 24px

  .mascot
    width: 110px

  .content-grid
    grid-template-columns: 1fr
</style>
