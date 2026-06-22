<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from "../../components/layout/DashboardLayout.vue";
import api from '../../utils/api.js'
import Swal from 'sweetalert2'

const router = useRouter()
const pengirimanList = ref([])
const isLoading = ref(true)
const isUploading = ref(false)

const stats = computed(() => {
  const total = pengirimanList.value.length
  const selesai = pengirimanList.value.filter(item => item.status === 'SELESAI').length
  const diJalan = pengirimanList.value.filter(item => item.status === 'DIKIRIM').length
  const proses = pengirimanList.value.filter(item => item.status === 'PROSES_MASAK').length
  return { total, selesai, diJalan, proses }
})

const handleFileUpload = (event, id) => {
  const file = event.target.files[0]
  if (!file) return
  uploadFotoAndAudit(file, id)
}

const uploadFotoAndAudit = async (file, id) => {
  isUploading.value = true
  const formData = new FormData()
  formData.append('foto_makanan', file)

  try {
    const response = await api.post(`/pengiriman/${id}/audit-gizi`, formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })

    await Swal.fire('Audit Selesai!', `Skor Gizi AI: ${response.data.skor}/100`, 'success')
    fetchPengiriman()
  } catch (error) {
    console.error("Gagal audit gizi:", error)
  } finally {
    isUploading.value = false
  }
}

const fetchPengiriman = async () => {
  try {
    const response = await api.get('/pengiriman')
    pengirimanList.value = response.data.data
  } catch (error) {
    console.error("Gagal mengambil data:", error)
  } finally {
    isLoading.value = false
  }
}

const tugaskanKurir = async (id) => {
  const result = await Swal.fire({
    title: 'Konfirmasi Pengiriman',
    text: 'Apakah makanan sudah siap dan diserahkan ke Kurir?',
    icon: 'question',
    showCancelButton: true,
    confirmButtonColor: '#00C853',
    cancelButtonColor: '#6b7280',
    confirmButtonText: 'Ya, Kirim Sekarang!'
  })

  if (!result.isConfirmed) return

  try {
    await api.patch(`/pengiriman/${id}/status`, { status: 'DIKIRIM' })
    await Swal.fire({
      title: 'Berhasil!',
      text: 'Kurir telah ditugaskan dan dalam perjalanan.',
      icon: 'success',
      confirmButtonColor: '#00C853'
    })
    fetchPengiriman()
  } catch (error) {
    console.error("Error updating status:", error)
  }
}

onMounted(() => {
  fetchPengiriman()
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
        <div class="w-8 h-8 rounded-full bg-emerald-100 border border-emerald-500 flex items-center justify-center text-emerald-700 font-bold text-xs">V</div>
        <button @click="handleLogout" class="text-sm font-medium text-red-600 hover:underline">Logout</button>
      </div>
    </template>

    <div class="space-y-6">

      <div class="grid grid-cols-2 md:grid-cols-4 gap-4">
        <div class="bg-white dark:bg-amanah-card p-5 rounded-xl border border-gray-200 dark:border-gray-800 shadow-sm transition-colors">
          <p class="text-xs font-bold text-gray-500 dark:text-gray-400 uppercase tracking-wider mb-1">Total Form</p>
          <p class="text-3xl font-black text-gray-800 dark:text-white">{{ stats.total }} <span class="text-sm font-normal text-gray-400">Hari Ini</span></p>
        </div>
        <div class="bg-white dark:bg-amanah-card p-5 rounded-xl border border-gray-200 dark:border-gray-800 shadow-sm transition-colors">
          <p class="text-xs font-bold text-gray-500 dark:text-gray-400 uppercase tracking-wider mb-1">Terkirim</p>
          <p class="text-3xl font-black text-emerald-600 dark:text-amanah-green">{{ stats.selesai }} <span class="text-sm font-normal text-gray-400">Sekolah</span></p>
        </div>
        <div class="bg-white dark:bg-amanah-card p-5 rounded-xl border border-gray-200 dark:border-gray-800 shadow-sm transition-colors">
          <p class="text-xs font-bold text-gray-500 dark:text-gray-400 uppercase tracking-wider mb-1">Dalam Perjalanan</p>
          <p class="text-3xl font-black text-blue-600 dark:text-amanah-blue">{{ stats.diJalan }} <span class="text-sm font-normal text-gray-400">Aktif</span></p>
        </div>
        <div class="bg-white dark:bg-amanah-card p-5 rounded-xl border border-gray-200 dark:border-gray-800 shadow-sm transition-colors">
          <p class="text-xs font-bold text-gray-500 dark:text-gray-400 uppercase tracking-wider mb-1">Masih Dimasak</p>
          <p class="text-3xl font-black text-amber-500">{{ stats.proses }} <span class="text-sm font-normal text-gray-400">Dapur</span></p>
        </div>
      </div>

      <div class="bg-white dark:bg-amanah-card rounded-xl shadow-sm border border-gray-200 dark:border-gray-800 overflow-hidden transition-colors">
        <div class="p-5 border-b border-gray-100 dark:border-gray-800 bg-gray-50 dark:bg-gray-800/50">
          <h2 class="font-semibold text-gray-700 dark:text-gray-200">Manifes Pengiriman Hari Ini</h2>
        </div>

        <div class="p-5">
          <div v-if="isLoading" class="space-y-4 animate-pulse">
            <div class="h-6 bg-gray-200 dark:bg-gray-700 rounded w-full mb-6"></div>
            <div v-for="i in 3" :key="i" class="flex justify-between items-center border-b dark:border-gray-700 pb-4 last:border-0">
              <div class="h-4 bg-gray-200 dark:bg-gray-700 rounded w-12"></div>
              <div class="h-4 bg-gray-200 dark:bg-gray-700 rounded w-48"></div>
              <div class="h-4 bg-gray-200 dark:bg-gray-700 rounded w-16"></div>
              <div class="h-4 bg-gray-200 dark:bg-gray-700 rounded w-24"></div>
              <div class="h-8 bg-gray-200 dark:bg-gray-700 rounded w-32"></div>
            </div>
          </div>

          <div v-else class="overflow-x-auto">
            <table class="w-full text-left border-collapse whitespace-nowrap">
              <thead>
              <tr class="text-sm text-gray-500 dark:text-gray-400 border-b dark:border-gray-700">
                <th class="pb-3 font-medium px-2">ID</th>
                <th class="pb-3 font-medium px-2">Tujuan (Sekolah)</th>
                <th class="pb-3 font-medium px-2 text-center">Skor Gizi AI</th>
                <th class="pb-3 font-medium px-2 text-center">Status Saat Ini</th>
                <th class="pb-3 font-medium px-2 text-right">Aksi</th>
              </tr>
              </thead>
              <tbody>
              <tr v-for="item in pengirimanList" :key="item.ID" class="border-b dark:border-gray-800 last:border-0 hover:bg-gray-50 dark:hover:bg-gray-800/50 transition-colors">
                <td class="py-4 font-medium text-gray-900 dark:text-gray-100 px-2">#{{ item.ID }}</td>
                <td class="py-4 text-gray-600 dark:text-gray-300 px-2">{{ item.Sekolah?.nama_sekolah }}</td>
                <td class="py-4 text-center px-2">
                  <span class="px-2.5 py-1 bg-emerald-100 dark:bg-amanah-green/20 text-emerald-700 dark:text-amanah-green text-xs rounded-md font-bold border border-emerald-200 dark:border-amanah-green/30">
                    {{ item.skor_gizi_ai }}/100
                  </span>
                </td>
                <td class="py-4 text-center px-2">
                  <span class="px-3 py-1 rounded-full text-[10px] font-bold uppercase tracking-wider"
                        :class="{
                          'bg-amber-100 text-amber-700 dark:bg-amber-500/20 dark:text-amber-400': item.status === 'PROSES_MASAK',
                          'bg-blue-100 text-blue-700 dark:bg-amanah-blue/20 dark:text-blue-400': item.status === 'DIKIRIM',
                          'bg-emerald-100 text-emerald-700 dark:bg-amanah-green/20 dark:text-amanah-green': item.status === 'SELESAI'
                        }">
                    {{ item.status }}
                  </span>
                </td>
                <td class="py-4 text-right flex flex-col gap-2 items-end px-2">

                  <label v-if="item.status === 'PROSES_MASAK' && item.skor_gizi_ai === 0" class="cursor-pointer px-4 py-2 bg-slate-800 dark:bg-gray-700 text-white text-xs rounded-lg hover:bg-slate-700 dark:hover:bg-gray-600 transition font-medium border border-slate-700 dark:border-gray-600">
                    <span v-if="!isUploading">📸 Audit Gizi AI</span>
                    <span v-else class="animate-pulse">Memproses...</span>
                    <input type="file" accept="image/*" capture="environment" class="hidden" @change="e => handleFileUpload(e, item.ID)" :disabled="isUploading" />
                  </label>

                  <button
                      v-if="item.status === 'PROSES_MASAK' && item.skor_gizi_ai > 0"
                      @click="tugaskanKurir(item.ID)"
                      class="px-4 py-2 bg-emerald-600 dark:bg-amanah-green text-white dark:text-gray-900 text-xs rounded-lg hover:bg-emerald-700 dark:hover:bg-[#00e676] transition font-bold shadow-sm">
                    Tugaskan Kurir 🚚
                  </button>

                  <span v-if="item.status !== 'PROSES_MASAK'" class="text-xs text-gray-400 dark:text-gray-500 italic">Terkunci</span>
                </td>
              </tr>
              <tr v-if="pengirimanList.length === 0">
                <td colspan="5" class="text-center py-8 text-gray-500 dark:text-gray-400">Belum ada jadwal pengiriman hari ini.</td>
              </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

    </div>

  </DashboardLayout>
</template>