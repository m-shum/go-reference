<script setup lang="ts">
type TProps = {
  totalPages: number
  hasNextPage: boolean
  hasPrevPage: boolean
}

const { totalPages, hasNextPage, hasPrevPage } = defineProps<TProps>()
const query = computed(() => useRoute().query)
const currentPage = computed(() =>
  useRoute().query.page ? parseInt(query.value.page as string) : 1
)

const setPage = (page: number) => {
  navigateTo({
    path: useRoute().path,
    query: {
      ...query.value,
      page
    }
  })
}

const handlePrevPage = () => {
  if (!hasPrevPage) return
  setPage(currentPage.value - 1)
}

const handleNextPage = () => {
  if (!hasNextPage) return
  setPage(currentPage.value + 1)
}

const maxPageButtons = 3

const buttonCount = computed(() => Math.min(totalPages, maxPageButtons))
</script>

<template>
  <nav
    aria-label="Listings pagination"
    class="grid grid-cols-[1fr_auto_1fr] items-center"
  >
    <button
      class="button-secondary w-fit flex items-center gap-1"
      @click="handlePrevPage"
      :aria-disabled="!hasPrevPage"
      aria-label="Previous page"
      :class="!hasPrevPage && 'cursor-not-allowed bg-gray-100 text-gray-700'"
    >
      <Icon name="mdi:arrow-left" />
      <span class="max-sm:hidden">Previous</span>
    </button>
    <div class="flex items-center justify-center gap-1">
      <button
        v-for="i in buttonCount"
        :key="i"
        class="button-tertiary"
        @click="setPage(i)"
      >
        {{ i }}
      </button>
      <template v-if="totalPages > maxPageButtons">
        <span>. . .</span>
        <button
          class="button-tertiary"
          :class="{ 'bg-black text-white': totalPages === currentPage }"
          @click="setPage(totalPages)"
        >
          {{ totalPages }}
        </button>
      </template>
    </div>
    <button
      class="button-secondary w-fit justify-self-end flex items-center gap-1"
      @click="handleNextPage"
      :aria-disabled="!hasNextPage"
      :class="!hasNextPage && 'cursor-not-allowed bg-gray-100 text-gray-700'"
      aria-label="Next page"
    >
      <span class="max-sm:hidden">Next</span>
      <Icon name="mdi:arrow-right" />
    </button>
  </nav>
</template>
