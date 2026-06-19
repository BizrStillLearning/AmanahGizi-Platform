<script setup>
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
const router = useRouter()

const form = reactive({ rating: 0, sisa: '' })
const errors = reactive({ rating: '', sisa: '' })

const submitEvaluasi = () => {
  errors.rating = ''
  errors.sisa = ''
  let valid = true

  if (form.rating === 0) { errors.rating = 'Beri rating minimal 1 bintang.'; valid = false; }
  if (!form.sisa) { errors.sisa = 'Pilih estimasi sisa makanan.'; valid = false; }

  if (valid) {
    alert('Evaluasi berhasil dikirim!')
    form.rating = 0; form.sisa = '';
  }
}
</script>

<template>
  <div class="min-h-screen bg-gray-50 flex flex-col max-w-[420px] mx-auto shadow-2xl relative font-sans">

    <header class="bg-white border-b border-gray-200 px-5 py-4 flex justify-between items-center sticky top-0 z-10">
      <h1 class="text-lg font-bold text-gray-800 tracking-tight">SDN 1 Surabaya</h1>
    </header>

    <main class="flex-1 p-5 overflow-y-auto pb-24">
      <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
        <div class="bg-emerald-50 px-5 py-3 border-b border-emerald-100">
          <span class="text-xs font-bold text-emerald-800 uppercase tracking-wider">Form Evaluasi Konsumsi</span>
        </div>

        <div class="p-5 space-y-6">
          <p class="text-sm text-gray-500">Silakan isi ulasan kepuasan dan estimasi sisa makanan pasca-konsumsi anak-anak.</p>

          <form @submit.prevent="submitEvaluasi" class="space-y-6">
            <div>
              <label class="block text-sm font-bold text-gray-700 mb-2">Tingkat Kepuasan Rasa</label>
              <div class="flex gap-2">
                <button type="button" v-for="star in 5" :key="star" @click="form.rating = star" class="focus:outline-none">
                  <svg class="w-10 h-10 transition-colors" :class="star <= form.rating ? 'text-amber-400' : 'text-gray-200'" fill="currentColor" viewBox="0 0 20 20">
                    <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z"></path>
                  </svg>
                </button>
              </div>
              <span v-if="errors.rating" class="text-red-500 text-xs mt-1">{{ errors.rating }}</span>
            </div>

            <div>
              <label class="block text-sm font-bold text-gray-700 mb-2">Persentase Sisa Makanan</label>
              <select v-model="form.sisa"
                      class="w-full bg-gray-50 border rounded-lg px-4 py-3 text-gray-800 focus:outline-none focus:ring-2 focus:ring-emerald-500 appearance-none"
                      :class="errors.sisa ? 'border-red-500' : 'border-gray-200'">
                <option value="" disabled>Pilih estimasi persentase sisa</option>
                <option value="0-5%">0% - 5% (Sangat Sedikit)</option>
                <option value="5-15%">5% - 15% (Wajar)</option>
                <option value=">15%">> 15% (Banyak Sisa)</option>
              </select>
              <span v-if="errors.sisa" class="text-red-500 text-xs mt-1">{{ errors.sisa }}</span>
            </div>

            <button type="submit" class="w-full bg-emerald-600 text-white font-bold py-3.5 rounded-xl shadow-lg hover:bg-emerald-700 transition-all">
              Kirim Evaluasi
            </button>
          </form>
        </div>
      </div>
    </main>

    <nav class="bg-white border-t border-gray-200 fixed bottom-0 w-full max-w-[420px] flex justify-around items-center pb-safe pt-2 px-2 z-20">
      <button @click="router.push('/sekolah')" class="flex flex-col items-center p-2 text-gray-400 w-full">
        <svg class="w-6 h-6 mb-1" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6"></path></svg>
        <span class="text-[10px] font-medium">Dashboard</span>
      </button>
      <button class="flex flex-col items-center p-2 text-emerald-600 w-full">
        <svg class="w-6 h-6 mb-1" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z"></path></svg>
        <span class="text-[10px] font-bold">Evaluasi</span>
      </button>
    </nav>
  </div>
</template>


<style scoped>
.pb-safe {
  padding-bottom: env(safe-area-inset-bottom, 16px);
}
</style>