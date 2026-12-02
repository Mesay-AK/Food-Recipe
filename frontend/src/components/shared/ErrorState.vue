<script setup lang="ts">
import Alert from '@/components/ui/Alert.vue'
import Button from '@/components/ui/button/Button.vue'

withDefaults(defineProps<{ title?: string; message?: string; retryable?: boolean }>(), {
  title: 'Something went wrong',
  message: 'Check your connection and try again.',
  retryable: true,
})
defineEmits<{ retry: [] }>()
</script>

<template>
  <Alert variant="error">
    <p class="font-semibold">{{ title }}</p>
    <p>{{ message }}</p>
    <Button v-if="retryable" class="mt-3" variant="outline" size="sm" @click="$emit('retry')">Try again</Button>
  </Alert>
</template>
