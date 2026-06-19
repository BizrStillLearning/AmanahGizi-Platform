<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

const dataTransaksi = [
  { komoditas: 'Beras Premium', vendor: 'Dapur Indonesia', berat: '50 Kg', hargaInput: 750000, hargaAcuan: 740000 },
  { komoditas: 'Telur Ayam', vendor: 'Dapur Barokah', berat: '20 Kg', hargaInput: 650000, hargaAcuan: 540000 }, // Sengaja dibuat mahal (markup)
  { komoditas: 'Daging Sapi', vendor: 'Maju Jaya', berat: '15 Kg', hargaInput: 1800000, hargaAcuan: 1780000 },
  { komoditas: 'Minyak Goreng', vendor: 'Dapur Anjay', berat: '40 L', hargaInput: 840000, hargaAcuan: 840000 },
  { komoditas: 'Sayur Bayam', vendor: 'Dapur Anjay', berat: '10 Kg', hargaInput: 45000, hargaAcuan: 40000 }
]

const formatRupiah = (angka) => {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0
  }).format(angka)
}

const processedTransaksi = computed(() => {
  return dataTransaksi.map(item => {
    const hitungSelisih = ((item.hargaInput - item.hargaAcuan) / item.hargaAcuan) * 100
    const selisihDibulatkan = hitungSelisih.toFixed(1)

    const isOverPriced = hitungSelisih > 20

    return {
      ...item,
      selisihPersen: selisihDibulatkan,
      isFlagged: isOverPriced
    }
  })
})
</script>

<template>
  <div class="min-h-screen bg-[#1e1e1e] text-gray-200 font-sans">

    <nav class="bg-blue-600 px-6 py-3 flex justify-between items-center shadow-md">
      <div class="flex items-center gap-6">
        <span class="text-lg font-bold text-white flex items-center gap-2">
          <div class="w-6 h-6 bg-white rounded flex items-center justify-center text-blue-600 text-xs">AG</div>
          AmanahGizi
        </span>
        <div class="flex gap-4 text-sm font-medium text-blue-100">
          <button @click="router.push('/auditor')" class="hover:text-white transition">Dashboard</button>
          <button class="hover:text-white transition">Peta Kontrol</button>
          <button class="text-white border-b-2 border-white pb-1">Audit Keuangan</button>
          <button class="hover:text-white transition">Rekap Keluhan</button>
        </div>
      </div>
      <div class="flex items-center gap-4 text-white">
        <span class="text-sm">Pemerintah / Auditor</span>
        <button @click="router.push('/login')" class="p-1 hover:text-red-300 transition">
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"></path></svg>
        </button>
      </div>
    </nav>

    <main class="p-8 max-w-6xl mx-auto">
      <div class="bg-[#2a2a2a] rounded-xl border border-gray-700 shadow-xl overflow-hidden">

        <div class="p-6 border-b border-gray-700 flex justify-between items-center">
          <h2 class="text-lg font-semibold text-gray-100 tracking-wide">AUDIT KEUANGAN BELANJA BAHAN BAKU</h2>
          <div class="flex gap-2">
            <span class="px-3 py-1 bg-[#1e1e1e] border border-gray-600 rounded text-xs text-gray-400">Filter Kota: Surabaya</span>
            <span class="px-3 py-1 bg-[#1e1e1e] border border-gray-600 rounded text-xs text-gray-400">Tanggal: 19 Jun 2026</span>
          </div>
        </div>

        <div class="overflow-x-auto">
          <table class="w-full text-left border-collapse">
            <thead>
            <tr class="bg-[#1e1e1e] text-gray-400 text-xs uppercase tracking-wider border-b border-gray-700">
              <th class="p-4 font-medium">Komoditas</th>
              <th class="p-4 font-medium">Vendor</th>
              <th class="p-4 font-medium">Berat</th>
              <th class="p-4 font-medium">Harga Input</th>
              <th class="p-4 font-medium">Acuan Pasar</th>
              <th class="p-4 font-medium">Selisih</th>
            </tr>
            </thead>
            <tbody class="text-sm">
            <tr
                v-for="(item, index) in processedTransaksi"
                :key="index"
                :class="[
                  'border-b transition-colors',
                  item.isFlagged
                    ? 'bg-red-950/40 border-red-800/60'
                    : 'border-gray-700 hover:bg-[#333333]'
                ]"
            >
              <td class="p-4 font-medium" :class="item.isFlagged ? 'text-red-200' : 'text-gray-200'">
                {{ item.komoditas }}
              </td>
              <td class="p-4 text-gray-400">{{ item.vendor }}</td>
              <td class="p-4 text-gray-400">{{ item.berat }}</td>
              <td class="p-4 font-medium" :class="item.isFlagged ? 'text-red-400' : 'text-gray-300'">
                {{ formatRupiah(item.hargaInput) }}
              </td>
              <td class="p-4 text-gray-400">{{ formatRupiah(item.hargaAcuan) }}</td>
              <td class="p-4 font-bold" :class="item.isFlagged ? 'text-red-500' : 'text-emerald-400'">
                {{ item.selisihPersen > 0 ? '+' : '' }}{{ item.selisihPersen }}%
              </td>
            </tr>
            </tbody>
          </table>
        </div>

      </div>
    </main>
  </div>
</template>

