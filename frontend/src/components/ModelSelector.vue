<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Download, Check } from 'lucide-vue-next'
import Button from './ui/Button.vue'
import { api, type Model } from '@/lib/api'
import { storage } from '@/lib/storage'

const emit = defineEmits<{
  modelSelected: [model: Model]
}>()

const models = ref<Model[]>([])
const selectedModel = ref<Model | null>(null)
const downloadingModel = ref<string | null>(null)
const downloadedModels = ref<Set<string>>(new Set())
const isLoading = ref(true)

onMounted(async () => {
  try {
    // Load available models from backend
    models.value = await api.getModels()

    // Check which models are already downloaded
    const stored = await storage.listModels()
    downloadedModels.value = new Set(stored.map(m => m.id))
  } catch (error) {
    console.error('Failed to load models:', error)
  } finally {
    isLoading.value = false
  }
})

const downloadModel = async (model: Model) => {
  try {
    downloadingModel.value = model.id

    const modelData = await api.downloadModel(model.url)

    await storage.saveModel({
      id: model.id,
      name: model.name,
      data: modelData,
      timestamp: Date.now(),
    })

    downloadedModels.value.add(model.id)
    selectModel(model)
  } catch (error) {
    console.error('Failed to download model:', error)
    alert('Failed to download model. Please try again.')
  } finally {
    downloadingModel.value = null
  }
}

const selectModel = (model: Model) => {
  selectedModel.value = model
  emit('modelSelected', model)
}
</script>

<template>
  <div class="p-6 border-b border-border">
    <h2 class="text-lg font-semibold mb-4">Select Model</h2>

    <div v-if="isLoading" class="text-muted-foreground">
      Loading models...
    </div>

    <div v-else-if="models.length === 0" class="text-muted-foreground">
      No models available. Make sure the backend is running.
    </div>

    <div v-else class="space-y-2">
      <div
        v-for="model in models"
        :key="model.id"
        class="flex items-center justify-between p-4 border border-border rounded-lg hover:bg-muted/50 transition-colors"
        :class="selectedModel?.id === model.id ? 'bg-muted border-primary' : ''"
      >
        <div class="flex-1">
          <div class="font-medium">{{ model.name }}</div>
          <div class="text-sm text-muted-foreground">{{ model.description }}</div>
          <div class="text-xs text-muted-foreground mt-1">
            Size: {{ (model.size / 1024 / 1024).toFixed(2) }} MB
          </div>
        </div>

        <div class="flex gap-2">
          <Button
            v-if="!downloadedModels.has(model.id)"
            @click="downloadModel(model)"
            :disabled="downloadingModel === model.id"
            size="sm"
          >
            <Download :size="16" class="mr-2" />
            {{ downloadingModel === model.id ? 'Downloading...' : 'Download' }}
          </Button>

          <Button
            v-else
            @click="selectModel(model)"
            variant="outline"
            size="sm"
          >
            <Check v-if="selectedModel?.id === model.id" :size="16" class="mr-2" />
            {{ selectedModel?.id === model.id ? 'Selected' : 'Use' }}
          </Button>
        </div>
      </div>
    </div>
  </div>
</template>
