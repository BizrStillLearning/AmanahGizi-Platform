<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '../../components/layout/DashboardLayout.vue'
import api from '../../utils/api'
import Swal from 'sweetalert2'

const router = useRouter()
const tugasList = ref([])
const otpInput = ref('')
const isLoading = ref(false)

const latitude = ref(null)
const longitude = ref(null)
const geoStatus = ref('Sedang melacak lokasi...')

const handleLogout = () => {
  localStorage.clear()
  router.push('/login')
}

const fetchTugas = async () => {
  try {
    const response = await api.get('/api/v1/pengiriman')
    tugasList.value = response.data.data.filter(t =>
        t.Status === 'SIAP_KIRIM' || t.Status === 'DIKIRIM' || t.Status === 'PROSES_MASAK'
    )
  } catch (error) {
    console.error("Gagal mengambil data tugas:", error)
  }
}

const getLocation = () => {
  if (navigator.geolocation) {
    navigator.geolocation.getCurrentPosition(
        (position) => {
          latitude.value = position.coords.latitude
          longitude.value = position.coords.longitude
          geoStatus.value = '📍 Lokasi GPS aktif dan tervalidasi'
        },
        (error) => {
          geoStatus.value = '⚠️ Akses GPS ditolak. Anda tidak bisa menyelesaikan pengiriman.'
        },
        { enableHighAccuracy: true }
    )
  } else {
    geoStatus.value = 'Browser Anda tidak mendukung Geolocation.'
  }
}

const submitOTP = async (idPengiriman) => {
  if (!latitude.value || !longitude.value) {
    return Swal.fire('Akses Ditolak', 'Sistem tidak dapat mendeteksi lokasi GPS Anda.', 'error')
  }
  if (otpInput.value.length < 6) {
    return Swal.fire('Peringatan', 'OTP harus 6 digit.', 'warning')
  }

  isLoading.value = true
  try {
    const response = await api.post(`/api/v1/pengiriman/${idPengiriman}/selesaikan`, {
      otp: otpInput.value,
      latitude: latitude.value,
      longitude: longitude.value
    })

    Swal.fire('Berhasil!', `Jarak tervalidasi: ${response.data.jarak.toFixed(2)} meter. Pengiriman selesai.`, 'success')
    otpInput.value = ''
    fetchTugas()
  } catch (error) {
    const errorMsg = error.response?.data?.error || 'Terjadi kesalahan.'
    Swal.fire('Gagal Validasi', errorMsg, 'error')
  } finally {
    isLoading.value = false
  }
}

onMounted(() => {
  fetchTugas()
  getLocation()
})
</script>

<template>
  <DashboardLayout>
    <template #actions>
      <div class="flex items-center gap-3 border-l border-gray-200 dark:border-gray-700 pl-4">
        <button @click="handleLogout" class="text-sm font-medium text-red-600 hover:underline">Logout</button>
      </div>
    </template>

    <div class="max-w-md mx-auto space-y-6 pb-20">
      <div class="bg-purple-600 rounded-2xl p-6 text-white shadow-lg">
        <h1 class="text-2xl font-bold mb-1">Tugas Pengantaran</h1>
        <p class="text-purple-200 text-sm">Pastikan Anda berada di area sekolah untuk input OTP.</p>
        <div class="mt-4 p-3 bg-white/20 rounded-lg backdrop-blur-sm text-sm font-medium">
          {{ geoStatus }}
        </div>
      </div>

      <div v-if="tugasList.length === 0" class="text-center py-10">
        <p class="text-gray-500">Belum ada tugas pengantaran aktif.</p>
      </div>

      <div v-for="tugas in tugasList" :key="tugas.ID" class="bg-white dark:bg-[#1e1e1e] border border-gray-200 dark:border-gray-800 rounded-2xl p-6 shadow-sm">
        <div class="flex justify-between items-start mb-4">
          <div>
            <h3 class="font-bold text-lg text-gray-900 dark:text-gray-100">{{ tugas.Sekolah?.NamaSekolah || 'Sekolah' }}</h3>
            <p class="text-xs text-gray-500 mt-1">Order ID: #{{ tugas.ID }}</p>
          </div>
          <span class="px-3 py-1 bg-amber-100 text-amber-700 rounded-full text-xs font-bold uppercase">{{ tugas.Status }}</span>
        </div>

        <div class="space-y-4">
          <div>
            <label class="block text-xs font-medium text-gray-500 uppercase tracking-wide mb-1">Input OTP dari Guru Piket</label>
            <input
                v-model="otpInput"
                type="text"
                maxlength="6"
                placeholder="Masukkan 6 Digit OTP"
                class="w-full text-center text-2xl font-bold tracking-[0.5em] px-4 py-3 bg-gray-50 dark:bg-[#121212] border border-gray-300 dark:border-gray-700 rounded-xl focus:ring-2 focus:ring-purple-500 outline-none text-gray-900 dark:text-white"
            />
          </div>
          <button
              @click="submitOTP(tugas.ID)"
              :disabled="isLoading || otpInput.length < 6"
              class="w-full py-3 bg-purple-600 text-white rounded-xl font-bold shadow-md hover:bg-purple-700 disabled:opacity-50 transition-colors"
          >
            {{ isLoading ? 'Memvalidasi Geofence...' : 'Verifikasi Lokasi & Selesaikan' }}
          </button>
        </div>
      </div>
    </div>
  </DashboardLayout>
</template>