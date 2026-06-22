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
      <router-link
          to="/sekolah/dashboard"
          :class="navClass"
          :active-class="activeClass"
      >
        Dashboard Utama
      </router-link>

      <router-link
          to="/sekolah/lacak"
          :class="navClass"
          :active-class="activeClass"
      >
        Lacak Pengiriman
      </router-link>

      <router-link
          to="/sekolah/evaluasi"
          :class="navClass"
          :active-class="activeClass"
      >
        Evaluasi Harian
      </router-link>
    </template>

    <template #actions>
      <div class="flex items-center gap-3 border-r border-gray-200 dark:border-gray-700 pr-4 mr-2">
        <div class="hidden md:flex flex-col text-right mr-2">
          <span class="text-xs font-bold text-gray-800 dark:text-gray-200 leading-none">Pihak Sekolah</span>
          <span class="text-[10px] text-blue-600 dark:text-blue-400 font-medium mt-1">Penerima Manfaat</span>
        </div>
        <div class="w-8 h-8 rounded-full bg-blue-100 dark:bg-blue-900/30 border border-blue-500 flex items-center justify-center text-blue-700 dark:text-blue-400 font-bold text-xs">
          S
        </div>
        <button @click="handleLogout" class="text-sm font-medium text-red-600 dark:text-red-400 hover:underline ml-1">
          Logout
        </button>
      </div>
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


