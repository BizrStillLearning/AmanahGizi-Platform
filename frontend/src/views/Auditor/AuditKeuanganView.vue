<script setup>
import { computed } from 'vue'

const dataTransaksi = [
  { komoditas: 'Beras Premium', vendor: 'Dapur Indonesia', berat: '50 Kg', hargaInput: 750000, hargaAcuan: 740000 },
  { komoditas: 'Telur Ayam', vendor: 'Dapur Barokah', berat: '20 Kg', hargaInput: 650000, hargaAcuan: 540000 }, // Markup anomali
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
  <div class="space-y-6 max-w-6xl mx-auto">
    <div class="bg-white dark:bg-[#2a2a2a] rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm overflow-hidden transition-colors">

      <div class="p-6 border-b border-gray-200 dark:border-gray-700 flex flex-col md:flex-row justify-between items-start md:items-center gap-4">
        <h2 class="text-lg font-semibold text-gray-800 dark:text-gray-100 tracking-wide">AUDIT KEUANGAN BELANJA BAHAN BAKU</h2>
        <div class="flex gap-2">
          <span class="px-3 py-1 bg-gray-100 dark:bg-[#1e1e1e] border border-gray-200 dark:border-gray-600 rounded text-xs text-gray-600 dark:text-gray-400">Filter Kota: Surabaya</span>
          <span class="px-3 py-1 bg-gray-100 dark:bg-[#1e1e1e] border border-gray-200 dark:border-gray-600 rounded text-xs text-gray-600 dark:text-gray-400">Tanggal: 22 Jun 2026</span>
        </div>
      </div>

      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead>
          <tr class="bg-gray-50 dark:bg-[#1e1e1e] text-gray-500 dark:text-gray-400 text-xs uppercase tracking-wider border-b border-gray-200 dark:border-gray-700">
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
                  ? 'bg-red-50 dark:bg-red-950/40 border-red-200 dark:border-red-800/60'
                  : 'border-gray-200 dark:border-gray-700 hover:bg-gray-50 dark:hover:bg-[#333333]'
              ]"
          >
            <td class="p-4 font-medium" :class="item.isFlagged ? 'text-red-700 dark:text-red-200' : 'text-gray-800 dark:text-gray-200'">
              {{ item.komoditas }}
            </td>
            <td class="p-4 text-gray-600 dark:text-gray-400">{{ item.vendor }}</td>
            <td class="p-4 text-gray-600 dark:text-gray-400">{{ item.berat }}</td>
            <td class="p-4 font-medium" :class="item.isFlagged ? 'text-red-600 dark:text-red-400' : 'text-gray-700 dark:text-gray-300'">
              {{ formatRupiah(item.hargaInput) }}
            </td>
            <td class="p-4 text-gray-600 dark:text-gray-400">{{ formatRupiah(item.hargaAcuan) }}</td>
            <td class="p-4 font-bold" :class="item.isFlagged ? 'text-red-600 dark:text-red-500' : 'text-emerald-600 dark:text-emerald-400'">
              {{ item.selisihPersen > 0 ? '+' : '' }}{{ item.selisihPersen }}%
            </td>
          </tr>
          </tbody>
        </table>
      </div>

    </div>
  </div>
</template>