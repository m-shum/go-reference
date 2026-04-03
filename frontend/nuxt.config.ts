import tailwindcss from '@tailwindcss/vite'

export default defineNuxtConfig({
  app: {
    head: {
      title: 'Classifieds',
      meta: [{ name: 'description', content: 'Example Classifieds App' }],
      htmlAttrs: { lang: 'en' }
    }
  },
  compatibilityDate: '2025-07-15',
  css: ['~/assets/css/main.css'],
  devtools: { enabled: false },
  icon: {
    mode: 'css',
    cssLayer: 'base'
  },
  modules: ['@nuxt/a11y', '@nuxt/eslint', '@nuxt/icon'],
  routeRules: {
    '/': { redirect: '/listings' }
  },
  // Top-level keys are server-only. NUXT_API_BASE overrides `apiBase` at runtime (Docker, etc.).
  // NUXT_PUBLIC_API_BASE overrides `public.apiBase` (browser + SSR fallback when apiBase is empty).
  runtimeConfig: {
    apiBase: '',
    public: {
      apiBase:
        process.env.NUXT_PUBLIC_API_BASE ?? 'http://localhost:8080/api'
    }
  },
  vite: {
    plugins: [tailwindcss()],
    vue: {
      template: {
        compilerOptions: {
          isCustomElement: (tag: string) => ['search'].includes(tag) // Vue doesn't currently support the native <search> element even though it's been baseline since October 2023
        }
      }
    }
  }
})
