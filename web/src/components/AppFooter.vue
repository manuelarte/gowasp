<template>
  <v-footer
    app
    class="app-footer"
    height="44"
  >
    <span class="footer-brand">GOWASP</span>
    <span class="footer-separator">/</span>
    <span class="footer-copy">Security learning lab</span>
    <a
      v-for="item in items"
      :key="item.title"
      class="d-inline-block mx-2 social-link"
      :href="item.href"
      rel="noopener noreferrer"
      target="_blank"
      :title="item.title"
    >
      <v-icon
        :icon="item.icon"
        :size="item.icon === '$vuetify' ? 24 : 16"
      />
    </a>
  </v-footer>
</template>

<script setup lang="ts">
  const items = [
    {
      title: 'GOwasp GitHub',
      icon: `mdi-github`,
      href: 'https://github.com/manuelarte/gowasp',
    },
  ]
</script>

<style scoped lang="sass">
.app-footer
  border-top: 1px solid rgba(var(--v-theme-primary), .10)
  color: rgba(var(--v-theme-on-surface), .48)
  font-size: .76rem

.footer-brand
  color: rgba(var(--v-theme-primary), .9)
  font-weight: 800
  letter-spacing: .08em

.footer-separator
  margin: 0 8px
  opacity: .45

.social-link
  margin-left: auto

  :deep(.v-icon)
    color: rgba(var(--v-theme-on-background), var(--v-disabled-opacity))
    text-decoration: none
    transition: .2s ease-in-out

  &:hover :deep(.v-icon)
    color: rgb(var(--v-theme-primary))
</style>
