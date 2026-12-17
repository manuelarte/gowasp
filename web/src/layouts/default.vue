<template>
  <v-toolbar class="app-toolbar" density="comfortable" flat>
    <template #prepend>
      <v-btn aria-label="GoWASP home" class="brand-mark" icon to="/">
        <v-img alt="" height="36" src="/gowasp.webp" width="36" />
      </v-btn>
    </template>
    <v-toolbar-title class="brand-title">
      <span>GO</span><strong>WASP</strong>
      <small>Security Lab</small>
    </v-toolbar-title>
    <template #append>
      <div v-if="!user" class="d-flex ga-1">
        <v-btn v-if="!user" prepend-icon="mdi-login" to="/login" variant="text">
          Login
        </v-btn>
      </div>
      <v-menu v-else>
        <template #activator="{ props }">
          <v-btn class="profile-button" v-bind="props" variant="text">
            <v-avatar id="avatar" color="primary" size="38">
              <span class="text-body-1 font-weight-bold">{{ getInitials(user) }}</span>
            </v-avatar>
            <span class="profile-name">{{ user.username }}</span>
            <v-icon icon="mdi-chevron-down" size="18" />
          </v-btn>
        </template>

        <v-list class="profile-menu" min-width="190">
          <v-list-item prepend-icon="mdi-logout" title="Log out" @click="userStore.logout()" />
        </v-list>
      </v-menu>
    </template>
  </v-toolbar>
  <v-main class="app-main">
    <div class="app-content">
      <router-view />
    </div>
  </v-main>

  <AppFooter />
</template>

<script lang="ts" setup>
  import { getInitials } from '@/models/users.model.ts'
  import router from '@/router'
  import { useUserStore } from '@/stores/app'

  // TODO(manuelarte): this is all over the place
  const userStore = useUserStore()
  userStore.$subscribe((_, state) => {
    if (!state.user) {
      router.push('/login')
    }
    user.value = state.user
  })

  const user = ref(userStore.user)

  onMounted(() => {
    if (!user.value) {
      router.push('/login')
    }
  })
</script>

<style scoped lang="sass">
.app-toolbar
  border-bottom: 1px solid rgba(var(--v-theme-primary), .16)
  background: rgba(var(--v-theme-surface), .92) !important
  backdrop-filter: blur(18px)
  position: sticky
  top: 0
  z-index: 10

.brand-mark
  width: 44px
  height: 44px
  border-radius: 12px
  margin-right: 8px

.brand-title
  letter-spacing: .02em
  font-size: 1.12rem

  strong
    color: rgb(var(--v-theme-primary))

  small
    display: block
    color: rgba(var(--v-theme-on-surface), .58)
    font-size: .68rem
    letter-spacing: .16em
    margin-top: -2px
    text-transform: uppercase

.profile-button
  height: 52px
  border-radius: 14px
  text-transform: none
  letter-spacing: 0

.profile-name
  margin: 0 6px

.profile-menu
  border: 1px solid rgba(var(--v-theme-primary), .14)
  border-radius: 12px

.app-main
  min-height: calc(100vh - 40px)
  background: rgb(var(--v-theme-background))

.app-content
  width: min(1120px, calc(100% - 40px))
  margin: 0 auto
  padding: 40px 0 64px

@media (max-width: 600px)
  .app-content
    width: min(100% - 24px, 1120px)
    padding-top: 24px

  .profile-name
    display: none

  .brand-title small
    display: none
</style>
