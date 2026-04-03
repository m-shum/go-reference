<script setup lang="ts">
const clearFilters = () => {
  navigateTo({ path: useRoute().path, query: {} })
}
</script>

<template>
  <nav class="border border-gray-200 rounded-md p-4 bg-teal-700/10">
    <fieldset>
      <legend class="mb-4 text-lg">Categories</legend>
      <ul class="flex flex-wrap gap-2 items-center">
        <li v-for="category in categories" :key="category">
          <BaseFilterButton :filter="category" />
        </li>
      </ul>
    </fieldset>
    <button class="button-primary mt-8" @click="clearFilters">
      Clear Filters
    </button>
  </nav>
</template>
