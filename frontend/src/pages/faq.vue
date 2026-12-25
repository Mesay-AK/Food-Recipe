<script setup lang="ts">
import PageHeader from '@/components/shared/PageHeader.vue'
import { Accordion, AccordionContent, AccordionItem, AccordionTrigger } from '@/components/ui/accordion'
import { FAQS } from '@/content/faq'

useSeoMeta({ title: 'FAQ', description: 'Answers about recipes, payments and your account.' })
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
      Something else? See <NuxtLink :to="paths.howItWorks" class="font-semibold text-primary hover:underline">how it works</NuxtLink>
      or <NuxtLink :to="paths.about" class="font-semibold text-primary hover:underline">get in touch</NuxtLink>.
    </p>
  </div>
</template>
