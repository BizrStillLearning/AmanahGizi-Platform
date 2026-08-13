<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '../../components/layout/DashboardLayout.vue'
import FormPreAuditH1 from '../../components/FormPreAuditH1.vue'
import FormAuditKamera from '../../components/FormAuditKamera.vue'
import api from '../../utils/api'

const router = useRouter()
const pengirimanList = ref([])
const selectedPengirimanId = ref('')

// Mengambil daftar tugas yang sedang berstatus PROSES_MASAK (lolos Fase 1, siap untuk Fase 2)
const fetchTugasAktif = async () => {
  try {
    const response = await api.get('/api/v1/pengiriman')
    const semuaTugas = response.data.data || []

    // Filter hanya yang berstatus PROSES_MASAK
    pengirimanList.value = semuaTugas.filter(item => {
      const statusSekarang = item.Status || item.status
      return statusSekarang === 'PROSES_MASAK'
    })

    // Set default pilihan pertama jika ada
    if (pengirimanList.value.length > 0) {
      selectedPengirimanId.value = pengirimanList.value[0].ID || pengirimanList.value[0].id
    }
  } catch (error) {
    console.error("Gagal mengambil data tugas:", error)
  }
}

// Menemukan resep rencana berdasarkan ID pengiriman yang dipilih
const selectedResep = computed(() => {
  if (!selectedPengirimanId.value) return 'Silakan pilih penugasan terlebih dahulu...'

  const target = pengirimanList.value.find(
      p => (p.ID || p.id) === selectedPengirimanId.value
  )

  return target ? (target.ResepRencana || target.resep_rencana) : 'Resep tidak ditemukan'
})

const handleLogout = () => {
  localStorage.clear()
  router.push('/login')
}

onMounted(() => {
  fetchTugasAktif()
})

const navClass = "px-4 py-2 rounded-full text-sm font-medium transition-all duration-200"
const activeClass = "bg-green-600 text-white shadow-md shadow-emerald-600/20"
</script>

<template>
  <DashboardLayout>
    <template #nav-menu>
      <div class="flex items-center gap-1 rounded-full bg-gray-100 dark:bg-gray-800 p-1 border border-gray-200 dark:border-gray-700">
        <router-link to="/vendor/dashboard" :class="navClass" :active-class="activeClass">Dashboard</router-link>
        <router-link to="/vendor/uji-gizi" :class="navClass" :active-class="activeClass">Uji Gizi AI</router-link>
        <router-link to="/vendor/logistik" :class="navClass" :active-class="activeClass">Logistik Lokal</router-link>
        <router-link to="/vendor/armada" :class="navClass" :active-class="activeClass">Manajemen Armada</router-link>
      </div>
    </template>

    <template #actions>
      <div class="flex items-center gap-3 border-l border-gray-200 dark:border-gray-700 pl-4 ml-2">
        <div class="w-8 h-8 rounded-full bg-emerald-100 border border-emerald-500 flex items-center justify-center text-emerald-700 font-bold text-xs">V</div>
        <button @click="handleLogout" class="text-sm font-medium text-red-600 hover:underline">Logout</button>
      </div>
    </template>

    <div class="max-w-4xl mx-auto space-y-8 pb-10">

      <div>
        <h1 class="text-3xl font-extrabold text-gray-900 dark:text-white tracking-tight">Two-Stage AI Audit</h1>
        <p class="text-gray-500 dark:text-gray-400 mt-2 text-sm">Kelola rancangan menu H-1 dan komparasi visual masakan aktual Hari-H untuk memastikan integritas gizi secara otomatis.</p>
      </div>

      <FormPreAuditH1 @resep-disetujui="fetchTugasAktif" />

      <div class="flex items-center py-4">
        <div class="flex-grow border-t border-gray-300 dark:border-gray-700"></div>
        <span class="flex-shrink-0 mx-4 text-gray-400 dark:text-gray-500 text-sm font-medium uppercase tracking-widest">Hari Pengiriman (Hari-H)</span>
        <div class="flex-grow border-t border-gray-300 dark:border-gray-700"></div>
      </div>

      <div class="bg-white dark:bg-[#1e1e1e] rounded-2xl border border-gray-200 dark:border-gray-800 shadow-sm overflow-hidden p-6 transition-colors">

        <div class="flex flex-col sm:flex-row justify-between items-start sm:items-center mb-6 gap-4">
          <div>
            <h2 class="text-lg font-bold text-gray-800 dark:text-gray-100 uppercase tracking-wide">Pilih Penugasan Aktif</h2>
            <p class="text-xs text-gray-500 mt-1">Pilih data pengiriman yang statusnya "Proses Masak".</p>
          </div>

          <select
              v-model="selectedPengirimanId"
              class="w-full sm:w-auto px-4 py-2.5 bg-gray-50 dark:bg-[#121212] border border-gray-300 dark:border-gray-700 rounded-xl text-sm font-medium outline-none text-gray-700 dark:text-gray-200 focus:ring-2 focus:ring-amber-500"
          >
            <option value="" disabled>-- Pilih Tujuan Sekolah --</option>
            <option v-for="item in pengirimanList" :key="item.ID || item.id" :value="item.ID || item.id">
              ID: {{ item.ID || item.id }} - {{ item.Sekolah?.NamaSekolah || item.Sekolah?.nama_sekolah || 'Sekolah Tidak Diketahui' }}
            </option>
          </select>
        </div>

        <div v-if="selectedPengirimanId">
          <FormAuditKamera
              :pengirimanId="selectedPengirimanId"
              :resepRencana="selectedResep"
              @audit-selesai="fetchTugasAktif"
          />
        </div>

        <div v-else class="text-center py-10 bg-gray-50 dark:bg-[#121212] rounded-xl border border-dashed border-gray-300 dark:border-gray-700">
          <span class="text-3xl mb-3 block">🍽️</span>
          <p class="text-gray-500 font-medium">Silakan pilih tujuan sekolah terlebih dahulu untuk memulai Uji Kamera AI.</p>
        </div>

      </div>
    </div>
  </DashboardLayout>
</template>

