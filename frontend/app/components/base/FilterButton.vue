<script setup lang="ts">
type TProps = {
  filter: string
}
const { filter } = defineProps<TProps>()

const query = computed(() => useRoute().query)

const checked = computed(() => query.value.category?.includes(filter))

const handleChange = () => {
  const newQuery = { ...query.value }
  delete newQuery.page
  if (newQuery.category === filter) {
    delete newQuery.category
  } else {
    newQuery.category = filter
  }

  navigateTo({
    path: useRoute().path,
    query: newQuery
  })
}
</script>

<template>
  <label
    :for="`filter-${filter}`"
    class="button-tertiary inline-flex items-center gap-1 cursor-pointer has-focus-visible:outline-2 outline-blue-600"
    :class="
      checked &&
      'bg-black text-white hover:bg-teal-700 focus-visible:bg-teal-700'
    "
  >
    <input
      :value="filter"
      :checked
      class="sr-only"
      type="checkbox"
      :id="`filter-${filter}`"
      @change="handleChange"
      @keydown.enter.prevent="handleChange"
    />
    <Icon name="ic:round-plus" size="16" :class="checked && 'rotate-45'" />
    <span>{{ filter }}</span>
  </label>
</template>
