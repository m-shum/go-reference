<script setup lang="ts">
import type { FetchError } from 'ofetch'

type TProps = {
  action: 'edit' | 'create'
  listing?: TListing | null
}

type TInput = HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement

const { listing, action } = defineProps<TProps>()

const emit = defineEmits(['submit-success'])

const formData = ref({
  title: listing?.title ?? '',
  category: listing?.category ?? '',
  description: listing?.description ?? '',
  price: listing?.price ?? null,
  published: true // This would become an input if draft mode is implemented
})

const formEl = useTemplateRef('form')

const getInputEls = () => {
  if (!formEl.value) return []
  return Array.from(
    formEl.value!.querySelectorAll('input, select, textarea')
  ) as TInput[]
}

watchEffect(() => {
  if (!formEl.value) return
  const inputs = getInputEls()
  inputs.forEach((input) => {
    input.addEventListener('blur', validateInputOnBlur)
  })
})

onUnmounted(() => {
  const inputs = getInputEls()

  inputs.forEach((input) => {
    input.removeEventListener('blur', validateInputOnBlur)
  })
})

const requiredFields = ['title', 'category']

const validateInput = (input: TInput) => {
  const { name, value } = input
  let validationMessage = input.validationMessage
  let isValid = input.validity.valid

  // Trim required fields before validation
  if (requiredFields.includes(name) && value.trim().length === 0) {
    isValid = false
    validationMessage = 'This field is required'
  }

  if (validationMessage) {
    inputErrorMessages.value[name] = validationMessage
  } else {
    delete inputErrorMessages.value[name]
  }

  return isValid
}

const validateInputOnBlur = (e: Event) => {
  const target = e.target as TInput
  validateInput(target)
}

const validateForm = () => {
  const invalidInputs = getInputEls().filter((input) => !validateInput(input))
  return invalidInputs.length === 0
}

const inputErrorMessages = ref<Record<string, string>>({})

const setRespValidationMessages = (
  errors: { field: string; message: string }[]
) => {
  errors.forEach((err: { field: string; message: string }) => {
    inputErrorMessages.value[err.field] = err.message
  })
}

const handleSubmissionErrors = (err: FetchError) => {
  const body = err.data
  if (body?.errors) {
    setRespValidationMessages(body.errors)
  } else {
    inputErrorMessages.value.generic =
      'An error occurred while saving the listing. Please try again.'
  }
}

const submitForm = async () => {
  const apiBase = useApiBase()
  const url =
    action === 'edit'
      ? `${apiBase}/listings/${listing?.id}`
      : `${apiBase}/listings`

  await $fetch<TListing>(url, {
    method: action === 'edit' ? 'PUT' : 'POST',
    body: formData.value
  })
    .then((res) => {
      if ('id' in res) {
        emit('submit-success', res)
      }
    })
    .catch((err) => {
      handleSubmissionErrors(err)
    })
}

const isSubmitDisabled = ref(false)

const handleSubmit = async () => {
  if (!validateForm()) return
  isSubmitDisabled.value = true
  await submitForm()
  isSubmitDisabled.value = false
}
</script>

<template>
  <form ref="form" class="flex flex-col gap-8" @submit.prevent="handleSubmit">
    <h2 class="text-2xl font-bold">
      {{ listing ? 'Edit' : 'Create' }} Listing
    </h2>
    <p class="italic">* asterisk indicates a required field</p>

    <label for="title" class="flex flex-col gap-2">
      <span>Title*</span>
      <span class="text-red-500">{{ inputErrorMessages.title }}</span>
      <input
        v-model="formData.title"
        type="text"
        name="title"
        id="title"
        required
      />
    </label>
    <label for="category" class="flex flex-col gap-2">
      <span>Category*</span>
      <span class="text-red-500">{{ inputErrorMessages.category }}</span>
      <select
        v-model="formData.category"
        name="category"
        id="category"
        required
      >
        <option
          v-for="category in categories"
          :key="category"
          :value="category"
        >
          {{ category }}
        </option>
      </select>
    </label>
    <label for="description" class="flex flex-col gap-2">
      <span>Description</span>
      <span class="text-red-500">{{ inputErrorMessages.description }}</span>
      <textarea
        v-model="formData.description"
        name="description"
        id="description"
      ></textarea>
    </label>
    <label for="price" class="flex flex-col gap-2">
      <span>Price</span>
      <!-- Currency inputs are... a little special (see: https://levelup.gitconnected.com/creating-a-localized-currency-input-in-react-without-libraries-or-bugs-2f186124aedc). 
           For the sake of this exercise, the price input is just a number field that follows UK formatting rules. 
           In a production app, this would be localized and the value would be sanitized before submission. -->
      <span class="text-red-500">{{ inputErrorMessages.price }}</span>
      <input
        v-model.number="formData.price"
        type="number"
        name="price"
        id="price"
        min="0"
        step="0.01"
        inputmode="decimal"
        pattern="^\d*\.?\d{0,2}$"
        placeholder="£0.00"
      />
    </label>

    <!-- Accessibility: Button should not be disabled if there are invalid inputs (reference: https://www.inclusion.hsbc.com/en/articles/common-mistakes/error-messages-in-forms#:~:text=Error%20messages%20should%20be%20placed,button%20of%20a%20form%20active.)  -->
    <button
      :class="[
        'custom-button self-start',
        isSubmitDisabled
          ? 'bg-gray-100 border-gray-300 text-gray-700 cursor-not-allowed'
          : 'button-primary'
      ]"
      type="submit"
    >
      {{
        isSubmitDisabled
          ? 'Saving...'
          : action === 'edit'
          ? 'Update Listing'
          : 'Publish Listing'
      }}
    </button>
    <p class="text-red-500">{{ inputErrorMessages.generic }}</p>
  </form>
</template>
