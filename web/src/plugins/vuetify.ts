/**
 * plugins/vuetify.ts
 *
 * Framework documentation: https://vuetifyjs.com`
 */

// Composables
import { createVuetify } from 'vuetify'
// Styles
import '@mdi/font/css/materialdesignicons.css'

import 'vuetify/styles'

// https://vuetifyjs.com/en/introduction/why-vuetify/#feature-guides
export default createVuetify({
  theme: {
    defaultTheme: 'gowaspDark',
    themes: {
      gowaspDark: {
        dark: true,
        colors: {
          'background': '#07111f',
          'surface': '#0d1b2d',
          'surface-bright': '#14243a',
          'surface-variant': '#1a2e47',
          'primary': '#4f9cf9',
          'primary-darken-1': '#2f7fe0',
          'secondary': '#6ed6c1',
          'error': '#ff6b78',
          'warning': '#f6bd60',
          'success': '#55d6a7',
          'info': '#67b7ff',
        },
      },
      gowaspLight: {
        dark: false,
        colors: {
          'background': '#f4f7fb',
          'surface': '#ffffff',
          'surface-bright': '#ffffff',
          'surface-variant': '#edf2f8',
          'primary': '#1769aa',
          'primary-darken-1': '#12558a',
          'secondary': '#168c7a',
          'error': '#c73e4d',
          'warning': '#9a6710',
          'success': '#24785b',
          'info': '#1769aa',
        },
      },
    },
  },
})
