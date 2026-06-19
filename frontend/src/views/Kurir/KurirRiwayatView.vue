<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
const router = useRouter()

const dataRiwayat = ref([
  { sekolah: 'SDN 1 Surabaya', tanggal: '19 Jun 2026', jam: '10:45 WIB', insentif: 'Rp 15.000' },
  { sekolah: 'SDN 12 Wonokromo', tanggal: '18 Jun 2026', jam: '11:10 WIB', insentif: 'Rp 15.000' },
  { sekolah: 'SDN 02 Rungkut', tanggal: '18 Jun 2026', jam: '09:30 WIB', insentif: 'Rp 15.000' }
])
</script>

<template>
  <div class="min-h-screen bg-gray-50 flex flex-col max-w-[420px] mx-auto shadow-2xl relative font-sans">

    <header class="bg-emerald-600 px-5 py-4 flex justify-between items-center sticky top-0 z-10 shadow-md text-white">
      <div class="flex items-center gap-2">
        <div class="w-7 h-7 bg-white rounded-md flex items-center justify-center text-emerald-600 text-xs font-bold">AG</div>
        <span class="font-bold tracking-wide">Riwayat Insentif</span>
      </div>
    </header>

    <main class="flex-1 p-5 overflow-y-auto pb-24">
      <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
        <div class="p-4 border-b border-gray-100 flex justify-between items-center" v-for="(riwayat, idx) in dataRiwayat" :key="idx">
          <div>
            <h3 class="font-bold text-gray-800 text-sm">{{ riwayat.sekolah }}</h3>
            <p class="text-xs text-gray-500 mt-1">{{ riwayat.tanggal }} • {{ riwayat.jam }}</p>
          </div>
          <span class="font-bold text-emerald-600">{{ riwayat.insentif }}</span>
        </div>
      </div>
    </main>

    <nav class="bg-white border-t border-gray-200 fixed bottom-0 w-full max-w-[420px] flex justify-around items-center pb-safe pt-2 px-2 z-20">
      <button @click="router.push('/kurir')" class="flex flex-col items-center p-2 text-gray-400 w-full">
        <svg class="w-6 h-6 mb-1" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2"></path></svg>
        <span class="text-[10px] font-medium">Tugas Aktif</span>
      </button>
      <button class="flex flex-col items-center p-2 text-emerald-600 w-full">
        <svg class="w-6 h-6 mb-1" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
        <span class="text-[10px] font-bold">Riwayat Insentif</span>
      </button>
    </nav>
  </div>
</template>

<style scoped>
.pb-safe {
  padding-bottom: env(safe-area-inset-bottom, 16px);
}
</style>



