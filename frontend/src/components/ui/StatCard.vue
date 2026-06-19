<script setup>
defineProps({
  title: { type: String, required: true },
  value: { type: [String, Number], required: true },
  suffix: { type: String, default: '' },
  suffixColor: { type: String, default: 'text-gray-400' }
})
</script>

<template>
  <div class="bg-white p-6 rounded-xl border border-gray-100 shadow-sm flex flex-col justify-between hover:shadow-md transition-shadow">
    <h3 class="text-sm font-medium text-gray-500 mb-2">{{ title }}</h3>

    <div class="flex items-baseline gap-2">
      <span class="text-3xl font-bold text-gray-800">{{ value }}</span>
      <span v-if="suffix" class="text-sm font-semibold" :class="suffixColor">{{ suffix }}</span>
    </div>

    <div v-if="$slots.footer" class="mt-4 pt-4 border-t border-gray-50 text-xs">
      <slot name="footer"></slot>
    </div>
  </div>
</template>

