<script setup lang="ts">
const searchQuery = ref('')

const setQuery = () => {
  const query = {
    ...useRoute().query,
    search: searchQuery.value
  }
  navigateTo({
    path: useRoute().path,
    query
  })
}
const clearQuery = () => {
  const query = { ...useRoute().query }
  delete query.search
  navigateTo({
    path: useRoute().path,
    query
  })
}

const handleSubmit = () => {
  searchQuery.value?.trim()?.length ? setQuery() : clearQuery()
}
</script>

<template>
  <!-- TODO: If a route has a search query, show the search input with the query value -->
  <search class="w-full max-w-100">
    <form class="w-full flex gap-1" @submit.prevent="handleSubmit">
      <label for="search-input" class="sr-only">Search</label>
      <input
        v-model="searchQuery"
        type="text"
        placeholder="Search..."
        id="search-input"
        class="w-full h-full p-3 border border-gray-200 rounded-md"
      />
      <button type="submit" class="button-primary block py-3">Search</button>
    </form>
  </search>
</template>
