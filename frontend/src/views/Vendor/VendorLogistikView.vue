<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

const form = reactive({
  komoditas: '',
  supplier: '',
  berat: '',
  harga: ''
})

const errors = reactive({
  komoditas: '',
  supplier: '',
  berat: '',
  harga: ''
})

const riwayatBelanja = ref([
  { komoditas: 'Beras Premium', berat: '50 Kg', harga: 750000, supplier: 'KUD Suka Makmur' },
  { komoditas: 'Minyak Goreng', berat: '20 Liter', harga: 320000, supplier: 'Toko Bintang' }
])

const formatRupiah = (angka) => {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency', currency: 'IDR', minimumFractionDigits: 0
  }).format(angka)
}

const submitTransaksi = () => {
  Object.keys(errors).forEach(key => errors[key] = '')
  let isValid = true

  if (!form.komoditas.trim()) { errors.komoditas = 'Nama komoditas wajib diisi.'; isValid = false }
  if (!form.supplier.trim()) { errors.supplier = 'Nama supplier/petani wajib diisi.'; isValid = false }
  if (!form.berat.trim()) { errors.berat = 'Berat/kuantitas wajib diisi.'; isValid = false }
  if (!form.harga || form.harga <= 0) { errors.harga = 'Harga nota tidak valid.'; isValid = false }

  if (!isValid) return

  riwayatBelanja.value.unshift({ ...form })

  Object.keys(form).forEach(key => form[key] = '')
}
</script>

<template>
  <div class="min-h-screen bg-[#1e1e1e] text-gray-200 font-sans">

    <nav class="bg-blue-600 px-6 py-3 flex justify-between items-center shadow-md">
      <div class="flex items-center gap-6">
        <span class="text-lg font-bold text-white flex items-center gap-2">
          <div class="w-6 h-6 bg-white rounded flex items-center justify-center text-blue-600 text-xs">AG</div>
          AmanahGizi Vendor
        </span>
        <div class="hidden md:flex gap-4 text-sm font-medium text-blue-100">
          <button class="hover:text-white transition">Dashboard Dapur</button>
          <button @click="router.push('/vendor/uji-gizi')" class="hover:text-white transition">Uji Gizi AI</button>
          <button class="text-white border-b-2 border-white pb-1">Logistik Lokal</button>
          <button class="hover:text-white transition">Manajemen Armada</button>
        </div>
      </div>
      <div class="flex items-center gap-6 text-white">
        <div class="flex items-center gap-2 bg-blue-800 px-3 py-1 rounded text-sm font-mono">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
          01:30:15
        </div>
        <div class="flex items-center gap-4">
          <span class="text-sm">Dapur Barokah</span>
          <button @click="router.push('/login')" class="p-1 hover:text-red-300 transition">
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"></path></svg>
          </button>
        </div>
      </div>
    </nav>

    <main class="p-8 max-w-5xl mx-auto space-y-6">

      <div class="bg-[#2a2a2a] rounded-xl border border-gray-700 shadow-xl overflow-hidden p-6">
        <h2 class="text-lg font-semibold text-gray-100 tracking-wide uppercase mb-6 border-b border-gray-700 pb-4">Tambah Transaksi Belanja Bahan Baku</h2>

        <form @submit.prevent="submitTransaksi" class="space-y-5">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">

            <div>
              <label class="block text-sm font-medium text-gray-400 mb-1">Nama Komoditas</label>
              <input
                  v-model="form.komoditas"
                  type="text"
                  placeholder="Cth: Beras Premium, Telur Ayam"
                  class="w-full bg-[#1e1e1e] border rounded px-4 py-2 text-gray-200 focus:outline-none focus:border-emerald-500 transition-colors"
                  :class="errors.komoditas ? 'border-red-500' : 'border-gray-600'"
              />
              <span v-if="errors.komoditas" class="text-red-500 text-xs mt-1 block">{{ errors.komoditas }}</span>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-400 mb-1">Kelompok Tani / Supplier Lokal</label>
              <input
                  v-model="form.supplier"
                  type="text"
                  placeholder="Cth: KUD Suka Makmur"
                  class="w-full bg-[#1e1e1e] border rounded px-4 py-2 text-gray-200 focus:outline-none focus:border-emerald-500 transition-colors"
                  :class="errors.supplier ? 'border-red-500' : 'border-gray-600'"
              />
              <span v-if="errors.supplier" class="text-red-500 text-xs mt-1 block">{{ errors.supplier }}</span>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-400 mb-1">Berat (Kg / Liter)</label>
              <input
                  v-model="form.berat"
                  type="text"
                  placeholder="Cth: 50 Kg"
                  class="w-full bg-[#1e1e1e] border rounded px-4 py-2 text-gray-200 focus:outline-none focus:border-emerald-500 transition-colors"
                  :class="errors.berat ? 'border-red-500' : 'border-gray-600'"
              />
              <span v-if="errors.berat" class="text-red-500 text-xs mt-1 block">{{ errors.berat }}</span>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-400 mb-1">Harga Nota (Rp)</label>
              <input
                  v-model="form.harga"
                  type="number"
                  placeholder="Cth: 750000"
                  class="w-full bg-[#1e1e1e] border rounded px-4 py-2 text-gray-200 focus:outline-none focus:border-emerald-500 transition-colors"
                  :class="errors.harga ? 'border-red-500' : 'border-gray-600'"
              />
              <span v-if="errors.harga" class="text-red-500 text-xs mt-1 block">{{ errors.harga }}</span>
            </div>

          </div>

          <div class="flex justify-end pt-4 border-t border-gray-700">
            <button
                type="submit"
                class="px-6 py-2 bg-emerald-600 hover:bg-emerald-500 text-white font-medium rounded transition-colors flex items-center gap-2">
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6v6m0 0v6m0-6h6m-6 0H6"></path></svg>
              Simpan Transaksi
            </button>
          </div>
        </form>
      </div>

      <div class="bg-[#2a2a2a] rounded-xl border border-gray-700 shadow-xl overflow-hidden p-6">
        <h2 class="text-lg font-semibold text-gray-100 tracking-wide uppercase mb-4">Riwayat Belanja Hari Ini</h2>

        <div class="overflow-x-auto">
          <table class="w-full text-left border-collapse">
            <thead>
            <tr class="bg-[#1e1e1e] text-gray-400 text-xs uppercase tracking-wider border-b border-gray-700">
              <th class="p-3 font-medium">Komoditas</th>
              <th class="p-3 font-medium">Berat</th>
              <th class="p-3 font-medium">Harga Nota</th>
              <th class="p-3 font-medium">Supplier</th>
            </tr>
            </thead>
            <tbody class="text-sm">
            <tr v-if="riwayatBelanja.length === 0" class="border-b border-gray-700">
              <td colspan="4" class="p-6 text-center text-gray-500 italic">Belum ada transaksi hari ini.</td>
            </tr>
            <tr v-for="(item, index) in riwayatBelanja" :key="index" class="border-b border-gray-700 hover:bg-[#333333] transition-colors">
              <td class="p-3 text-gray-200 font-medium">{{ item.komoditas }}</td>
              <td class="p-3 text-gray-400">{{ item.berat }}</td>
              <td class="p-3 text-gray-200">{{ formatRupiah(item.harga) }}</td>
              <td class="p-3 text-gray-400">{{ item.supplier }}</td>
            </tr>
            </tbody>
          </table>
        </div>
      </div>

    </main>
  </div>
</template>

