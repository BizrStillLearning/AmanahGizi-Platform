<script setup>
import { reactive, ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '../../components/layout/DashboardLayout.vue'
import api from '../../utils/api'
import Swal from 'sweetalert2'

const router = useRouter()

const form = reactive({ sekolah_id: '', kurir_id: '' })
const errors = reactive({ sekolah_id: '', kurir_id: '' })

const armadaAktif = ref([])
const isLoading = ref(true)

const fetchArmadaAPI = async () => {
  isLoading.value = true
  try {
    const response = await api.get('/pengiriman')
    armadaAktif.value = response.data.data.filter(item => item.status === 'DIKIRIM')
  } catch (error) {
    console.error("Gagal menarik data armada:", error)
  } finally {
    isLoading.value = false
  }
}

const submitPenugasan = async () => {
  errors.sekolah_id = ''
  errors.kurir_id = ''
  let valid = true

  if (!form.sekolah_id) { errors.sekolah_id = 'Sekolah tujuan harus dipilih.'; valid = false; }
  if (!form.kurir_id) { errors.kurir_id = 'Kurir armada harus dipilih.'; valid = false; }

  if (!valid) return

  try {
    await api.post('/pengiriman', {
      sekolah_id: parseInt(form.sekolah_id),
      kurir_id: parseInt(form.kurir_id)
    })

    Swal.fire({
      title: 'Penugasan Dibuat!',
      text: 'Manifes baru dengan status PROSES_MASAK berhasil ditambahkan.',
      icon: 'success',
      confirmButtonColor: '#059669'
    })

    form.sekolah_id = ''
    form.kurir_id = ''

    fetchArmadaAPI()

  } catch (error) {
    Swal.fire('Gagal', 'Terjadi kesalahan saat memproses penugasan armada.', 'error')
  }
}

const handleLogout = () => {
  localStorage.clear()
  router.push('/login')
}

onMounted(() => {
  fetchArmadaAPI()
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

    <div class="max-w-4xl mx-auto space-y-6">

      <div class="bg-white dark:bg-amanah-card rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm overflow-hidden p-6 transition-colors">
        <h2 class="text-lg font-semibold text-gray-800 dark:text-gray-100 tracking-wide uppercase mb-6 border-b border-gray-100 dark:border-gray-700 pb-4">Penugasan Kurir - Sekolah Tujuan</h2>

        <form @submit.prevent="submitPenugasan" class="space-y-5">
          <div>
            <label class="block text-sm font-medium text-gray-600 dark:text-gray-400 mb-1">Pilih Sekolah Tujuan (Manual Override)</label>
            <select v-model="form.sekolah"
                    class="w-full bg-gray-50 dark:bg-[#1e1e1e] border rounded px-4 py-2 text-gray-800 dark:text-gray-200 focus:outline-none focus:border-emerald-500 appearance-none transition-colors"
                    :class="errors.sekolah ? 'border-red-500' : 'border-gray-300 dark:border-gray-600'">
              <option value="" disabled>Pilih Sekolah</option>
              <option value="SDN Ketabang 1 Surabaya">SDN Ketabang 1 Surabaya</option>
              <option value="SDN 02 Rungkut">SDN 02 Rungkut</option>
            </select>
            <span v-if="errors.sekolah" class="text-red-500 text-xs mt-1">{{ errors.sekolah }}</span>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-600 dark:text-gray-400 mb-1">Pilih Kurir Armada</label>
            <select v-model="form.kurir"
                    class="w-full bg-gray-50 dark:bg-[#1e1e1e] border rounded px-4 py-2 text-gray-800 dark:text-gray-200 focus:outline-none focus:border-emerald-500 appearance-none transition-colors"
                    :class="errors.kurir ? 'border-red-500' : 'border-gray-300 dark:border-gray-600'">
              <option value="" disabled>Pilih Kurir</option>
              <option value="kurir">Kurir Sistem (Default)</option>
              <option value="Siti Maryam">Siti Maryam</option>
            </select>
          </div>

          <div class="flex justify-end pt-4">
            <button type="submit" class="px-6 py-2 bg-emerald-600 hover:bg-emerald-500 text-white font-bold rounded-lg transition-colors shadow-sm">
              + Simpan Penugasan
            </button>
          </div>
        </form>
      </div>

      <div class="bg-white dark:bg-amanah-card rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm overflow-hidden p-6 transition-colors">
        <h2 class="text-sm font-semibold text-gray-500 dark:text-gray-400 tracking-wide uppercase mb-4">Armada Aktif Hari Ini (Real-Time API)</h2>

        <div v-if="isLoading" class="text-center py-4 text-gray-400 animate-pulse">Menarik data dari satelit...</div>

        <div v-else-if="armadaAktif.length === 0" class="text-center py-4 text-gray-500 italic">
          Belum ada kurir yang sedang dalam perjalanan.
        </div>

        <div v-else class="space-y-3">
          <div v-for="tugas in armadaAktif" :key="tugas.ID" class="flex justify-between items-center bg-gray-50 dark:bg-[#1e1e1e] p-4 rounded-lg border border-gray-200 dark:border-gray-700">
            <div>
              <p class="font-bold text-gray-800 dark:text-gray-200">Armada ID: #{{ tugas.KurirID }} ({{ tugas.Kurir?.username || 'Kurir Utama' }})</p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-1">Tujuan: {{ tugas.Sekolah?.nama_sekolah }}</p>
            </div>
            <span class="px-3 py-1 bg-blue-100 text-blue-700 dark:bg-blue-900/40 dark:text-blue-400 border border-blue-200 dark:border-blue-800 rounded-full text-xs font-bold uppercase tracking-wider">
              Di Jalan
            </span>
          </div>
        </div>
      </div>

    </div>
  </DashboardLayout>
</template>
