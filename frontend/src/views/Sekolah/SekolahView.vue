<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../store/auth'

const router = useRouter()
const authStore = useAuthStore()

const tanggalAktif = ref('')
const kodeOTP = ref(['4', '8', '2', '9', '1', '7'])

onMounted(() => {
  const options = { weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' }
  tanggalAktif.value = new Date().toLocaleDateString('id-ID', options)
})

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}
</script>


<template>
  <div class="min-h-screen bg-gray-50 flex flex-col max-w-[420px] mx-auto shadow-2xl relative font-sans">

    <header class="bg-white border-b border-gray-200 px-5 py-4 flex justify-between items-center sticky top-0 z-10">
      <div>
        <h1 class="text-lg font-bold text-gray-800 tracking-tight">SDN 1 Surabaya</h1>
        <p class="text-xs font-medium text-gray-500">{{ tanggalAktif }}</p>
      </div>
      <button @click="handleLogout" class="p-2 text-gray-400 hover:text-red-500 transition-colors bg-gray-50 rounded-full">
        <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"></path></svg>
      </button>
    </header>

    <main class="flex-1 p-5 overflow-y-auto pb-24">

      <div class="bg-white rounded-xl p-5 border border-gray-100 shadow-sm mb-8">
        <div class="flex items-center justify-between mb-4">
          <span class="text-xs font-bold text-gray-400 uppercase tracking-wider">Status Pengiriman</span>
          <span class="px-2 py-1 bg-amber-100 text-amber-700 text-xs font-bold rounded animate-pulse">DI PERJALANAN</span>
        </div>

        <div class="grid grid-cols-2 gap-4 border-t border-gray-50 pt-4">
          <div>
            <p class="text-xs text-gray-500 mb-1">Paket Terjadwal</p>
            <p class="text-lg font-bold text-gray-800">120 <span class="text-sm font-normal text-gray-400">Porsi</span></p>
          </div>
          <div>
            <p class="text-xs text-gray-500 mb-1">Estimasi Tiba (ETA)</p>
            <p class="text-lg font-bold text-emerald-600">10:45 <span class="text-sm font-normal text-gray-400">WIB</span></p>
          </div>
        </div>
      </div>

      <div class="bg-white rounded-2xl p-8 border-2 border-emerald-100 shadow-md text-center relative overflow-hidden">
        <div class="absolute -top-10 -right-10 w-32 h-32 bg-emerald-50 rounded-full blur-2xl opacity-50"></div>
        <div class="absolute -bottom-10 -left-10 w-32 h-32 bg-emerald-50 rounded-full blur-2xl opacity-50"></div>

        <h2 class="text-sm font-bold text-emerald-800 uppercase tracking-widest mb-2 relative z-10">KODE OTP PENERIMAAN</h2>
        <p class="text-xs text-gray-500 mb-6 relative z-10">Diktekan 6 digit angka ini kepada kurir saat makanan tiba di sekolah.</p>

        <div class="flex justify-center gap-2 relative z-10">
          <template v-for="(digit, index) in kodeOTP" :key="index">
            <div class="w-10 h-14 bg-emerald-50 border border-emerald-200 rounded-lg flex items-center justify-center shadow-inner">
              <span class="text-3xl font-bold text-emerald-600 animate-pulse">{{ digit }}</span>
            </div>
          </template>
        </div>
      </div>

    </main>

    <nav class="bg-white border-t border-gray-200 fixed bottom-0 w-full max-w-[420px] flex justify-around items-center pb-safe pt-2 px-2 z-20 shadow-[0_-4px_6px_-1px_rgba(0,0,0,0.05)]">

      <button class="flex flex-col items-center p-2 text-emerald-600 w-full">
        <svg class="w-6 h-6 mb-1" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6"></path></svg>
        <span class="text-[10px] font-bold">Dashboard</span>
      </button>

      <button class="flex flex-col items-center p-2 text-gray-400 hover:text-emerald-500 transition-colors w-full">
        <svg class="w-6 h-6 mb-1" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 20l-5.447-2.724A1 1 0 013 16.382V5.618a1 1 0 011.447-.894L9 7m0 13l6-3m-6 3V7m6 10l4.553 2.276A1 1 0 0021 18.382V7.618a1 1 0 00-.553-.894L15 4m0 13V4m0 0L9 7"></path></svg>
        <span class="text-[10px] font-medium">Lacak Kurir</span>
      </button>

      <button class="flex flex-col items-center p-2 text-gray-400 hover:text-emerald-500 transition-colors w-full relative">
        <span class="absolute top-1 right-6 w-2 h-2 bg-red-400 rounded-full border border-white"></span>
        <svg class="w-6 h-6 mb-1" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"></path></svg>
        <span class="text-[10px] font-medium">Evaluasi</span>
      </button>

    </nav>
  </div>
</template>

<style scoped>
.pb-safe {
  padding-bottom: env(safe-area-inset-bottom, 16px);
}
</style>

