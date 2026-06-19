<script setup>
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../store/auth.js'
import DashboardLayout from '../../components/layout/DashboardLayout.vue'
import StatCard from '../../components/ui/StatCard.vue'

const router = useRouter()
const authStore = useAuthStore()

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}
</script>

<template>
  <DashboardLayout>
    <template #brand>
      <div class="flex items-center gap-2">
        <div class="w-8 h-8 bg-emerald-600 rounded-lg flex items-center justify-center text-white font-bold">AG</div>
        <span class="text-xl font-bold text-emerald-800 tracking-tight">Pusat</span>
      </div>
    </template>

    <template #nav-menu>
      <button class="px-4 py-2 bg-emerald-50 text-emerald-700 rounded-md font-medium text-sm">Dashboard Utama</button>
      <button class="px-4 py-2 text-gray-500 hover:text-emerald-600 font-medium text-sm transition-colors">Peta Kontrol</button>
      <button class="px-4 py-2 text-gray-500 hover:text-emerald-600 font-medium text-sm transition-colors">Audit Keuangan</button>
      <button class="px-4 py-2 text-gray-500 hover:text-emerald-600 font-medium text-sm transition-colors">Rekap Keluhan</button>
    </template>

    <template #actions>
      <button class="p-2 text-gray-400 hover:text-amber-500 transition-colors relative">
        <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 17h5l-1.405-1.405A2.032 2.032 0 0118 14.158V11a6.002 6.002 0 00-4-5.659V5a2 2 0 10-4 0v.341C7.67 6.165 6 8.388 6 11v3.159c0 .538-.214 1.055-.595 1.436L4 17h5m6 0v1a3 3 0 11-6 0v-1m6 0H9"></path></svg>
        <span class="absolute top-1 right-1 w-2.5 h-2.5 bg-red-500 rounded-full border-2 border-white"></span>
      </button>
      <button @click="handleLogout" class="flex items-center gap-2 pl-4 border-l border-gray-200 text-sm font-medium text-gray-600 hover:text-red-600 transition-colors">
        Keluar
      </button>
    </template>

    <div class="space-y-6">
      <div class="flex justify-between items-end">
        <div>
          <h1 class="text-2xl font-bold text-gray-800">Analytical Dashboard</h1>
          <p class="text-gray-500 text-sm mt-1">Pemantauan distribusi Program Makan Bergizi Gratis harian.</p>
        </div>
        <div class="text-sm font-medium text-gray-400 bg-white px-4 py-2 rounded-lg border border-gray-100 shadow-sm">
          Hari ini: 19 Juni 2026
        </div>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard title="Anggaran Terpakai (Harian)" value="Rp 2.4M" />

        <StatCard title="Total Porsi Sukses" value="1.847" suffix="porsi" suffixColor="text-emerald-500">
          <template #footer>
            <span class="text-emerald-600 font-medium">↑ 12%</span> dibanding hari kemarin
          </template>
        </StatCard>

        <StatCard title="Rata-rata Skor Gizi AI" value="82" suffix="/ 100" suffixColor="text-gray-400" />

        <StatCard title="Sisa Makanan (Food Waste)" value="7.3%" suffixColor="text-red-500">
          <template #footer>
            <span class="text-red-500 font-medium">Batas aman: < 5%</span>
          </template>
        </StatCard>
      </div>

      <div class="bg-white p-6 rounded-xl border border-gray-100 shadow-sm col-span-1 md:col-span-2 lg:col-span-4 mt-6">
        <div class="flex justify-between items-center mb-6">
          <h3 class="font-bold text-gray-800">Tren Sisa Makanan (Food Waste) Bulanan</h3>
          <span class="text-xs font-medium px-2 py-1 bg-emerald-50 text-emerald-600 rounded">Target: < 5%</span>
        </div>

        <div class="relative h-48 w-full">
          <div class="absolute inset-0 flex flex-col justify-between border-l border-b border-gray-200 pb-6 pl-2">
            <div class="border-t border-gray-100 w-full h-0 relative"><span class="absolute -left-6 -top-2 text-[10px] text-gray-400">15%</span></div>
            <div class="border-t border-gray-100 w-full h-0 relative"><span class="absolute -left-6 -top-2 text-[10px] text-gray-400">10%</span></div>
            <div class="border-t border-red-200 border-dashed w-full h-0 relative"><span class="absolute -left-6 -top-2 text-[10px] text-red-400">5%</span></div>
            <div class="w-full h-0 relative"><span class="absolute -left-4 -bottom-2 text-[10px] text-gray-400">0%</span></div>
          </div>

          <svg class="absolute inset-0 h-full w-full overflow-visible" preserveAspectRatio="none" viewBox="0 0 100 100">
            <polyline
                fill="none"
                stroke="#10b981"
                stroke-width="3"
                stroke-linecap="round"
                stroke-linejoin="round"
                points="0,20 20,40 40,30 60,70 80,65 100,85"
            />
            <circle cx="100" cy="85" r="3" fill="white" stroke="#10b981" stroke-width="2" />
          </svg>

          <div class="absolute bottom-0 w-full flex justify-between px-2 text-[10px] text-gray-400 font-medium">
            <span>Jan</span>
            <span>Feb</span>
            <span>Mar</span>
            <span>Apr</span>
            <span>Mei</span>
            <span>Jun</span>
          </div>
        </div>
      </div>
    </div>
  </DashboardLayout>
</template>

