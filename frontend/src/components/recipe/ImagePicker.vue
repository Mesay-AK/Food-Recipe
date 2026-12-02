<script setup lang="ts">
import { computed, onBeforeUnmount, ref, toRaw, watch } from 'vue'
import { ImagePlus, Star, X } from 'lucide-vue-next'
import Button from '@/components/ui/button/Button.vue'
import { IMAGE_TYPES, MAX_IMAGES } from '@/domain/rules'

const files = defineModel<File[]>({ required: true })
defineProps<{ invalid?: boolean; describedBy?: string; inputId?: string }>()

const input = ref<HTMLInputElement | null>(null)
const dragging = ref(false)

// Vue wraps objects stored in refs in reactive proxies, but the browser rejects a proxied
// File (URL.createObjectURL, FormData). So compare and use the raw File everywhere.
const same = (a: File, b: File) => toRaw(a) === toRaw(b)

// Object URLs for the thumbnails; revoked as files go away so they do not leak.
const previews = ref<Array<{ file: File; url: string }>>([])
watch(
  files,
  (next) => {
    const keep = new Map(previews.value.map((p) => [toRaw(p.file), p]))
    previews.value.forEach((p) => !next.some((f) => same(f, p.file)) && URL.revokeObjectURL(p.url))
    previews.value = next.map((file) => {
      const raw = toRaw(file)
      return keep.get(raw) ?? { file: raw, url: URL.createObjectURL(raw) }
    })
  },
  { immediate: true },
)
onBeforeUnmount(() => previews.value.forEach((p) => URL.revokeObjectURL(p.url)))

const full = computed(() => files.value.length >= MAX_IMAGES)

function add(list: FileList | File[] | null) {
  if (!list) return
  // Keep going past the limit so the parent can report "at most 10" instead of silently dropping.
  files.value = [...files.value.map(toRaw), ...Array.from(list)]
  if (input.value) input.value.value = ''
}
const remove = (file: File) => (files.value = files.value.filter((f) => !same(f, file)).map(toRaw))
const makeCover = (file: File) => (files.value = [toRaw(file), ...files.value.filter((f) => !same(f, file)).map(toRaw)])
</script>

<template>
  <div class="space-y-3">
    <div
      :class="['rounded-2xl border-2 border-dashed p-6 text-center transition-colors', dragging ? 'border-primary bg-sage-soft' : invalid ? 'border-red-600' : 'border-border bg-card']"
      @dragover.prevent="dragging = true"
      @dragleave="dragging = false"
      @drop.prevent="(dragging = false), add($event.dataTransfer?.files ?? null)"
    >
      <ImagePlus class="mx-auto size-8 text-muted-foreground" aria-hidden="true" />
      <p class="mt-2 text-sm text-muted-foreground">Drag photos here, or</p>
      <Button type="button" variant="outline" size="sm" class="mt-2" :disabled="full" @click="input?.click()">Choose photos</Button>
      <input
        :id="inputId"
        ref="input"
        type="file"
        multiple
        class="sr-only"
        :accept="IMAGE_TYPES.join(',')"
        :aria-invalid="invalid"
        :aria-describedby="describedBy"
        @change="add(($event.target as HTMLInputElement).files)"
      />
    </div>

    <ul v-if="previews.length" class="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-4">
      <li v-for="(p, i) in previews" :key="p.url" class="group relative overflow-hidden rounded-2xl border border-border bg-muted">
        <img :src="p.url" :alt="`Selected photo ${i + 1}: ${p.file.name}`" class="aspect-square size-full object-cover" />
        <span v-if="i === 0" class="absolute left-2 top-2 rounded-full bg-primary px-2 py-0.5 text-xs font-semibold text-primary-foreground">Cover</span>
        <div class="absolute inset-x-2 bottom-2 flex justify-between gap-1">
          <button
            v-if="i !== 0"
            type="button"
            class="inline-flex items-center gap-1 rounded-full bg-card/95 px-2 py-1 text-xs font-semibold shadow-soft cursor-pointer"
            @click="makeCover(p.file)"
          >
            <Star class="size-3" aria-hidden="true" /> Make cover
          </button>
          <span v-else />
          <button type="button" class="grid size-7 place-content-center rounded-full bg-card/95 shadow-soft cursor-pointer" :aria-label="`Remove ${p.file.name}`" @click="remove(p.file)">
            <X class="size-4" />
          </button>
        </div>
      </li>
    </ul>
    <p class="text-xs text-muted-foreground">{{ files.length }} of {{ MAX_IMAGES }} photos · JPEG, PNG or WebP · up to 5 MB each. The first photo is the cover.</p>
  </div>
</template>
