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
          to="/kurir/dashboard"
          :class="navClass"
          :active-class="activeClass"
      >
        Tugas Aktif
      </router-link>

      <router-link
          to="/kurir/riwayat"
          :class="navClass"
          :active-class="activeClass"
      >
        Riwayat Antar
      </router-link>
    </template>

    <template #actions>
      <div class="flex items-center gap-3 border-r border-gray-200 dark:border-gray-700 pr-4 mr-2">
        <div class="hidden md:flex flex-col text-right mr-2">
          <span class="text-xs font-bold text-gray-800 dark:text-gray-200 leading-none">Armada Logistik</span>
          <span class="text-[10px] text-amber-600 dark:text-amber-400 font-medium mt-1">Kurir Lapangan</span>
        </div>
        <div class="w-8 h-8 rounded-full bg-amber-100 dark:bg-amber-900/30 border border-amber-500 flex items-center justify-center text-amber-700 dark:text-amber-400 font-bold text-xs">
          K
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