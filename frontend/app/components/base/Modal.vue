<script setup lang="ts">
const modal = useTemplateRef('modal')

const isOpen = ref(false)

const openModal = () => {
  modal.value?.showModal()
  isOpen.value = true
}
const closeModal = () => {
  modal.value?.close()
  isOpen.value = false
}

defineExpose({
  openModal,
  closeModal
})
</script>

<template>
  <dialog
    ref="modal"
    class="bg-transparent fixed top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-full max-w-5xl p-4"
  >
    <div class="w-full p-4 sm:p-12 bg-white rounded-md relative">
      <button
        type="button"
        @click="closeModal"
        aria-label="Close modal"
        title="Close modal"
        class="button-tertiary aspect-square flex items-center justify-center absolute top-4 right-4 sm:top-12 sm:right-12"
      >
        <Icon name="mdi:close" />
      </button>
      <slot :isOpen />
    </div>
  </dialog>
</template>
