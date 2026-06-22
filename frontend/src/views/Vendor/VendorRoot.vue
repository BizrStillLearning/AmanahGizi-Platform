<script setup>
import { useRouter } from 'vue-router'
import DashboardLayout from '../../components/layout/DashboardLayout.vue'

const router = useRouter()

const handleLogout = () => {
  localStorage.clear()
  router.push('/login')
}

const navClass =
    "px-4 py-2 rounded-full text-sm font-medium transition-all duration-200"

const activeClass =
    "bg-green-600 text-white shadow-md shadow-emerald-600/20"
</script>

<template>
  <DashboardLayout>

    <template #nav-menu>
      <div
          class="flex items-center gap-1 rounded-full
           bg-gray-100 dark:bg-gray-800
           p-1 border border-gray-200 dark:border-gray-700"
      >
        <router-link
            to="/vendor/dashboard"
            :class="navClass"
            :active-class="activeClass"
        >
          Dashboard
        </router-link>

        <router-link
            to="/vendor/uji-gizi"
            :class="navClass"
            :active-class="activeClass"
        >
          Uji Gizi AI
        </router-link>

        <router-link
            to="/vendor/logistik"
            :class="navClass"
            :active-class="activeClass"
        >
          Logistik Lokal
        </router-link>

        <router-link
            to="/vendor/armada"
            :class="navClass"
            :active-class="activeClass"
        >
          Manajemen Armada
        </router-link>
      </div>
    </template>

    <template #actions>
      <div class="w-8 h-8 rounded-full bg-gray-300 overflow-hidden border border-gray-400 dark:border-gray-600">
        <img src="https://ui-avatars.com/api/?name=Dapur+Barokah&background=random" alt="Avatar" class="w-full h-full object-cover" />
      </div>

      <button @click="handleLogout" class="text-gray-500 dark:text-gray-300 hover:text-red-500 dark:hover:text-red-400 transition-colors ml-1">
        <svg class="w-5 h-5" fill="none" stroke="currentColor" stroke-width="1.5" viewBox="0 0 24 24" stroke-linecap="round" stroke-linejoin="round">
          <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"></path>
          <polyline points="16 17 21 12 16 7"></polyline>
          <line x1="21" y1="12" x2="9" y2="12"></line>
        </svg>
      </button>
    </template>

    <template #default>
      <router-view v-slot="{ Component }">
        <transition name="fade-slide" mode="out-in">
          <component :is="Component" />
        </transition>
      </router-view>
    </template>

  </DashboardLayout>
</template>

