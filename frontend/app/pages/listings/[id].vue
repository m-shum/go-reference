<script setup lang="ts">
const { id } = useRoute().params

const {
  data: listing,
  pending,
  refresh
} = await useAsyncData<TListing>(`listing-${id}`, ({ $api }) =>
  $api(`/listings/${id}`)
)

const editListingModal = useTemplateRef('editListingModal')
const deleteListingModal = useTemplateRef('deleteListingModal')

const editListing = () => {
  editListingModal.value?.openModal()
}

const handleEditListingClose = () => {
  editListingModal.value?.closeModal()
  refresh()
}
</script>

<template>
  <BaseLoadingIndicator v-if="pending">
    <span>{{ listing ? 'Updating listing...' : 'Loading listing...' }}</span>
  </BaseLoadingIndicator>
  <div v-else class="listing-page flex flex-col gap-8">
    <template v-if="listing">
      <header>
        <h1 class="text-2xl font-bold">{{ listing.title }}</h1>
      </header>
      <main class="flex flex-col gap-12">
        <section>
          <h2 class="sr-only">Listing Details</h2>
          <dl class="listing-details">
            <div>
              <dt>Posted on:</dt>
              <dd>{{ new Date(listing.created_at).toLocaleDateString() }}</dd>
            </div>
            <div>
              <dt>Price:</dt>
              <dd>{{ listing.price ? `£${listing.price}` : 'Free' }}</dd>
            </div>
            <div>
              <dt>Category:</dt>
              <dd>
                <NuxtLink
                  :aria-label="`View all listings in ${listing.category} category`"
                  :to="`/listings?category=${listing.category}`"
                  class="p-1 rounded-md border border-gray-200 hover:bg-gray-200 focus-visible:bg-gray-200 hover:border-gray-300 focus-visible:border-gray-300 transition-colors duration-200 ease-in-out"
                  ><span class="leading-none">
                    {{ listing.category }}
                  </span></NuxtLink
                >
              </dd>
            </div>
          </dl>
        </section>
        <hr class="border-gray-200" />
        <section>
          <h2 class="sr-only">Listing Description</h2>
          <p>{{ listing.description }}</p>
        </section>
        <menu class="flex gap-2">
          <li>
            <button class="button-secondary self-start" @click="editListing">
              Edit Listing
            </button>
          </li>
          <li>
            <button
              class="button-secondary bg-red-200 hover:bg-red-300 focus-visible:bg-red-300 border-red-400 self-start"
              @click="deleteListingModal?.openModal()"
            >
              Delete Listing
            </button>
          </li>
        </menu>
        <BaseModal ref="editListingModal" v-slot="{ isOpen }">
          <ListingEdit v-if="isOpen" @close="handleEditListingClose" :listing />
        </BaseModal>
      </main>

      <BaseModal ref="deleteListingModal" v-slot="{ isOpen }">
        <ListingDelete v-if="isOpen" @close="navigateTo('/listings')" />
      </BaseModal>
    </template>
    <template v-else>
      <div class="flex flex-col items-center gap-6 justify-center py-24">
        <p class="text-center flex items-center gap-2 text-2xl">
          Listing not found <span class="ml-2"> :(</span>
        </p>
        <NuxtLink class="flex items-center gap-1"
          ><Icon name="mdi:arrow-left" />Back to listings</NuxtLink
        >
      </div>
    </template>
  </div>
</template>
