<script setup lang="ts">
import { computed, useId } from 'vue'
import Label from '@/components/ui/Label.vue'

const props = defineProps<{ label: string; error?: string; hint?: string; id?: string }>()
const generated = useId()
const fieldId = computed(() => props.id ?? generated)
defineSlots<{ default(props: { id: string; invalid: boolean; describedBy: string | undefined }): unknown }>()
const describedBy = computed(() => (props.error ? `${fieldId.value}-error` : props.hint ? `${fieldId.value}-hint` : undefined))
</script>

<template>
  <div class="space-y-1.5">
    <Label :for="fieldId">{{ label }}</Label>
    <slot :id="fieldId" :invalid="!!error" :described-by="describedBy" />
    <p v-if="error" :id="`${fieldId}-error`" class="text-sm text-red-700">{{ error }}</p>
    <p v-else-if="hint" :id="`${fieldId}-hint`" class="text-sm text-muted-foreground">{{ hint }}</p>
  </div>
</template>
