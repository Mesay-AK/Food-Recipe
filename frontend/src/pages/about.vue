<script setup lang="ts">
import ProseLayout from '@/components/shared/ProseLayout.vue'
import { SITE_NAME } from '@/content/site'

useSeoMeta({ title: 'About', description: 'Beautiful Plate is a place to discover, cook and share recipes.' })
// There is no contact form (nothing on the server would receive it); an address is shown when configured.
const contactEmail = useRuntimeConfig().public.contactEmail || undefined
</script>

<template>
  <ProseLayout title="About" :description="`${SITE_NAME} is a place to discover, cook and share recipes.`">
    <h2>What we are building</h2>
    <p>
      Good recipes come from home kitchens. {{ SITE_NAME }} lets anyone publish a recipe with photos, and lets creators
      offer premium recipes that readers can buy in Ethiopian birr.
    </p>
    <p>
      We care about the cooking part as much as the browsing part: scale a recipe to the number of people at your
      table, tick off ingredients as you go, and follow the method in a cook mode that keeps your screen awake.
    </p>

    <h2>What works today</h2>
    <ul>
      <li>Browsing, searching and filtering recipes.</li>
      <li>Cook mode, serving scaling, likes, ratings, comments, bookmarks and a shopping list.</li>
      <li>Accounts, publishing a recipe with photos, and managing its photos.</li>
      <li>Buying premium recipes, paid securely through Chapa.</li>
    </ul>
    <p>Comments, ratings, likes and entering ingredients and steps when you publish are on the way.</p>

    <template v-if="contactEmail">
      <h2>Contact</h2>
      <p>Questions, feedback or a problem with a payment? Write to <a :href="`mailto:${contactEmail}`">{{ contactEmail }}</a>.</p>
    </template>
  </ProseLayout>
</template>
