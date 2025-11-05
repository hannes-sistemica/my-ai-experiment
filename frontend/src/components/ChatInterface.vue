<script setup lang="ts">
import { ref, nextTick, watch } from 'vue'
import { Send } from 'lucide-vue-next'
import ChatMessage from './ChatMessage.vue'
import Button from './ui/Button.vue'
import Input from './ui/Input.vue'
import type { Message } from '@/lib/api'

interface Props {
  modelName?: string
}

const props = defineProps<Props>()

const messages = ref<Message[]>([])
const inputMessage = ref('')
const chatContainer = ref<HTMLElement | null>(null)
const isLoading = ref(false)

const scrollToBottom = () => {
  nextTick(() => {
    if (chatContainer.value) {
      chatContainer.value.scrollTop = chatContainer.value.scrollHeight
    }
  })
}

watch(messages, scrollToBottom, { deep: true })

const sendMessage = async () => {
  if (!inputMessage.value.trim() || isLoading.value) return

  const userMessage: Message = {
    role: 'user',
    content: inputMessage.value,
  }

  messages.value.push(userMessage)
  inputMessage.value = ''
  isLoading.value = true

  // TODO: Integrate with ONNX Runtime for local inference
  // For now, just a placeholder response
  setTimeout(() => {
    messages.value.push({
      role: 'assistant',
      content: 'This is a placeholder response. Model inference will be integrated soon.',
    })
    isLoading.value = false
  }, 1000)
}

const handleKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Enter' && !event.shiftKey) {
    event.preventDefault()
    sendMessage()
  }
}
</script>

<template>
  <div class="flex flex-col h-screen bg-background">
    <!-- Header -->
    <div class="border-b border-border px-6 py-4">
      <div class="flex items-center justify-between">
        <h1 class="text-xl font-semibold">AI Chat</h1>
        <div v-if="modelName" class="text-sm text-muted-foreground">
          Model: {{ modelName }}
        </div>
      </div>
    </div>

    <!-- Chat messages -->
    <div ref="chatContainer" class="flex-1 overflow-y-auto px-6 py-4">
      <div v-if="messages.length === 0" class="flex items-center justify-center h-full">
        <div class="text-center text-muted-foreground">
          <p class="text-lg mb-2">Start a conversation</p>
          <p class="text-sm">
            {{ modelName ? `Using ${modelName}` : 'Select a model to begin' }}
          </p>
        </div>
      </div>
      <div v-else class="space-y-4 max-w-4xl mx-auto">
        <ChatMessage v-for="(message, index) in messages" :key="index" :message="message" />
      </div>
    </div>

    <!-- Input area -->
    <div class="border-t border-border px-6 py-4">
      <div class="max-w-4xl mx-auto">
        <div class="flex gap-2">
          <Input
            v-model="inputMessage"
            placeholder="Type your message..."
            class="flex-1"
            @keydown="handleKeydown"
            :disabled="isLoading || !modelName"
          />
          <Button
            @click="sendMessage"
            :disabled="!inputMessage.trim() || isLoading || !modelName"
            size="icon"
          >
            <Send :size="18" />
          </Button>
        </div>
      </div>
    </div>
  </div>
</template>
