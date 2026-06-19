<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'

const router = useRouter()

const countdown = ref('01:45:30')
const isDragging = ref(false)
const isAnalyzing = ref(false)
const aiResult = ref(null)

const isCameraOpen = ref(false)
const videoRef = ref(null)
const canvasRef = ref(null)

const openCamera = async () => {
  isCameraOpen.value = true
  try {
    const stream = await navigator.mediaDevices.getUserMedia({ video: true })
    videoRef.value.srcObject = stream
  } catch (err) {
    alert('Akses kamera ditolak atau tidak tersedia.')
    isCameraOpen.value = false
  }
}

const takePhoto = () => {
  const context = canvasRef.value.getContext('2d')
  canvasRef.value.width = videoRef.value.videoWidth
  canvasRef.value.height = videoRef.value.videoHeight
  context.drawImage(videoRef.value, 0, 0)

  const tracks = videoRef.value.srcObject.getTracks()
  tracks.forEach(track => track.stop())
  isCameraOpen.value = false

  processFile(canvasRef.value.toDataURL('image/png'))
}

const processFile = (file) => {
  if (!file) return

  isAnalyzing.value = true
  aiResult.value = null

  setTimeout(() => {
    const mockScore = 82

    aiResult.value = {
      score: mockScore,
      karbohidrat: 145,
      protein: 32,
      serat: 48
    }
    isAnalyzing.value = false
  }, 3000)
}

const handleFileInput = (event) => {
  const file = event.target.files[0]
  processFile(file)
}

const handleDrop = (event) => {
  isDragging.value = false
  const file = event.dataTransfer.files[0]
  processFile(file)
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
          <button class="hover:text-white transition">Dashboard Dapur</button>
          <button class="text-white border-b-2 border-white pb-1">Uji Gizi AI</button>
          <button class="hover:text-white transition">Logistik Lokal</button>
          <button class="hover:text-white transition">Manajemen Armada</button>
        </div>
      </div>
      <div class="flex items-center gap-6 text-white">
        <div class="flex items-center gap-2 bg-blue-800 px-3 py-1 rounded text-sm font-mono">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"></path></svg>
          {{ countdown }}
        </div>
        <div class="flex items-center gap-4">
          <span class="text-sm">Dapur Barokah</span>
          <button @click="router.push('/login')" class="p-1 hover:text-red-300 transition">
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"></path></svg>
          </button>
        </div>
      </div>
    </nav>

    <main class="p-8 max-w-4xl mx-auto">
      <div class="bg-[#2a2a2a] rounded-xl border border-gray-700 shadow-xl overflow-hidden p-8">

        <h2 class="text-lg font-semibold text-gray-100 tracking-wide uppercase mb-6">UJI GIZI AI - SAMPEL MASAKAN HARI INI</h2>

        <div
            class="border-2 border-dashed rounded-xl p-10 flex flex-col items-center justify-center transition-colors relative"
            :class="isDragging ? 'border-emerald-500 bg-emerald-900/20' : 'border-gray-600 hover:border-gray-500 bg-[#1e1e1e]'"
            @dragover.prevent="isDragging = true"
            @dragleave.prevent="isDragging = false"
            @drop.prevent="handleDrop"
        >
          <input
              type="file"
              accept="image/*"
              class="absolute inset-0 w-full h-full opacity-0 cursor-pointer"
              @change="handleFileInput"
          />
          <svg class="w-12 h-12 text-gray-500 mb-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-8l-4-4m0 0L8 8m4-4v12"></path></svg>
          <p class="text-gray-400 font-medium text-center">
            Ambil foto sampel atau unggah gambar masakan<br>
            <span class="text-xs text-gray-500 mt-1 block">Format: JPG, PNG • Max: 5MB</span>
          </p>
        </div>

        <div v-if="isAnalyzing" class="mt-8 flex flex-col items-center justify-center text-emerald-400">
          <svg class="animate-spin h-8 w-8 mb-3" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24"><circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle><path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path></svg>
          <p class="text-sm font-medium animate-pulse">Audit diproses via Google Gemini Vision API... estimasi 2-5 detik</p>
        </div>

        <div v-if="aiResult && !isAnalyzing" class="mt-8 border-t border-gray-700 pt-8">
          <div class="flex items-center gap-8">

            <div class="relative w-24 h-24 flex items-center justify-center rounded-full border-4"
                 :class="aiResult.score >= 75 ? 'border-emerald-500 text-emerald-400' : 'border-red-500 text-red-400'">
              <span class="text-3xl font-bold">{{ aiResult.score }}</span>
              <span class="absolute -bottom-6 text-xs font-semibold text-gray-400">SKOR AI</span>
            </div>

            <div class="flex-1 space-y-3">
              <div class="flex items-center justify-between text-sm">
                <span class="text-gray-400">Karbohidrat</span>
                <div class="flex-1 mx-4 h-2 bg-gray-700 rounded-full overflow-hidden">
                  <div class="h-full bg-blue-400" :style="{ width: '60%' }"></div>
                </div>
                <span class="text-gray-200 font-medium">{{ aiResult.karbohidrat }}g</span>
              </div>
              <div class="flex items-center justify-between text-sm">
                <span class="text-gray-400">Protein</span>
                <div class="flex-1 mx-4 h-2 bg-gray-700 rounded-full overflow-hidden">
                  <div class="h-full bg-amber-400" :style="{ width: '40%' }"></div>
                </div>
                <span class="text-gray-200 font-medium">{{ aiResult.protein }}g</span>
              </div>
              <div class="flex items-center justify-between text-sm">
                <span class="text-gray-400">Serat</span>
                <div class="flex-1 mx-4 h-2 bg-gray-700 rounded-full overflow-hidden">
                  <div class="h-full bg-emerald-400" :style="{ width: '30%' }"></div>
                </div>
                <span class="text-gray-200 font-medium">{{ aiResult.serat }}g</span>
              </div>
            </div>
          </div>

          <div class="mt-8 p-4 rounded-lg flex items-center justify-between border"
               :class="aiResult.score >= 75 ? 'bg-emerald-900/20 border-emerald-800/50' : 'bg-red-900/20 border-red-800/50'">
            <div class="flex items-center gap-3">
              <span class="p-1.5 rounded-full" :class="aiResult.score >= 75 ? 'bg-emerald-500 text-white' : 'bg-red-500 text-white'">
                <svg v-if="aiResult.score >= 75" class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"></path></svg>
                <svg v-else class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"></path></svg>
              </span>
              <p class="text-sm text-gray-300">
                Syarat Nilai AI > 75. Status Pengiriman:
                <strong :class="aiResult.score >= 75 ? 'text-emerald-400' : 'text-red-400'">
                  {{ aiResult.score >= 75 ? 'SIAP KIRIM' : 'DITOLAK GIZI' }}
                </strong>
              </p>
            </div>
            <button
                v-if="aiResult.score >= 75"
                class="px-4 py-2 bg-emerald-600 hover:bg-emerald-500 text-white text-sm font-medium rounded transition-colors"
            >
              Buka Akses Pengiriman
            </button>
            <button
                v-else
                class="px-4 py-2 bg-gray-700 hover:bg-gray-600 text-white text-sm font-medium rounded transition-colors"
            >
              Ubah Lauk / Porsi
            </button>

            <button @click="openCamera" type="button" class="mt-4 px-4 py-2 bg-emerald-600 hover:bg-emerald-500 text-white text-sm font-medium rounded-lg transition-colors z-10 relative">
              Buka Kamera Laptop/Tablet
            </button>

            <div v-if="isCameraOpen" class="fixed inset-0 bg-black/80 z-50 flex flex-col items-center justify-center p-6">
              <div class="bg-[#1e1e1e] p-4 rounded-xl border border-gray-600 max-w-2xl w-full">
                <video ref="videoRef" autoplay playsinline class="w-full rounded-lg bg-black object-cover transform scale-x-[-1]"></video>
                <canvas ref="canvasRef" class="hidden"></canvas>
                <div class="flex justify-between mt-4">
                  <button @click="isCameraOpen = false" class="px-4 py-2 bg-gray-700 text-white rounded">Batal</button>
                  <button @click="takePhoto" class="px-6 py-2 bg-emerald-500 text-white font-bold rounded shadow-[0_0_15px_rgba(16,185,129,0.5)]">
                    📸 Jepret Sampel Makanan
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>

      </div>
    </main>
  </div>
</template>

