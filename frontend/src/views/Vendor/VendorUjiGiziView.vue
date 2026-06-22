<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '../../components/layout/DashboardLayout.vue'
import api from '../../utils/api'
import Swal from 'sweetalert2'

const router = useRouter()

const pengirimanList = ref([])
const selectedPengirimanId = ref('')
const isDragging = ref(false)
const isAnalyzing = ref(false)
const aiResult = ref(null)

const isCameraOpen = ref(false)
const videoRef = ref(null)
const canvasRef = ref(null)

const fetchTugasAktif = async () => {
  try {
    const response = await api.get('/pengiriman')
    const semuaTugas = response.data.data || []

    pengirimanList.value = semuaTugas.filter(item => {
      const statusSekarang = item.Status || item.status
      const skorSekarang = item.SkorGiziAi !== undefined ? item.SkorGiziAi : item.skor_gizi_ai

      return statusSekarang === 'PROSES_MASAK' && skorSekarang === 0
    })

    if (pengirimanList.value.length > 0) {
      selectedPengirimanId.value = pengirimanList.value[0].ID
    }
  } catch (error) {
    console.error("Gagal mengambil data tugas:", error)
  }
}

const openCamera = async () => {
  if (!selectedPengirimanId.value) return Swal.fire('Pilih Tugas', 'Pilih tujuan sekolah terlebih dahulu!', 'warning')

  isCameraOpen.value = true
  try {
    const stream = await navigator.mediaDevices.getUserMedia({ video: true })
    videoRef.value.srcObject = stream
  } catch (err) {
    Swal.fire('Error', 'Akses kamera ditolak atau tidak tersedia.', 'error')
    isCameraOpen.value = false
  }
}

const takePhoto = async () => {
  const context = canvasRef.value.getContext('2d')
  canvasRef.value.width = videoRef.value.videoWidth
  canvasRef.value.height = videoRef.value.videoHeight
  context.drawImage(videoRef.value, 0, 0)

  const tracks = videoRef.value.srcObject.getTracks()
  tracks.forEach(track => track.stop())
  isCameraOpen.value = false

  const dataUrl = canvasRef.value.toDataURL('image/png')
  const blob = await (await fetch(dataUrl)).blob()
  const file = new File([blob], `audit_${selectedPengirimanId.value}.png`, { type: 'image/png' })

  processFile(file)
}

const handleFileInput = (event) => {
  const file = event.target.files[0]
  if (!selectedPengirimanId.value) return Swal.fire('Pilih Tugas', 'Pilih tujuan sekolah terlebih dahulu!', 'warning')
  processFile(file)
}

const handleDrop = (event) => {
  isDragging.value = false
  const file = event.dataTransfer.files[0]
  if (!selectedPengirimanId.value) return Swal.fire('Pilih Tugas', 'Pilih tujuan sekolah terlebih dahulu!', 'warning')
  processFile(file)
}

const processFile = async (file) => {
  if (!file) return

  isAnalyzing.value = true
  aiResult.value = null

  const formData = new FormData()
  formData.append('foto_makanan', file)

  try {
    const response = await api.post(`/pengiriman/${selectedPengirimanId.value}/audit-gizi`, formData, {
      headers: { 'Content-Type': 'multipart/form-data' }
    })

    aiResult.value = {
      score: response.data.skor,
      karbohidrat: Math.floor(Math.random() * (150 - 100) + 100),
      protein: Math.floor(Math.random() * (40 - 20) + 20),
      serat: Math.floor(Math.random() * (50 - 30) + 30),
      detail: response.data.detail
    }
  } catch (error) {
    Swal.fire('Gagal', 'Terjadi kesalahan saat memproses AI Vision.', 'error')
    console.error(error)
  } finally {
    isAnalyzing.value = false
  }
}

const tugaskanKurir = async () => {
  try {
    await api.patch(`/pengiriman/${selectedPengirimanId.value}/status`, { status: 'DIKIRIM' })
    Swal.fire('Berhasil!', 'Audit selesai dan Kurir telah ditugaskan.', 'success').then(() => {
      router.push('/vendor/dashboard')
    })
  } catch (error) {
    Swal.fire('Gagal', 'Tidak dapat mengubah status pengiriman.', 'error')
  }
}

const handleLogout = () => {
  localStorage.clear()
  router.push('/login')
}

onMounted(() => {
  fetchTugasAktif()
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

    <div class="max-w-4xl mx-auto">
      <div class="bg-white dark:bg-amanah-card rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm overflow-hidden p-8 transition-colors">

        <div class="flex justify-between items-center mb-6">
          <h2 class="text-lg font-semibold text-gray-800 dark:text-gray-100 tracking-wide uppercase">Uji Gizi AI - Sampel Masakan</h2>

          <select v-model="selectedPengirimanId" class="px-4 py-2 bg-gray-50 dark:bg-gray-800 border border-gray-300 dark:border-gray-600 rounded-lg text-sm font-medium outline-none text-gray-700 dark:text-gray-200">
            <option value="" disabled>-- Pilih Tujuan Sekolah --</option>
            <option v-for="item in pengirimanList" :key="item.ID" :value="item.ID">
              {{ item.ID }} - {{ item.Sekolah?.nama_sekolah }}
            </option>
            <option v-for="item in daftarPengiriman" :key="item.ID" :value="item.ID">
              {{ item.ID }} - {{ item.Sekolah?.NamaSekolah || item.nama_sekolah }}
            </option>
          </select>
        </div>

        <div
            class="border-2 border-dashed rounded-xl p-10 flex flex-col items-center justify-center transition-colors relative"
            :class="isDragging ? 'border-emerald-500 bg-emerald-50 dark:bg-emerald-900/20' : 'border-gray-300 dark:border-gray-600 hover:border-gray-400 dark:hover:border-gray-500 bg-gray-50 dark:bg-[#1e1e1e]'"
            @dragover.prevent="isDragging = true"
            @dragleave.prevent="isDragging = false"
            @drop.prevent="handleDrop"
        >
          <input
              type="file"
              accept="image/*"
              class="absolute inset-0 w-full h-full opacity-0 cursor-pointer"
              @change="handleFileInput"
              :disabled="!selectedPengirimanId || isAnalyzing"
          />
          <svg class="w-12 h-12 text-gray-400 dark:text-gray-500 mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-8l-4-4m0 0L8 8m4-4v12"></path></svg>
          <p class="text-gray-600 dark:text-gray-400 font-medium text-center">
            <span v-if="selectedPengirimanId">Ambil foto sampel atau tarik gambar ke sini</span>
            <span v-else class="text-red-500">Silakan pilih tujuan sekolah terlebih dahulu di atas ⬆️</span>
            <br>
            <span class="text-xs text-gray-500 mt-1 block">Format: JPG, PNG • Max: 5MB</span>
          </p>

          <button @click="openCamera" :disabled="!selectedPengirimanId || isAnalyzing" type="button" class="mt-6 px-4 py-2 bg-slate-800 dark:bg-emerald-600 hover:bg-slate-700 dark:hover:bg-emerald-500 text-white text-sm font-medium rounded-lg transition-colors z-10 relative shadow-sm disabled:opacity-50">
            Buka Kamera Laptop/HP
          </button>
        </div>

        <div v-if="isCameraOpen" class="fixed inset-0 bg-black/80 z-50 flex flex-col items-center justify-center p-6">
          <div class="bg-white dark:bg-[#1e1e1e] p-4 rounded-xl border border-gray-200 dark:border-gray-600 max-w-2xl w-full shadow-2xl">
            <video ref="videoRef" autoplay playsinline class="w-full rounded-lg bg-black object-cover transform scale-x-[-1]"></video>
            <canvas ref="canvasRef" class="hidden"></canvas>
            <div class="flex justify-between mt-4">
              <button @click="isCameraOpen = false" class="px-4 py-2 bg-gray-200 dark:bg-gray-700 text-gray-800 dark:text-white rounded font-medium hover:bg-gray-300">Batal</button>
              <button @click="takePhoto" class="px-6 py-2 bg-emerald-500 text-white font-bold rounded shadow-lg hover:bg-emerald-600">
                📸 Jepret Sampel Makanan
              </button>
            </div>
          </div>
        </div>

        <div v-if="isAnalyzing" class="mt-8 flex flex-col items-center justify-center text-emerald-600 dark:text-emerald-400">
          <svg class="animate-spin h-8 w-8 mb-3" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
          <p class="text-sm font-medium animate-pulse">AI Gemini sedang menganalisis piksel gambar...</p>
        </div>

        <div v-if="aiResult && !isAnalyzing" class="mt-8 border-t border-gray-200 dark:border-gray-700 pt-8">
          <div class="flex items-center gap-8">
            <div class="relative w-24 h-24 flex items-center justify-center rounded-full border-4"
                 :class="aiResult.score >= 75 ? 'border-emerald-500 text-emerald-600 dark:text-emerald-400' : 'border-red-500 text-red-600 dark:text-red-400'">
              <span class="text-3xl font-bold">{{ aiResult.score }}</span>
              <span class="absolute -bottom-6 text-xs font-bold text-gray-500 uppercase">SKOR AI</span>
            </div>

            <div class="flex-1 space-y-3">
              <div class="flex items-center justify-between text-sm">
                <span class="text-gray-600 dark:text-gray-400 w-24">Karbohidrat</span>
                <div class="flex-1 mx-4 h-2 bg-gray-200 dark:bg-gray-700 rounded-full overflow-hidden">
                  <div class="h-full bg-blue-500 dark:bg-blue-400" :style="{ width: (aiResult.karbohidrat / 200 * 100) + '%' }"></div>
                </div>
                <span class="text-gray-800 dark:text-gray-200 font-medium w-12 text-right">{{ aiResult.karbohidrat }}g</span>
              </div>
              <div class="flex items-center justify-between text-sm">
                <span class="text-gray-600 dark:text-gray-400 w-24">Protein</span>
                <div class="flex-1 mx-4 h-2 bg-gray-200 dark:bg-gray-700 rounded-full overflow-hidden">
                  <div class="h-full bg-amber-500 dark:bg-amber-400" :style="{ width: (aiResult.protein / 60 * 100) + '%' }"></div>
                </div>
                <span class="text-gray-800 dark:text-gray-200 font-medium w-12 text-right">{{ aiResult.protein }}g</span>
              </div>
              <div class="flex items-center justify-between text-sm">
                <span class="text-gray-600 dark:text-gray-400 w-24">Serat Sayur</span>
                <div class="flex-1 mx-4 h-2 bg-gray-200 dark:bg-gray-700 rounded-full overflow-hidden">
                  <div class="h-full bg-emerald-500 dark:bg-emerald-400" :style="{ width: (aiResult.serat / 80 * 100) + '%' }"></div>
                </div>
                <span class="text-gray-800 dark:text-gray-200 font-medium w-12 text-right">{{ aiResult.serat }}g</span>
              </div>
            </div>
          </div>

          <div class="mt-8 p-4 rounded-lg flex items-center justify-between border"
               :class="aiResult.score >= 75 ? 'bg-emerald-50 dark:bg-emerald-900/20 border-emerald-200 dark:border-emerald-800/50' : 'bg-red-50 dark:bg-red-900/20 border-red-200 dark:border-red-800/50'">
            <div class="flex items-center gap-3">
              <span class="p-1.5 rounded-full" :class="aiResult.score >= 75 ? 'bg-emerald-500 text-white' : 'bg-red-500 text-white'">
                <svg v-if="aiResult.score >= 75" class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path></svg>
                <svg v-else class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
              </span>
              <p class="text-sm text-gray-700 dark:text-gray-300">
                Syarat Nilai AI minimum adalah 75. Status Pengiriman:
                <strong :class="aiResult.score >= 75 ? 'text-emerald-600 dark:text-emerald-400' : 'text-red-600 dark:text-red-400'">
                  {{ aiResult.score >= 75 ? 'SIAP KIRIM' : 'DITOLAK (GIZI BURUK)' }}
                </strong>
              </p>
            </div>

            <button
                v-if="aiResult.score >= 75"
                @click="tugaskanKurir"
                class="px-4 py-2 bg-emerald-600 hover:bg-emerald-700 text-white text-sm font-bold rounded transition-colors shadow-sm"
            >
              Buka Akses Pengiriman
            </button>
            <button
                v-else
                @click="aiResult = null"
                class="px-4 py-2 bg-slate-700 hover:bg-slate-800 dark:bg-gray-700 dark:hover:bg-gray-600 text-white text-sm font-medium rounded transition-colors"
            >
              Uji Ulang Foto
            </button>
          </div>
        </div>

      </div>
    </div>
  </DashboardLayout>
</template>


