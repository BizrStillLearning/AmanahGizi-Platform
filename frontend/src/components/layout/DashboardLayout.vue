<script setup>
import { ref, onMounted } from 'vue'

const isDark = ref(false)

const toggleTheme = () => {
  isDark.value = !isDark.value
  if (isDark.value) {
    document.documentElement.classList.add('dark')
    localStorage.setItem('theme', 'dark')
  } else {
    document.documentElement.classList.remove('dark')
    localStorage.setItem('theme', 'light')
  }
}

onMounted(() => {
  if (localStorage.theme === 'dark' || (!('theme' in localStorage) && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
    isDark.value = true
    document.documentElement.classList.add('dark')
  } else {
    document.documentElement.classList.remove('dark')
    isDark.value = false
  }
})
</script>

<template>
  <div class="min-h-screen bg-gray-50 dark:bg-[#1E1E1E] text-gray-900 dark:text-gray-100 transition-colors duration-300 font-sans">

    <nav class="bg-white dark:bg-[#252525] border-b border-gray-200 dark:border-gray-800 px-6 py-3 flex justify-between items-center sticky top-0 z-50 transition-colors duration-300 shadow-sm">

      <div class="flex items-center min-w-[200px]">
        <slot name="brand">
          <div class="flex items-center gap-2">
            <div class="flex flex-col">
              <div class="flex items-center">
                <div class="flex items-center gap-2">
                  <img
                      src="../../assets/img.png"
                      alt="Logo"
                      class="h-12 w-auto"
                  />

                  <img
                      src="../../assets/img_1.png"
                      alt="AmanahGizi"
                      class="h-8 w-auto"
                  />
                </div>
              </div>
            </div>
          </div>
        </slot>
      </div>

      <div class="hidden md:flex items-center gap-2 justify-center flex-1">
        <slot name="nav-menu"></slot>
      </div>

      <div class="flex items-center gap-5 min-w-[200px] justify-end">

        <button
            @click="toggleTheme"
            class="text-gray-500 dark:text-gray-300 hover:text-emerald-600 dark:hover:text-emerald-400 transition-colors"
            title="Ubah Mode Tampilan"
        >
          <svg v-if="isDark" class="w-5 h-5" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="5"></circle><line x1="12" y1="1" x2="12" y2="3"></line><line x1="12" y1="21" x2="12" y2="23"></line><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"></line><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"></line><line x1="1" y1="12" x2="3" y2="12"></line><line x1="21" y1="12" x2="23" y2="12"></line><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"></line><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"></line></svg>
          <svg v-else class="w-5 h-5" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z"></path></svg>
        </button>

        <slot name="actions"></slot>
      </div>

    </nav>

    <main class="p-8 max-w-[1440px] mx-auto">
      <slot></slot>
    </main>

  </div>
</template>

