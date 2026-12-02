<script setup lang="ts">
import { RouterLink } from 'vue-router'
import PageHeader from '@/components/shared/PageHeader.vue'
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from '@/components/ui/accordion'
import { FAQS } from '@/content/faq'
</script>

<template>
  <div class="mx-auto max-w-3xl space-y-8">
    <PageHeader title="Frequently asked questions" description="Quick answers about recipes, payments and your account." />
    <Accordion type="single" collapsible class="space-y-3">
      <AccordionItem v-for="(faq, i) in FAQS" :key="faq.question" :value="`faq-${i}`">
        <AccordionTrigger>{{ faq.question }}</AccordionTrigger>
        <AccordionContent>{{ faq.answer }}</AccordionContent>
      </AccordionItem>
    </Accordion>
    <p class="text-center text-sm text-muted-foreground">
      Something else? See <RouterLink :to="{ name: 'how-it-works' }" class="font-semibold text-primary hover:underline">how it works</RouterLink>
      or <RouterLink :to="{ name: 'about' }" class="font-semibold text-primary hover:underline">get in touch</RouterLink>.
    </p>
  </div>
</template>
