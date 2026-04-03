<script setup lang="ts">
const deleteSuccessful = ref(false)
const deleteError = ref(false)
const deletionMsg = ref('')

const deleteListing = async () => {
  await $fetch<TDeleteListingResponse>(
    `${useApiBase()}/listings/${useRoute().params.id}`,
    {
      method: 'DELETE'
    }
  )
    .then((res) => {
      deleteSuccessful.value = true
      deletionMsg.value = res.message
    })
    .catch((err) => {
      deleteError.value = true
      deletionMsg.value =
        'An error occurred while deleting the listing. Please try again.'
    })
}
</script>

<template>
  <div class="py-12">
    <div
      v-if="deletionMsg"
      class="flex flex-col items-center gap-6 justify-center"
    >
      <p class="text-center text-2xl">{{ deletionMsg }}</p>
      <button
        v-if="deleteError"
        class="button-secondary"
        @click="$emit('close')"
      >
        Return to listing
      </button>
      <button
        v-if="deleteSuccessful"
        class="button-secondary"
        @click="$emit('close')"
      >
        Close
      </button>
    </div>
    <div v-else class="flex flex-col items-center gap-6 justify-center">
      <p class="text-center text-2xl">
        Are you sure you want to delete this listing?
      </p>
      <button class="button-secondary" @click="deleteListing">
        Delete Listing
      </button>
    </div>
  </div>
</template>
