<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../store/auth'

const router = useRouter()
const authStore = useAuthStore()

const gpsStatus = ref('pasif')
const isLocating = ref(false)
const isSubmitting = ref(false)
const pesanGeofence = ref('')
const jarakValid = ref(false)
const inputOtp = ref('')
const errorOtp = ref('')
const isLoading = ref(true)

const activeTask = ref(null)
const currentLat = ref(0)
const currentLng = ref(0)

const googleMapsLink = computed(() => {
  if (!activeTask.value) return '#'
  return `https://www.google.com/maps/search/?api=1&query=${activeTask.value.Sekolah.latitude},${activeTask.value.Sekolah.longitude}`
})

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}

const fetchTugas = async () => {
  try {
    const response = await fetch('http://localhost:8080/api/v1/pengiriman', {
      headers: { 'Authorization': `Bearer ${authStore.token}` }
    })
    const data = await response.json()
    if (response.ok && data.data.length > 0) {
      const tugas = data.data.find(t => t.status === 'DIKIRIM')
      activeTask.value = tugas || null
    }
  } catch (error) {
    console.error("Gagal load tugas:", error)
  } finally {
    isLoading.value = false
  }
}

const hitungJarakHaversine = (lat1, lon1, lat2, lon2) => {
  const R = 6371000
  const dLat = (lat2 - lat1) * Math.PI / 180
  const dLon = (lon2 - lon1) * Math.PI / 180
  const a = Math.sin(dLat/2) * Math.sin(dLat/2) +
      Math.cos(lat1 * Math.PI / 180) * Math.cos(lat2 * Math.PI / 180) * Math.sin(dLon/2) * Math.sin(dLon/2)
  const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1-a))
  return R * c
}

const verifikasiLokasi = () => {
  if (!activeTask.value) return

  if (!navigator.geolocation) {
    pesanGeofence.value = 'Browser Anda tidak mendukung sensor GPS.'
    gpsStatus.value = 'error'
    return
  }

  isLocating.value = true
  pesanGeofence.value = ''

  navigator.geolocation.getCurrentPosition(
      (position) => {
        gpsStatus.value = 'aktif'
        currentLat.value = position.coords.latitude
        currentLng.value = position.coords.longitude

        const jarakMeter = hitungJarakHaversine(
            activeTask.value.Sekolah.latitude, activeTask.value.Sekolah.longitude,
            currentLat.value, currentLng.value
        )
        const jarakBulat = Math.round(jarakMeter)

        if (jarakBulat <= 50) {
          jarakValid.value = true
          pesanGeofence.value = `Sukses! Anda berada di area sekolah (${jarakBulat}m). Silakan input OTP.`
        } else {
          jarakValid.value = false
          pesanGeofence.value = `Posisi Anda terdeteksi di luar radius sekolah! (Jarak: ${jarakBulat}m)`
        }
        isLocating.value = false
      },
      (error) => {
        gpsStatus.value = 'error'
        isLocating.value = false
        pesanGeofence.value = 'Gagal mengakses GPS. Pastikan izin lokasi aktif di browser.'
      },
      { enableHighAccuracy: true, timeout: 10000, maximumAge: 0 }
  )
}

const simulasiLokasiTepat = () => {
  if (!activeTask.value) return
  gpsStatus.value = 'aktif'
  currentLat.value = activeTask.value.Sekolah.latitude
  currentLng.value = activeTask.value.Sekolah.longitude
  jarakValid.value = true
  pesanGeofence.value = `[DEV MODE] Bypass GPS Sukses (0m). Silakan input OTP.`
}

const submitOtp = async () => {
  errorOtp.value = ''

  if (!inputOtp.value || inputOtp.value.length < 6) {
    errorOtp.value = 'Token OTP harus berisi 6 digit angka.'
    return
  }

  isSubmitting.value = true

  try {
    const response = await fetch(`http://localhost:8080/api/v1/pengiriman/${activeTask.value.ID}/selesai`, {
      method: 'PATCH',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${authStore.token}`
      },
      body: JSON.stringify({
        otp: inputOtp.value,
        latitude: currentLat.value,
        longitude: currentLng.value
      })
    })

    const data = await response.json()

    if (response.ok) {
      alert(`Berhasil! ${data.message}`)
      activeTask.value = null
      inputOtp.value = ''
      jarakValid.value = false
      pesanGeofence.value = ''
    } else {
      errorOtp.value = data.error
    }
  } catch (error) {
    console.error("Error validasi:", error)
    errorOtp.value = "Terjadi kesalahan sistem."
  } finally {
    isSubmitting.value = false
  }
}

onMounted(() => {
  fetchTugas()
})
</script>

<template>
  <div class="min-h-screen bg-gray-100 flex flex-col max-w-[420px] mx-auto shadow-2xl relative font-sans">

    <header class="bg-emerald-600 px-5 py-4 flex justify-between items-center sticky top-0 z-10 shadow-md">
      <div class="flex items-center gap-2 text-white">
        <div class="w-7 h-7 bg-white rounded-md flex items-center justify-center text-emerald-600 text-xs font-bold">AG</div>
        <span class="font-bold tracking-wide">Kurir</span>
      </div>
      <div class="flex items-center gap-4 text-white">
        <div class="flex items-center gap-1 text-[10px] font-medium bg-emerald-700 px-2 py-1 rounded-full">
          <svg class="w-4 h-4" :class="gpsStatus === 'aktif' ? 'text-green-300' : 'text-red-300'" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z"></path><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z"></path></svg>
          {{ gpsStatus === 'aktif' ? 'GPS OK' : 'GPS NONAKTIF' }}
        </div>
        <button @click="handleLogout" class="p-1 hover:text-emerald-200 transition-colors">
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"></path></svg>
        </button>
      </div>
    </header>

    <main class="flex-1 p-5 overflow-y-auto pb-24 space-y-5">
      <div class="grid grid-cols-2 gap-4">
        <div class="bg-white p-4 rounded-xl shadow-sm border border-gray-200">
          <p class="text-xs text-gray-500 font-medium mb-1">Sisa Antaran</p>
          <p class="text-2xl font-bold text-gray-800">{{ activeTask ? '1' : '0' }} <span class="text-sm font-normal text-gray-400">Sekolah</span></p>
        </div>
        <div class="bg-white p-4 rounded-xl shadow-sm border border-gray-200">
          <p class="text-xs text-gray-500 font-medium mb-1">Insentif Hari Ini</p>
          <p class="text-2xl font-bold text-emerald-600">Rp 45<span class="text-sm font-normal">Rb</span></p>
        </div>
      </div>

      <div v-if="isLoading" class="text-center py-10 text-gray-400 animate-pulse">
        Menyinkronkan data dengan satelit...
      </div>

      <div v-else-if="!activeTask" class="bg-white p-8 rounded-xl border border-gray-200 text-center shadow-sm">
        <div class="text-4xl mb-4">☕</div>
        <h2 class="text-lg font-bold text-gray-700">Tidak Ada Tugas</h2>
        <p class="text-gray-500 text-sm">Standby. Menunggu Vendor dapur umum menyerahkan logistik.</p>
      </div>

      <div v-else class="bg-white rounded-xl shadow-sm border-2 border-emerald-100 overflow-hidden">
        <div class="bg-emerald-50 px-5 py-3 border-b border-emerald-100 flex justify-between items-center">
          <span class="text-xs font-bold text-emerald-800 uppercase tracking-wider">Tujuan Saat Ini</span>
          <span class="px-2 py-1 bg-amber-100 text-amber-700 text-[10px] font-bold rounded">PRIORITAS</span>
        </div>

        <div class="p-5">
          <h2 class="text-xl font-bold text-gray-800 mb-1">{{ activeTask.Sekolah.nama_sekolah }}</h2>
          <p class="text-sm text-gray-500 mb-4 line-clamp-2">Titik Koordinat: {{ activeTask.Sekolah.latitude }}, {{ activeTask.Sekolah.longitude }}</p>

          <a :href="googleMapsLink" target="_blank" class="w-full flex justify-center items-center gap-2 bg-blue-50 text-blue-600 font-semibold py-2.5 rounded-lg border border-blue-100 mb-6">
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 20l-5.447-2.724A1 1 0 013 16.382V5.618a1 1 0 011.447-.894L9 7m0 13l6-3m-6 3V7m6 10l4.553 2.276A1 1 0 0021 18.382V7.618a1 1 0 00-.553-.894L15 4m0 13V4m0 0L9 7"></path></svg>
            Buka Navigasi Rute
          </a>

          <hr class="border-gray-100 mb-6" />

          <div class="space-y-4">
            <h3 class="text-sm font-bold text-gray-700 uppercase tracking-widest text-center">Serah Terima Logistik</h3>

            <button
                @click="verifikasiLokasi"
                :disabled="isLocating"
                class="w-full py-3 rounded-lg font-bold flex justify-center items-center gap-2 transition-all"
                :class="isLocating ? 'bg-gray-100 text-gray-400' : 'bg-gray-800 text-white hover:bg-gray-900 shadow-md'"
            >
              <svg v-if="isLocating" class="animate-spin h-5 w-5" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
              <svg v-else class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z"></path></svg>
              {{ isLocating ? 'Melacak Satelit...' : 'Verifikasi Lokasi Saya' }}
            </button>

            <button @click="simulasiLokasiTepat" class="text-[10px] text-gray-400 underline w-full text-center hover:text-emerald-500">
              [Dev: Simulasi GPS Tiba di Titik]
            </button>

            <div v-if="pesanGeofence" class="p-3 rounded-lg text-sm font-medium text-center border" :class="jarakValid ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-red-50 text-red-600 border-red-200'">
              {{ pesanGeofence }}
            </div>

            <div class="pt-2">
              <label class="block text-xs font-bold text-gray-500 mb-2 text-center" :class="{'opacity-50': !jarakValid}">Masukkan 6-Digit Token dari Guru</label>
              <input
                  v-model="inputOtp"
                  type="text"
                  maxlength="6"
                  placeholder="• • • • • •"
                  :disabled="!jarakValid"
                  class="w-full text-center text-3xl tracking-[1em] font-bold py-4 bg-gray-50 border-2 rounded-xl outline-none transition-all"
                  :class="!jarakValid ? 'border-gray-200 text-gray-300 bg-gray-100 cursor-not-allowed' : 'border-emerald-500 text-emerald-700 bg-white focus:ring-4 ring-emerald-100'"
              />
              <span v-if="errorOtp" class="text-red-500 text-xs mt-2 block text-center font-medium">{{ errorOtp }}</span>
            </div>

            <button
                @click="submitOtp"
                :disabled="!jarakValid || isSubmitting"
                class="w-full font-bold py-3.5 rounded-xl transition-all"
                :class="(!jarakValid || isSubmitting) ? 'bg-gray-200 text-gray-400 cursor-not-allowed' : 'bg-emerald-600 text-white shadow-lg hover:bg-emerald-700'"
            >
              {{ isSubmitting ? 'Memproses...' : 'Selesaikan Pengiriman' }}
            </button>
          </div>
        </div>
      </div>
    </main>

    <nav class="bg-white border-t border-gray-200 fixed bottom-0 w-full max-w-[420px] flex justify-around items-center pb-safe pt-2 px-2 z-20 shadow-[0_-4px_6px_-1px_rgba(0,0,0,0.05)]">
      <button class="flex flex-col items-center p-2 text-emerald-600 w-full">
        <svg class="w-6 h-6 mb-1" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2"></path></svg>
        <span class="text-[10px] font-bold">Tugas Aktif</span>
      </button>
      <button class="flex flex-col items-center p-2 text-gray-400 hover:text-emerald-500 transition-colors w-full">
        <svg class="w-6 h-6 mb-1" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
        <span class="text-[10px] font-medium">Riwayat Insentif</span>
      </button>
    </nav>
  </div>
</template>

<style scoped>
.pb-safe {
  padding-bottom: env(safe-area-inset-bottom, 16px);
}
</style>