<script setup>
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
const router = useRouter()

const form = reactive({ sekolah: '', kurir: '' })
const errors = reactive({ sekolah: '', kurir: '' })

const armadaAktif = ref([
  { kurir: 'Rudi Hartono', sekolah: 'SDN 1 Surabaya' },
  { kurir: 'Siti Maryam', sekolah: 'SDN 02 Rungkut' }
])

const submitPenugasan = () => {
  errors.sekolah = ''
  errors.kurir = ''
  let valid = true

  if (!form.sekolah) { errors.sekolah = 'Sekolah tujuan harus dipilih.'; valid = false; }
  if (!form.kurir) { errors.kurir = 'Kurir armada harus dipilih.'; valid = false; }

  if (!valid) return

  armadaAktif.value.unshift({ ...form })
  form.sekolah = ''
  form.kurir = ''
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
          <button @click="router.push('/vendor')" class="hover:text-white transition">Dashboard Dapur</button>
          <button @click="router.push('/vendor/uji-gizi')" class="hover:text-white transition">Uji Gizi AI</button>
          <button @click="router.push('/vendor/logistik')" class="hover:text-white transition">Logistik Lokal</button>
          <button class="text-white border-b-2 border-white pb-1">Manajemen Armada</button>
        </div>
      </div>
      <div class="flex items-center gap-4 text-white">
        <span class="text-sm">Dapur Barokah</span>
        <button @click="router.push('/login')" class="p-1 hover:text-red-300 transition">
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"></path></svg>
        </button>
      </div>
    </nav>

    <main class="p-8 max-w-4xl mx-auto space-y-6">

      <div class="bg-[#2a2a2a] rounded-xl border border-gray-700 shadow-xl overflow-hidden p-6">
        <h2 class="text-lg font-semibold text-gray-100 tracking-wide uppercase mb-6 border-b border-gray-700 pb-4">Penugasan Kurir - Sekolah Tujuan</h2>

        <form @submit.prevent="submitPenugasan" class="space-y-5">
          <div>
            <label class="block text-sm font-medium text-gray-400 mb-1">Pilih Sekolah Tujuan</label>
            <select v-model="form.sekolah"
                    class="w-full bg-[#1e1e1e] border rounded px-4 py-2 text-gray-200 focus:outline-none focus:border-emerald-500 appearance-none"
                    :class="errors.sekolah ? 'border-red-500' : 'border-gray-600'">
              <option value="" disabled>Pilih Sekolah</option>
              <option value="SDN 1 Surabaya">SDN 1 Surabaya</option>
              <option value="SDN 02 Rungkut">SDN 02 Rungkut</option>
            </select>
            <span v-if="errors.sekolah" class="text-red-500 text-xs mt-1">{{ errors.sekolah }}</span>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-400 mb-1">Pilih Kurir Armada</label>
            <select v-model="form.kurir"
                    class="w-full bg-[#1e1e1e] border rounded px-4 py-2 text-gray-200 focus:outline-none focus:border-emerald-500 appearance-none"
                    :class="errors.kurir ? 'border-red-500' : 'border-gray-600'">
              <option value="" disabled>Pilih Kurir</option>
              <option value="Rudi Hartono">Rudi Hartono</option>
              <option value="Siti Maryam">Siti Maryam</option>
            </select>
            <span v-if="errors.kurir" class="text-red-500 text-xs mt-1">{{ errors.kurir }}</span>
          </div>

          <div class="flex justify-end pt-4">
            <button type="submit" class="px-6 py-2 bg-emerald-600 hover:bg-emerald-500 text-white font-medium rounded transition-colors">
              + Simpan Penugasan
            </button>
          </div>
        </form>
      </div>

      <div class="bg-[#2a2a2a] rounded-xl border border-gray-700 shadow-xl overflow-hidden p-6">
        <h2 class="text-sm font-semibold text-gray-400 tracking-wide uppercase mb-4">Armada Aktif Hari Ini</h2>
        <div class="space-y-3">
          <div v-for="(tugas, idx) in armadaAktif" :key="idx" class="flex justify-between items-center bg-[#1e1e1e] p-4 rounded border border-gray-700">
            <div>
              <p class="font-medium text-gray-200">{{ tugas.kurir }}</p>
              <p class="text-xs text-gray-500">Tujuan: {{ tugas.sekolah }}</p>
            </div>
            <span class="px-3 py-1 bg-emerald-900/40 text-emerald-400 border border-emerald-800 rounded-full text-xs font-bold">
              Di Jalan
            </span>
          </div>
        </div>
      </div>

    </main>
  </div>
</template>

