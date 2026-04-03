// Custom fetch recipes here: https://nuxt.com/docs/4.x/guide/recipes/custom-usefetch

export default defineNuxtPlugin((nuxtApp) => {
  const baseUrl = useApiBase()

  const demoLatencyMs = 1000

  const api = $fetch.create({
    baseURL: baseUrl,
    async onRequest({ request, options, error }) {
      if (import.meta.dev && demoLatencyMs > 0) {
        await new Promise((resolve) => setTimeout(resolve, demoLatencyMs))
      }
    },
    async onResponseError({ response }) {
      // Handle error responses, redirect to login page, etc
    }
  })

  return {
    provide: {
      api
    }
  }
})
