<template>
  <main class="login-page">
    <section aria-label="GoWASP introduction" class="login-brand">
      <v-img alt="" class="login-mascot" src="/gowasp.webp" />
      <div>
        <p class="brand-kicker">OWASP training platform</p>
        <h1>Learn security<br><span>by doing.</span></h1>
        <p>Explore realistic application vulnerabilities in a safe, purpose-built lab environment.</p>
      </div>
    </section>

    <v-card class="login-card" elevation="0">
      <div class="login-heading">
        <p class="brand-kicker">GO<span>WASP</span></p>
        <h2>Welcome back</h2>
        <p>Sign in or create a training account.</p>
      </div>

      <v-form ref="form" v-model="valid" fast-fail @submit.prevent>
        <v-text-field
          v-model="username"
          autocomplete="username"
          density="comfortable"
          label="Username"
          prepend-inner-icon="mdi-account-outline"
          required
          :rules="usernameRules"
          variant="outlined"
        />

        <v-text-field
          v-model="password"
          :append-inner-icon="!visible ? 'mdi-eye-off' : 'mdi-eye'"
          autocomplete="current-password"
          density="comfortable"
          label="Password"
          prepend-inner-icon="mdi-lock-outline"
          required
          :type="visible ? 'text' : 'password'"
          variant="outlined"
          @click:append-inner="visible = !visible"
        />

        <v-btn
          block
          class="login-button"
          color="primary"
          :disabled="!valid || loadingNewUser"
          :loading="loadingExistingUser"
          size="large"
          type="submit"
          @click="login"
        >
          Sign in
        </v-btn>

        <div class="divider"><span>or</span></div>

        <v-btn
          block
          class="create-button"
          :disabled="!valid || loadingExistingUser"
          :loading="loadingNewUser"
          size="large"
          type="submit"
          variant="outlined"
          @click="signup"
        >
          Create new account
        </v-btn>
      </v-form>

      <v-alert
        v-if="err"
        class="error-alert"
        density="compact"
        icon="mdi-alert-circle-outline"
        type="error"
        variant="tonal"
      >
        {{ err }}
      </v-alert>
    </v-card>
  </main>
</template>

<script setup lang="ts">
  import router from '@/router'
  import { backendClient, useUserStore } from '@/stores/app'

  const valid = ref(false)
  const visible = ref(false)
  const loadingExistingUser = ref(false)
  const loadingNewUser = ref(false)
  const err = ref<string | null>(null)

  const form = ref()
  const username = ref('')
  const usernameRules = [
    (value: string | null) => {
      if ((value?.length ?? 0) < 3) return 'Username name must be at least 3 characters.'
      if ((value?.length ?? 0) > 21) return 'Username name must be at most 20 characters.'
      return true
    },
  ]
  const password = ref('')

  const userStore = useUserStore()

  const loading = computed(() => {
    return loadingExistingUser.value || loadingNewUser.value
  })

  async function login () {
    err.value = null
    loadingExistingUser.value = true
    backendClient.login(username.value, password.value)
      .then(user => {
        userStore.setUser(user)
        router.push('/')
      })
      .catch(error => err.value = error.message)
      .finally(
        () => loadingExistingUser.value = false,
      )
  }

  async function signup () {
    err.value = null
    loadingNewUser.value = true
    backendClient.signup(username.value, password.value)
      .then(user => {
        userStore.setUser(user)
        router.push('/')
      })
      .catch(error => err.value = error.message)
      .finally(
        () => loadingNewUser.value = false,
      )
  }
</script>

<style scoped lang="sass">
.login-page
  min-height: calc(100vh - 180px)
  display: grid
  grid-template-columns: minmax(0, 1fr) minmax(380px, 460px)
  align-items: center
  gap: clamp(32px, 7vw, 96px)

.login-brand
  min-height: 520px
  display: flex
  flex-direction: column
  justify-content: space-between
  padding: 48px
  border: 1px solid rgba(var(--v-theme-primary), .15)
  border-radius: 28px
  background: rgba(var(--v-theme-surface), .72)
  overflow: hidden

.login-mascot
  width: 160px
  align-self: flex-end
  filter: drop-shadow(0 20px 30px rgba(0, 0, 0, .32))

.brand-kicker
  color: rgb(var(--v-theme-primary))
  font-size: .72rem
  font-weight: 800
  letter-spacing: .16em
  text-transform: uppercase
  margin: 0 0 12px

  span
    color: rgb(var(--v-theme-secondary))

.login-brand h1
  font-size: clamp(3rem, 6vw, 5.25rem)
  line-height: .96
  letter-spacing: -.05em
  margin: 0

  span
    color: rgb(var(--v-theme-primary))

.login-brand p:last-child
  max-width: 520px
  color: rgba(var(--v-theme-on-surface), .68)
  font-size: 1.05rem
  line-height: 1.7
  margin: 20px 0 0

.login-card
  border: 1px solid rgba(var(--v-theme-primary), .14)
  border-radius: 22px
  padding: 40px
  background: rgba(var(--v-theme-surface), .92)

.login-heading
  margin-bottom: 28px

  h2
    font-size: 1.75rem
    margin: 0

  p:last-child
    color: rgba(var(--v-theme-on-surface), .58)
    margin: 6px 0 0

.login-button
  height: 48px
  font-weight: 750
  letter-spacing: .01em

.create-button
  height: 48px
  border-color: rgba(var(--v-theme-primary), .36)

.divider
  height: 46px
  display: flex
  align-items: center
  color: rgba(var(--v-theme-on-surface), .45)
  font-size: .78rem

  &::before, &::after
    content: ''
    height: 1px
    flex: 1
    background: rgba(var(--v-theme-on-surface), .10)

  span
    padding: 0 12px

.error-alert
  margin-top: 18px
  border-radius: 10px

@media (max-width: 900px)
  .login-page
    grid-template-columns: 1fr
    max-width: 520px
    margin: 0 auto

  .login-brand
    min-height: 300px
    padding: 32px

  .login-mascot
    width: 110px

@media (max-width: 520px)
  .login-brand
    display: none

  .login-card
    padding: 28px 20px
</style>
