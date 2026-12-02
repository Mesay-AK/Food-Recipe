<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { FOOTER_SECTIONS } from '@/app/navigation'
import { SITE_NAME, TAGLINE } from '@/content/site'
</script>

<template>
  <footer class="mt-8 border-t border-border bg-card">
    <div class="mx-auto grid max-w-7xl gap-8 px-4 py-10 md:grid-cols-[1.5fr_repeat(3,1fr)]">
      <div class="space-y-2">
        <RouterLink :to="{ name: 'home' }" class="flex items-center gap-2" :aria-label="`${SITE_NAME} home`">
          <img src="/favicon.svg" alt="" class="size-8" />
          <span class="font-serif text-xl font-semibold">{{ SITE_NAME }}</span>
        </RouterLink>
        <p class="max-w-xs text-sm text-muted-foreground">{{ TAGLINE }} Discover, cook and share recipes.</p>
      </div>
      <nav v-for="section in FOOTER_SECTIONS" :key="section.title" :aria-label="section.title">
        <h2 class="text-sm font-semibold">{{ section.title }}</h2>
        <ul class="mt-3 space-y-2 text-sm">
          <li v-for="link in section.links" :key="link.to">
            <RouterLink :to="{ name: link.to }" class="text-muted-foreground hover:text-foreground">{{ link.label }}</RouterLink>
          </li>
        </ul>
      </nav>
    </div>
    <p class="border-t border-border py-4 text-center text-xs text-muted-foreground">© {{ new Date().getFullYear() }} {{ SITE_NAME }}</p>
  </footer>
</template>
