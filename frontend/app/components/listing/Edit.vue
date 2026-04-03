<script setup lang="ts">
type TProps = {
  listing: TListing
}
const { listing } = defineProps<TProps>()
const showSuccessMsg = ref(false)
</script>

<template>
  <div>
    <div
      class="flex flex-col gap-4 items-center justify-center py-12"
      v-if="showSuccessMsg"
    >
      <p class="text-2xl">Listing updated successfully</p>
      <button class="button-secondary" @click="$emit('close')">
        Return to listing
      </button>
    </div>

    <ListingForm
      v-else
      :listing
      action="edit"
      @submit-success="showSuccessMsg = true"
    />
  </div>
</template>
