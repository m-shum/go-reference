<template>
  <div class="max-w-5xl mx-auto p-4">
    <nav
      aria-label="Main navigation"
      class="mb-12 flex justify-between items-center"
    >
      <NuxtLink to="/">Classifieds</NuxtLink>
      <NuxtLink
        v-if="$route.params?.id && $route.path.includes('/listings')"
        to="/listings"
        class="flex items-center gap-1"
        ><Icon name="mdi:arrow-left" />Back to listings</NuxtLink
      >
    </nav>
    <div>
      <NuxtPage />
    </div>
  </div>
</template>
