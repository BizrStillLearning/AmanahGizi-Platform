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
            to="/auditor/dashboard"
            :class="navClass"
            :active-class="activeClass"
        >
          Dashboard
        </router-link>

        <router-link
            to="/auditor/peta"
            :class="navClass"
            :active-class="activeClass"
        >
          Peta Distribusi
        </router-link>

        <router-link
            to="/auditor/audit"
            :class="navClass"
            :active-class="activeClass"
        >
          Audit Keuangan
        </router-link>

        <router-link
            to="/auditor/rekap"
            :class="navClass"
            :active-class="activeClass"
        >
          Rekap Evaluasi
        </router-link>

      </div>
    </template>

    <template #actions>
      <div class="flex items-center gap-3 border-r border-gray-200 dark:border-gray-700 pr-4 mr-2">
        <div class="flex flex-col text-right hidden md:flex mr-2">
          <span class="text-xs font-bold text-gray-800 dark:text-gray-200 leading-none">Auditor Nasional</span>
          <span class="text-[10px] text-emerald-600 dark:text-emerald-400 font-medium mt-1">Akses Penuh</span>
        </div>
        <div class="w-8 h-8 rounded-full bg-blue-100 border border-blue-500 flex items-center justify-center text-blue-700 font-bold text-xs">
          A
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
