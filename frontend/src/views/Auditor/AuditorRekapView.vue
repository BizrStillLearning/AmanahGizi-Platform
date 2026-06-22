<script setup>
import { ref } from 'vue'

const keluhanLog = ref([
  { waktu: '10:32', sekolah: 'SDN 12 Wonokromo', kategori: 'Keterlambatan', status: 'Belum Selesai' },
  { waktu: '09:15', sekolah: 'SDN 02 Rungkut', kategori: 'Kualitas Rasa', status: 'Sudah Selesai' },
  { waktu: '08:30', sekolah: 'SDN 03 Gayungan', kategori: 'Porsi Kurang', status: 'Sudah Selesai' }
])
</script>

<template>
  <div class="space-y-6 max-w-6xl mx-auto">

    <div class="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div class="bg-white dark:bg-[#2a2a2a] p-6 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm transition-colors">
        <h3 class="text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider mb-2">Total Keluhan</h3>
        <span class="text-4xl font-bold text-gray-800 dark:text-gray-100">24</span>
      </div>
      <div class="bg-white dark:bg-[#2a2a2a] p-6 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm transition-colors">
        <h3 class="text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider mb-2">Rata-Rata Rating</h3>
        <span class="text-4xl font-bold text-emerald-600 dark:text-emerald-400">9.5<span class="text-xl text-gray-400 dark:text-gray-500">/10</span></span>
      </div>
      <div class="bg-white dark:bg-[#2a2a2a] p-6 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm transition-colors">
        <h3 class="text-xs font-medium text-gray-500 dark:text-gray-400 uppercase tracking-wider mb-2">Keluhan Terselesaikan</h3>
        <span class="text-4xl font-bold text-blue-600 dark:text-blue-400">19</span>
      </div>
    </div>

    <!-- Tabel Detail Log -->
    <div class="bg-white dark:bg-[#2a2a2a] rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm overflow-hidden mt-8 transition-colors">
      <div class="p-6 border-b border-gray-200 dark:border-gray-700">
        <h2 class="text-lg font-semibold text-gray-800 dark:text-gray-100 tracking-wide uppercase">Log Keluhan Terbaru</h2>
      </div>
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead>
          <tr class="bg-gray-50 dark:bg-[#1e1e1e] text-gray-500 dark:text-gray-400 text-xs uppercase tracking-wider border-b border-gray-200 dark:border-gray-700">
            <th class="p-4 font-medium">Waktu</th>
            <th class="p-4 font-medium">Sekolah</th>
            <th class="p-4 font-medium">Kategori</th>
            <th class="p-4 font-medium">Status</th>
          </tr>
          </thead>
          <tbody class="text-sm">
          <tr v-for="(log, idx) in keluhanLog" :key="idx" class="border-b border-gray-200 dark:border-gray-700 hover:bg-gray-50 dark:hover:bg-[#333333] transition-colors">
            <td class="p-4 text-gray-500 dark:text-gray-400 font-mono">{{ log.waktu }}</td>
            <td class="p-4 text-gray-800 dark:text-gray-200 font-medium">{{ log.sekolah }}</td>
            <td class="p-4 text-gray-600 dark:text-gray-400">{{ log.kategori }}</td>
            <td class="p-4">
                <span class="px-3 py-1 rounded-full text-xs font-bold border"
                      :class="log.status === 'Belum Selesai' ? 'bg-red-50 text-red-600 border-red-200 dark:bg-red-900/40 dark:text-red-400 dark:border-red-800' : 'bg-emerald-50 text-emerald-600 border-emerald-200 dark:bg-emerald-900/40 dark:text-emerald-400 dark:border-emerald-800'">
                  {{ log.status }}
                </span>
            </td>
          </tr>
          </tbody>
        </table>
      </div>
    </div>

  </div>
</template>