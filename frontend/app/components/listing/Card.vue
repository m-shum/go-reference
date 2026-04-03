<script setup lang="ts">
type TProps = {
  listing: TListing
}

const { listing } = defineProps<TProps>()
</script>

<template>
  <article class="border border-gray-200 rounded-md p-4 flex flex-col gap-4">
    <h2 class="text-xl">{{ listing.title }}</h2>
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
          {{ listing.category }}
        </dd>
      </div>
    </dl>
    <p>{{ listing.description }}</p>
  </article>
</template>
