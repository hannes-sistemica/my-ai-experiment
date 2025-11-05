<script setup lang="ts">
import { ref } from 'vue'
import ChatInterface from './components/ChatInterface.vue'
import ModelSelector from './components/ModelSelector.vue'
import type { Model } from './lib/api'

const selectedModel = ref<Model | null>(null)
const showModelSelector = ref(true)

const handleModelSelected = (model: Model) => {
  selectedModel.value = model
  showModelSelector.value = false
}
</script>

<template>
  <div class="h-screen flex flex-col">
    <ModelSelector
      v-if="showModelSelector"
      @model-selected="handleModelSelected"
    />
    <ChatInterface
      :model-name="selectedModel?.name"
      class="flex-1"
    />
  </div>
</template>
