<script setup>
import { ref, onMounted } from 'vue'
import api from '../../utils/api'
import DashboardLayout from "../../components/layout/DashboardLayout.vue";

const riwayatAntar = ref([])
const isLoading = ref(true)

const fetchRiwayat = async () => {
  isLoading.value = true
  try {
    const response = await api.get('/pengiriman')
    riwayatAntar.value = response.data.data.filter(item => item.status === 'SELESAI' || item.Status === 'SELESAI')
  } catch (error) {
    console.error("Gagal menarik data riwayat:", error)
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchRiwayat()
})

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
      <div class="flex items-center gap-3 border-l border-gray-200 dark:border-gray-700 pl-4 ml-2">
        <div class="w-8 h-8 rounded-full bg-amber-100 border border-amber-500 flex items-center justify-center text-amber-700 font-bold text-xs">
          K
        </div>
        <button @click="handleLogout" class="text-sm font-medium text-red-600 dark:text-red-400 hover:underline">
          Logout
        </button>
      </div>
    </template>

    <div class="max-w-4xl mx-auto space-y-6">
      <div class="bg-white dark:bg-amanah-card p-6 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm transition-colors">
        <h1 class="text-2xl font-bold text-gray-800 dark:text-gray-100">Riwayat Pengantaran</h1>
        <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">Catatan logistik harian Anda yang telah terverifikasi oleh sistem.</p>
      </div>

      <div class="bg-white dark:bg-amanah-card rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm overflow-hidden transition-colors">
        <div class="overflow-x-auto">
          <table class="w-full text-left border-collapse">
            <thead>
            <tr class="bg-gray-50 dark:bg-[#1e1e1e] text-gray-500 dark:text-gray-400 text-xs uppercase tracking-wider border-b border-gray-200 dark:border-gray-700">
              <th class="p-4 font-medium">ID Tugas</th>
              <th class="p-4 font-medium">Sekolah Tujuan</th>
              <th class="p-4 font-medium">Dapur Vendor</th>
              <th class="p-4 font-medium text-center">Status</th>
            </tr>
            </thead>
            <tbody class="text-sm">
            <tr v-if="isLoading">
              <td colspan="4" class="p-8 text-center text-gray-400 font-medium animate-pulse">Menarik catatan dari server...</td>
            </tr>
            <tr v-else-if="riwayatAntar.length === 0">
              <td colspan="4" class="p-8 text-center text-gray-500 italic">Belum ada riwayat pengantaran yang diselesaikan.</td>
            </tr>
            <tr v-else v-for="item in riwayatAntar" :key="item.ID" class="border-b border-gray-200 dark:border-gray-700 hover:bg-gray-50 dark:hover:bg-[#333333] transition-colors">
              <td class="p-4 font-mono font-bold text-gray-800 dark:text-gray-200">#{{ item.ID }}</td>
              <td class="p-4 font-medium text-gray-700 dark:text-gray-300">{{ item.Sekolah?.nama_sekolah }}</td>
              <td class="p-4 text-gray-600 dark:text-gray-400">{{ item.Vendor?.username }}</td>
              <td class="p-4 text-center">
                <span class="px-3 py-1 bg-emerald-50 text-emerald-600 border border-emerald-200 dark:bg-emerald-900/40 dark:text-emerald-400 dark:border-emerald-800 rounded-full text-xs font-bold uppercase tracking-wider">
                  Selesai
                </span>
              </td>
            </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

  </DashboardLayout>


</template>