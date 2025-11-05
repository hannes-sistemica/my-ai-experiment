<script setup lang="ts">
import { computed } from 'vue'
import type { Message } from '@/lib/api'

interface Props {
  message: Message
}

const props = defineProps<Props>()

const isUser = computed(() => props.message.role === 'user')
</script>

<template>
  <div class="flex w-full" :class="isUser ? 'justify-end' : 'justify-start'">
    <div
      class="max-w-[80%] rounded-2xl px-4 py-3 mb-2"
      :class="
        isUser
          ? 'bg-primary text-primary-foreground'
          : 'bg-muted text-foreground'
      "
    >
      <div class="text-xs font-semibold mb-1 opacity-70">
        {{ isUser ? 'You' : 'Assistant' }}
      </div>
      <div class="text-sm whitespace-pre-wrap">{{ message.content }}</div>
    </div>
  </div>
</template>
