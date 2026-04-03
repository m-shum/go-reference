<script setup lang="ts">
const query = computed(() => useRoute().query)
const reqParams = computed(() =>
  Object.entries(query.value).reduce((acc, [key, val]) => {
    if (val) {
      acc[key] = val as string
    }
    return acc
  }, {} as Record<string, string>)
)

const { data, pending } = await useAsyncData<TPaginatedListings>(
  `listings-${JSON.stringify(reqParams.value)}`,
  ({ $api }) =>
    $api(`/listings`, {
      query: { ...reqParams.value, limit: 10 }
    }),
  { watch: [reqParams] }
)

const listings = computed(() => data.value?.data ?? [])

const createListingModal = useTemplateRef('createListingModal')

const createListing = () => {
  createListingModal.value?.openModal()
}
</script>

<template>
  <div class="flex flex-col gap-8">
    <header>
      <h1 class="sr-only">All Listings</h1>
      <nav
        aria-label="Listings navigation"
        class="flex justify-between sm:items-center flex-col gap-4 sm:flex-row"
      >
        <BaseSearchBar />
        <button class="button-secondary self-start" @click="createListing">
          Create Listing
        </button>
      </nav>
    </header>
    <main class="flex flex-col gap-4">
      <BaseFilterMenu />
      <!-- TODO: Defer showing loading indicator to prevent flash if listings are loaded quickly -->
      <BaseLoadingIndicator v-if="pending">
        <span>Loading listings...</span>
      </BaseLoadingIndicator>
      <template v-if="listings.length > 0 && !pending">
        <BaseModal ref="createListingModal" v-slot="{ isOpen }">
          <ListingCreate v-if="isOpen" />
        </BaseModal>

        <ul class="flex flex-col gap-4">
          <li v-for="listing in listings" :key="listing.id">
            <NuxtLink
              :to="`/listings/${listing.id}`"
              class="block group rounded-md"
            >
              <ListingCard
                :listing="listing"
                class="group-hover:bg-gray-100 group-focus-visible:bg-gray-100 group-hover:border-gray-300 group-focus-visible:border-gray-300 transition-colors duration-200 ease-in-out"
              />
            </NuxtLink>
          </li>
        </ul>
        <BasePagination
          v-if="data?.total_pages && data.total_pages > 1"
          :total-pages="data?.total_pages ?? 0"
          :has-next-page="data?.next_page !== null"
          :has-prev-page="data?.prev_page !== null"
        />
      </template>
      <p
        v-if="!pending && !data?.total"
        class="text-center flex justify-center items-center gap-2 text-2xl py-24"
      >
        No listings found <span class="ml-2"> :(</span>
      </p>
    </main>
  </div>
</template>
