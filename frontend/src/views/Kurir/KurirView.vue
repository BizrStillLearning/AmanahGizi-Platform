<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '../../components/layout/DashboardLayout.vue'
import api from '../../utils/api'
import Swal from 'sweetalert2'

const router = useRouter()

const activeTask = ref(null)
const isLoading = ref(true)
const isSubmitting = ref(false)
const inputOTP = ref('')

const fetchTugasKurir = async () => {
  isLoading.value = true
  try {
    const response = await api.get('/pengiriman')
    const semuaTugas = response.data.data || []
    activeTask.value = semuaTugas.find(t => t.Status === 'DIKIRIM' || t.status === 'DIKIRIM') || null
  } catch (error) {
    console.error("Gagal menarik data tugas:", error)
  } finally {
    isLoading.value = false
  }
}

const selesaikanTugas = () => {
  if (inputOTP.value.length !== 6) {
    return Swal.fire('Format Salah', 'PIN harus terdiri dari 6 digit angka.', 'warning')
  }

  isSubmitting.value = true

  if (!navigator.geolocation) {
    isSubmitting.value = false
    return Swal.fire('Error GPS', 'Perangkat/Browser Anda tidak mendukung Geolocation.', 'error')
  }

  navigator.geolocation.getCurrentPosition(
      async (position) => {
        const userLat = position.coords.latitude
        const userLng = position.coords.longitude

        try {
          const response = await api.patch(`/pengiriman/${activeTask.value.ID}/selesai`, {
            otp: inputOTP.value,
            latitude: userLat,
            longitude: userLng
          })

          await Swal.fire({
            title: 'Akses Diterima!',
            text: `Jarak Anda terkonfirmasi valid (${Math.round(response.data.jarak)} meter dari target). Distribusi Selesai!`,
            icon: 'success',
            confirmButtonColor: '#059669'
          })

          inputOTP.value = ''
          fetchTugasKurir()
        } catch (error) {
          const errorMsg = error.response?.data?.error || 'Gagal memverifikasi penyerahan.'
          Swal.fire('Verifikasi Ditolak', errorMsg, 'error')
        } finally {
          isSubmitting.value = false
        }
      },
      (geoError) => {
        isSubmitting.value = false
        Swal.fire('Akses GPS Ditolak', 'Sistem mewajibkan akses lokasi untuk mencegah kecurangan. Izinkan GPS di browser Anda.', 'error')
      },
      { enableHighAccuracy: true, timeout: 10000 }
  )
}

const handleLogout = () => {
  localStorage.clear()
  router.push('/login')
}

onMounted(() => {
  fetchTugasKurir()
})

const navClass =
    "px-4 py-2 rounded-full text-sm font-medium transition-all duration-200"

const activeClass =
    "bg-green-600 text-white shadow-md shadow-emerald-600/20"
</script>

<template>
  <DashboardLayout>

    <template #nav-menu>
      <router-link
          to="/kurir/dashboard"
          :class="navClass"
          :active-class="activeClass"
      >
        Tugas Aktif
      </router-link>

      <router-link
          to="/kurir/riwayat"
          :class="navClass"
          :active-class="activeClass"
      >
        Riwayat Antar
      </router-link>
    </template>

    <template #actions>
      <div class="flex items-center gap-3 border-l border-gray-200 dark:border-gray-700 pl-4 ml-2">
        <div class="w-8 h-8 rounded-full bg-amber-100 border border-amber-500 flex items-center justify-center text-amber-700 font-bold text-xs">
          K
        </div>
        <button @click="handleLogout" class="text-sm font-medium text-red-600 dark:text-red-400 hover:underline">
          Logout
        </button>
      </div>
    </template>

    <div class="max-w-3xl mx-auto space-y-6 mt-4">

      <div class="bg-white dark:bg-amanah-card p-6 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm flex justify-between items-center transition-colors">
        <div>
          <h1 class="text-2xl font-bold text-gray-800 dark:text-gray-100">Tugas Pengantaran Aktif</h1>
          <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">Sistem Segel Pintar (Smart Lock GPS)</p>
        </div>
        <button @click="fetchTugasKurir" class="p-2 bg-gray-100 dark:bg-gray-800 text-gray-600 dark:text-gray-300 rounded-lg hover:bg-gray-200 dark:hover:bg-gray-700 transition-colors">
          <svg class="w-5 h-5" :class="{'animate-spin text-amber-500': isLoading}" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"></path></svg>
        </button>
      </div>

      <div v-if="isLoading" class="bg-white dark:bg-amanah-card p-10 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm animate-pulse flex flex-col items-center">
        <div class="w-16 h-16 bg-gray-200 dark:bg-gray-700 rounded-full mb-4"></div>
        <div class="h-6 w-48 bg-gray-200 dark:bg-gray-700 rounded mb-2"></div>
      </div>

      <div v-else-if="!activeTask" class="bg-white dark:bg-amanah-card p-12 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm text-center transition-colors">
        <div class="text-6xl mb-6">🛵</div>
        <h2 class="text-xl font-bold text-gray-800 dark:text-gray-100">Anda Sedang Stanby</h2>
        <p class="text-gray-500 dark:text-gray-400 mt-2">Belum ada tugas pengantaran yang diserahkan oleh Dapur Vendor ke Anda saat ini.</p>
      </div>

      <div v-else class="bg-white dark:bg-amanah-card rounded-xl border-2 border-amber-400 dark:border-amber-600 shadow-lg overflow-hidden transition-colors">

        <div class="bg-amber-50 dark:bg-amber-900/20 p-6 border-b border-amber-100 dark:border-amber-800">
          <div class="flex items-start justify-between">
            <div>
              <span class="px-3 py-1 bg-amber-200 text-amber-800 dark:bg-amber-500/30 dark:text-amber-300 text-xs font-bold rounded-full uppercase tracking-wider">Target Lokasi</span>
              <h2 class="text-2xl font-bold text-gray-800 dark:text-gray-100 mt-3">{{ activeTask?.Sekolah?.nama_sekolah || 'Nama Sekolah' }}</h2>
              <p class="text-sm text-gray-600 dark:text-gray-400 mt-1 font-mono">Lat: {{ activeTask?.Sekolah?.latitude }} | Lng: {{ activeTask?.Sekolah?.longitude }}</p>
            </div>
            <div class="w-12 h-12 bg-amber-100 dark:bg-amber-800/50 rounded-full flex items-center justify-center text-2xl shadow-sm">🏫</div>
          </div>
        </div>

        <div class="p-8 text-center space-y-6">
          <div>
            <h3 class="text-lg font-bold text-gray-800 dark:text-gray-200">Buka Segel Makanan</h3>
            <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">Minta 6 digit PIN dari pihak sekolah (guru piket) saat Anda tiba di lokasi.</p>
          </div>

          <div class="max-w-xs mx-auto">
            <input
                v-model="inputOTP"
                type="text"
                maxlength="6"
                placeholder="••••••"
                class="w-full text-center text-4xl font-mono tracking-[0.5em] font-black text-gray-800 dark:text-gray-100 bg-gray-50 dark:bg-[#1e1e1e] border-2 border-gray-300 dark:border-gray-600 rounded-xl py-4 focus:outline-none focus:border-amber-500 transition-colors placeholder:font-sans placeholder:tracking-normal placeholder:font-medium placeholder:text-gray-300 dark:placeholder:text-gray-700"
            >
          </div>

          <button
              @click="selesaikanTugas"
              :disabled="isSubmitting || inputOTP.length < 6"
              class="w-full max-w-xs mx-auto py-4 bg-amber-500 hover:bg-amber-600 text-white font-bold rounded-xl shadow-lg transition-all disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center gap-2"
          >
            <span v-if="isSubmitting" class="flex items-center gap-2">
              <svg class="w-5 h-5 animate-spin" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"></path></svg>
              Memverifikasi GPS...
            </span>
            <span v-else>Verifikasi & Selesaikan Tugas</span>
          </button>
        </div>

      </div>
    </div>
  </DashboardLayout>
</template>

