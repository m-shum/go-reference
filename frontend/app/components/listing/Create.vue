<script setup lang="ts">
const showSuccessMsg = ref(false)
const createdListing = ref<TListing | null>(null)
const handleSubmitSuccess = (res: TListing) => {
  showSuccessMsg.value = true
  createdListing.value = res
}
</script>

<template>
  <div>
    <div
      class="flex flex-col gap-4 items-center justify-center py-12"
      v-if="showSuccessMsg && createdListing"
    >
      <p class="text-2xl">Listing created successfully</p>
      <NuxtLink
        class="button-secondary"
        :to="`/listings/${createdListing?.id}`"
      >
        View listing
      </NuxtLink>
    </div>

    <ListingForm v-else action="create" @submit-success="handleSubmitSuccess" />
  </div>
</template>
