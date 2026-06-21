<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../../store/auth.js'

const router = useRouter()
const authStore = useAuthStore()
const pengirimanList = ref([])
const isLoading = ref(true)

const fetchPengiriman = async () => {
  try {
    const response = await fetch('http://localhost:8080/api/v1/pengiriman', {
      headers: {
        'Authorization': `Bearer ${authStore.token}`
      }
    })
    const data = await response.json()
    if (response.ok) {
      pengirimanList.value = data.data
    }
  } catch (error) {
    console.error("Gagal mengambil data:", error)
  } finally {
    isLoading.value = false
  }
}

const tugaskanKurir = async (id) => {
  if (!confirm('Apakah makanan sudah siap dan diserahkan ke Kurir?')) return;

  try {
    const response = await fetch(`http://localhost:8080/api/v1/pengiriman/${id}/status`, {
      method: 'PATCH',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${authStore.token}`
      },
      body: JSON.stringify({ status: 'DIKIRIM' })
    })

    if (response.ok) {
      alert('Berhasil! Kurir sedang dalam perjalanan.')
      fetchPengiriman()
    } else {
      const errorData = await response.json()
      alert('Gagal: ' + errorData.error)
    }
  } catch (error) {
    console.error("Error updating status:", error)
  }
}

const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}

onMounted(() => {
  fetchPengiriman()
})
</script>

<template>
  <div class="min-h-screen bg-gray-50 p-8">
    <div class="max-w-5xl mx-auto">

      <header class="flex justify-between items-center mb-8">
        <div>
          <h1 class="text-3xl font-bold text-gray-800">Dashboard Vendor</h1>
          <p class="text-gray-500">Manajemen Dapur Umum & Logistik</p>
        </div>
        <button @click="handleLogout" class="px-4 py-2 bg-red-100 text-red-600 rounded-lg hover:bg-red-200 transition font-medium">
          Logout
        </button>
      </header>

      <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
        <div class="p-5 border-b border-gray-100 bg-gray-50">
          <h2 class="font-semibold text-gray-700">Manifes Pengiriman Hari Ini</h2>
        </div>

        <div class="p-5">
          <div v-if="isLoading" class="text-center py-10 text-gray-400">Memuat data...</div>

          <table v-else class="w-full text-left border-collapse">
            <thead>
            <tr class="text-sm text-gray-500 border-b">
              <th class="pb-3 font-medium">ID</th>
              <th class="pb-3 font-medium">Tujuan (Sekolah)</th>
              <th class="pb-3 font-medium">Skor Gizi AI</th>
              <th class="pb-3 font-medium">Status Saat Ini</th>
              <th class="pb-3 font-medium text-right">Aksi</th>
            </tr>
            </thead>
            <tbody>
            <tr v-for="item in pengirimanList" :key="item.ID" class="border-b last:border-0">
              <td class="py-4 font-medium text-gray-900">#{{ item.ID }}</td>
              <td class="py-4 text-gray-600">{{ item.Sekolah.nama_sekolah }}</td>
              <td class="py-4">
                  <span class="px-2 py-1 bg-green-100 text-green-700 text-xs rounded-full font-bold">
                    {{ item.skor_gizi_ai }}/100
                  </span>
              </td>
              <td class="py-4">
                  <span class="px-3 py-1 rounded-full text-xs font-semibold"
                        :class="{
                          'bg-yellow-100 text-yellow-700': item.status === 'PROSES_MASAK',
                          'bg-blue-100 text-blue-700': item.status === 'DIKIRIM',
                          'bg-green-100 text-green-700': item.status === 'SELESAI'
                        }">
                    {{ item.status }}
                  </span>
              </td>
              <td class="py-4 text-right">
                <button
                    v-if="item.status === 'PROSES_MASAK'"
                    @click="tugaskanKurir(item.ID)"
                    class="px-4 py-2 bg-amber-500 text-white text-sm rounded-lg hover:bg-amber-600 transition font-medium">
                  Tugaskan Kurir 🚚
                </button>
                <span v-else class="text-sm text-gray-400 italic">Sudah Ditugaskan</span>
              </td>
            </tr>
            <tr v-if="pengirimanList.length === 0">
              <td colspan="5" class="text-center py-8 text-gray-500">Belum ada jadwal pengiriman hari ini.</td>
            </tr>
            </tbody>
          </table>
        </div>
      </div>

    </div>
  </div>
</template>