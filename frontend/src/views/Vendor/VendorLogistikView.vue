<script setup>
import { reactive, ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '../../components/layout/DashboardLayout.vue'
import api from '../../utils/api'
import Swal from 'sweetalert2'

const router = useRouter()

const form = reactive({
  komoditas: '',
  supplier: '',
  berat: '',
  harga: ''
})

const errors = reactive({ komoditas: '', supplier: '', berat: '', harga: '' })
const riwayatBelanja = ref([])
const isLoading = ref(true)

const fetchLogistik = async () => {
  isLoading.value = true
  try {
    const response = await api.get('/vendor/logistik')
    riwayatBelanja.value = response.data.data || []
  } catch (error) {
    console.error("Gagal memuat logistik:", error)
  } finally {
    isLoading.value = false
  }
}

const formatRupiah = (angka) => {
  return new Intl.NumberFormat('id-ID', {
    style: 'currency', currency: 'IDR', minimumFractionDigits: 0
  }).format(angka)
}

const submitTransaksi = async () => {
  Object.keys(errors).forEach(key => errors[key] = '')
  let isValid = true

  if (!form.komoditas.trim()) { errors.komoditas = 'Wajib diisi.'; isValid = false }
  if (!form.supplier.trim()) { errors.supplier = 'Wajib diisi.'; isValid = false }
  if (!form.berat.trim()) { errors.berat = 'Wajib diisi.'; isValid = false }
  if (!form.harga || form.harga <= 0) { errors.harga = 'Harga tidak valid.'; isValid = false }

  if (!isValid) return

  try {
    await api.post('/vendor/logistik', {
      komoditas: form.komoditas,
      supplier: form.supplier,
      berat: form.berat,
      harga: parseFloat(form.harga)
    })

    Swal.fire({
      title: 'Berhasil!',
      text: 'Data belanja bahan baku tersimpan di database.',
      icon: 'success',
      confirmButtonColor: '#059669'
    })

    Object.keys(form).forEach(key => form[key] = '')
    fetchLogistik()

  } catch (error) {
    Swal.fire('Gagal', 'Terjadi kesalahan jaringan.', 'error')
  }
}

const handleLogout = () => {
  localStorage.clear()
  router.push('/login')
}

onMounted(() => {
  fetchLogistik()
})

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
            to="/vendor/dashboard"
            :class="navClass"
            :active-class="activeClass"
        >
          Dashboard
        </router-link>

        <router-link
            to="/vendor/uji-gizi"
            :class="navClass"
            :active-class="activeClass"
        >
          Uji Gizi AI
        </router-link>

        <router-link
            to="/vendor/logistik"
            :class="navClass"
            :active-class="activeClass"
        >
          Logistik Lokal
        </router-link>

        <router-link
            to="/vendor/armada"
            :class="navClass"
            :active-class="activeClass"
        >
          Manajemen Armada
        </router-link>
      </div>
    </template>

    <template #actions>
      <div class="flex items-center gap-3 border-l border-gray-200 dark:border-gray-700 pl-4 ml-2">
        <div class="w-8 h-8 rounded-full bg-emerald-100 dark:bg-emerald-900/30 border border-emerald-500 flex items-center justify-center text-emerald-700 dark:text-emerald-400 font-bold text-xs">V</div>
        <button @click="handleLogout" class="text-sm font-medium text-red-600 dark:text-red-400 hover:underline">Logout</button>
      </div>
    </template>

    <div class="max-w-5xl mx-auto space-y-6">

      <div class="bg-white dark:bg-amanah-card rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm overflow-hidden p-6 transition-colors">
        <h2 class="text-lg font-semibold text-gray-800 dark:text-gray-100 tracking-wide uppercase mb-6 border-b border-gray-100 dark:border-gray-700 pb-4">Tambah Transaksi Belanja Bahan Baku</h2>

        <form @submit.prevent="submitTransaksi" class="space-y-5">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div>
              <label class="block text-sm font-medium text-gray-600 dark:text-gray-400 mb-1">Nama Komoditas</label>
              <input v-model="form.komoditas" type="text" placeholder="Cth: Beras Premium, Telur Ayam" class="w-full bg-gray-50 dark:bg-[#1e1e1e] border rounded px-4 py-2 text-gray-800 dark:text-gray-200 focus:outline-none focus:border-emerald-500 transition-colors" :class="errors.komoditas ? 'border-red-500' : 'border-gray-300 dark:border-gray-600'" />
              <span v-if="errors.komoditas" class="text-red-500 text-xs mt-1 block">{{ errors.komoditas }}</span>
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-600 dark:text-gray-400 mb-1">Supplier Lokal / KUD</label>
              <input v-model="form.supplier" type="text" placeholder="Cth: KUD Suka Makmur" class="w-full bg-gray-50 dark:bg-[#1e1e1e] border rounded px-4 py-2 text-gray-800 dark:text-gray-200 focus:outline-none focus:border-emerald-500 transition-colors" :class="errors.supplier ? 'border-red-500' : 'border-gray-300 dark:border-gray-600'" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-600 dark:text-gray-400 mb-1">Berat (Kg / Liter)</label>
              <input v-model="form.berat" type="text" placeholder="Cth: 50 Kg" class="w-full bg-gray-50 dark:bg-[#1e1e1e] border rounded px-4 py-2 text-gray-800 dark:text-gray-200 focus:outline-none focus:border-emerald-500 transition-colors" :class="errors.berat ? 'border-red-500' : 'border-gray-300 dark:border-gray-600'" />
            </div>
            <div>
              <label class="block text-sm font-medium text-gray-600 dark:text-gray-400 mb-1">Harga Nota (Rp)</label>
              <input v-model="form.harga" type="number" placeholder="Cth: 750000" class="w-full bg-gray-50 dark:bg-[#1e1e1e] border rounded px-4 py-2 text-gray-800 dark:text-gray-200 focus:outline-none focus:border-emerald-500 transition-colors" :class="errors.harga ? 'border-red-500' : 'border-gray-300 dark:border-gray-600'" />
            </div>
          </div>

          <div class="flex justify-end pt-4 border-t border-gray-100 dark:border-gray-700 mt-6">
            <button type="submit" class="px-6 py-2 bg-emerald-600 hover:bg-emerald-500 text-white font-medium rounded-lg transition-colors shadow-sm flex items-center gap-2">
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 6v6m0 0v6m0-6h6m-6 0H6"></path></svg>
              Simpan Transaksi
            </button>
          </div>
        </form>
      </div>

      <div class="bg-white dark:bg-amanah-card rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm overflow-hidden p-6 transition-colors">
        <h2 class="text-lg font-semibold text-gray-800 dark:text-gray-100 tracking-wide uppercase mb-4">Riwayat Belanja Hari Ini</h2>
        <div class="overflow-x-auto">
          <table class="w-full text-left border-collapse">
            <thead>
            <tr class="bg-gray-50 dark:bg-gray-800/50 text-gray-500 dark:text-gray-400 text-xs uppercase tracking-wider border-b border-gray-200 dark:border-gray-700">
              <th class="p-3 font-medium">Komoditas</th>
              <th class="p-3 font-medium">Berat</th>
              <th class="p-3 font-medium">Harga Nota</th>
              <th class="p-3 font-medium">Supplier</th>
            </tr>
            </thead>
            <tbody class="text-sm">
            <tr v-if="riwayatBelanja.length === 0">
              <td colspan="4" class="p-6 text-center text-gray-500 italic">Belum ada transaksi hari ini.</td>
            </tr>
            <tr v-for="(item, index) in riwayatBelanja" :key="index" class="border-b border-gray-100 dark:border-gray-800 hover:bg-gray-50 dark:hover:bg-gray-800/30 transition-colors">
              <td class="p-3 text-gray-800 dark:text-gray-200 font-medium">{{ item.komoditas }}</td>
              <td class="p-3 text-gray-500 dark:text-gray-400">{{ item.berat }}</td>
              <td class="p-3 text-gray-800 dark:text-gray-200">{{ formatRupiah(item.harga) }}</td>
              <td class="p-3 text-gray-500 dark:text-gray-400">{{ item.supplier }}</td>
            </tr>
            </tbody>
          </table>
        </div>
      </div>

    </div>
  </DashboardLayout>
</template>

