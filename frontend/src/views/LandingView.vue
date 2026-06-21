<script setup>
import { useRouter } from 'vue-router'
const router = useRouter()

const goToLogin = (role) => {
  router.push(`/login?role=${role}`)
}
</script>

<template>
  <div class="min-h-screen bg-[#121212] text-gray-200 font-sans flex flex-col">

    <header class="flex justify-between items-center px-8 py-5 border-b border-gray-800">
      <div class="flex items-center gap-3">
        <div class="w-8 h-8 bg-emerald-600 rounded flex items-center justify-center text-white font-bold">AG</div>
        <span class="text-xl font-bold text-gray-100">AmanahGizi</span>
      </div>
      <div class="flex gap-6 text-sm font-medium">
        <button class="text-gray-400 hover:text-white transition">Register</button>
        <button @click="router.push('/login')" class="text-emerald-500 hover:text-emerald-400 transition">Login</button>
      </div>
    </header>

    <main class="flex-1 px-8 py-16 max-w-7xl mx-auto w-full flex flex-col items-center text-center">
      <h1 class="text-4xl md:text-5xl font-bold text-white mb-6 tracking-tight">
        Transparansi & Akuntabilitas Program Makan Bergizi
      </h1>
      <p class="text-gray-400 max-w-2xl text-base mb-16">
        Platform terintegrasi untuk mengaudit, memantau, dan mengamankan alur distribusi Program Makan Bergizi Gratis secara real-time.
      </p>

      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 w-full mb-20">

        <div class="bg-[#1e1e1e] border border-gray-800 rounded-2xl p-6 flex flex-col text-left hover:border-emerald-500/50 transition">
          <div class="w-12 h-12 bg-gray-800 rounded-lg flex items-center justify-center text-2xl mb-4 border-t-2 border-emerald-500">🏛️</div>
          <h3 class="text-lg font-bold text-gray-100 mb-2">Pemerintah / Auditor</h3>
          <p class="text-sm text-gray-500 mb-6 flex-1">Akses dashboard audit AI, peta kontrol geofencing, dan rekapitulasi laporan.</p>
          <button @click="goToLogin(1)" class="w-full py-2.5 bg-emerald-900/30 text-emerald-500 border border-emerald-800/50 rounded-lg font-medium hover:bg-emerald-600 hover:text-white transition">
            Masuk sebagai Pemerintah
          </button>
        </div>

        <div class="bg-[#1e1e1e] border border-gray-800 rounded-2xl p-6 flex flex-col text-left hover:border-amber-500/50 transition">
          <div class="w-12 h-12 bg-gray-800 rounded-lg flex items-center justify-center text-2xl mb-4 border-t-2 border-amber-500">🍳</div>
          <h3 class="text-lg font-bold text-gray-100 mb-2">Vendor / Dapur</h3>
          <p class="text-sm text-gray-500 mb-6 flex-1">Kelola logistik, uji gizi masakan via AI, dan manajemen armada kurir.</p>
          <button @click="goToLogin(2)" class="w-full py-2.5 bg-amber-900/30 text-amber-500 border border-amber-800/50 rounded-lg font-medium hover:bg-amber-600 hover:text-white transition">
            Masuk sebagai Vendor
          </button>
        </div>

        <div class="bg-[#1e1e1e] border border-gray-800 rounded-2xl p-6 flex flex-col text-left hover:border-blue-500/50 transition">
          <div class="w-12 h-12 bg-gray-800 rounded-lg flex items-center justify-center text-2xl mb-4 border-t-2 border-blue-500">🏫</div>
          <h3 class="text-lg font-bold text-gray-100 mb-2">Sekolah / Guru</h3>
          <p class="text-sm text-gray-500 mb-6 flex-1">Terima OTP distribusi, lacak kurir, dan isi form evaluasi sisa makanan.</p>
          <button @click="goToLogin(3)" class="w-full py-2.5 bg-blue-900/30 text-blue-500 border border-blue-800/50 rounded-lg font-medium hover:bg-blue-600 hover:text-white transition">
            Masuk sebagai Sekolah
          </button>
        </div>

        <div class="bg-[#1e1e1e] border border-gray-800 rounded-2xl p-6 flex flex-col text-left hover:border-purple-500/50 transition">
          <div class="w-12 h-12 bg-gray-800 rounded-lg flex items-center justify-center text-2xl mb-4 border-t-2 border-purple-500">🚚</div>
          <h3 class="text-lg font-bold text-gray-100 mb-2">Kurir / Logistik</h3>
          <p class="text-sm text-gray-500 mb-6 flex-1">Akses tugas pengiriman, validasi geofencing, dan input OTP sekolah.</p>
          <button @click="goToLogin(4)" class="w-full py-2.5 bg-purple-900/30 text-purple-500 border border-purple-800/50 rounded-lg font-medium hover:bg-purple-600 hover:text-white transition">
            Masuk sebagai Kurir
          </button>
        </div>

      </div>

      <div class="grid grid-cols-1 md:grid-cols-3 gap-10 w-full max-w-5xl mb-20 border-t border-gray-800 pt-16">
        <div class="text-center">
          <div class="w-12 h-12 mx-auto bg-gray-800 rounded-full flex items-center justify-center mb-4">📊</div>
          <h4 class="text-md font-bold text-gray-200 mb-2">AI Nutrition Audit</h4>
          <p class="text-xs text-gray-500">Analisis sampel masakan melalui Computer Vision API untuk standar gizi minimum.</p>
        </div>
        <div class="text-center">
          <div class="w-12 h-12 mx-auto bg-gray-800 rounded-full flex items-center justify-center mb-4">📍</div>
          <h4 class="text-md font-bold text-gray-200 mb-2">Geofencing Real-time</h4>
          <p class="text-xs text-gray-500">Validasi otomatis jarak spasial kurir dengan radius maksimal 50 meter dari titik sekolah.</p>
        </div>
        <div class="text-center">
          <div class="w-12 h-12 mx-auto bg-gray-800 rounded-full flex items-center justify-center mb-4">💰</div>
          <h4 class="text-md font-bold text-gray-200 mb-2">Budget Integrity</h4>
          <p class="text-xs text-gray-500">Sistem deteksi markup harga logistik dari petani lokal secara terpusat.</p>
        </div>
      </div>

      <div class="bg-[#1e1e1e] w-full rounded-2xl border border-gray-800 py-8 px-10 flex flex-wrap justify-between items-center text-center gap-6">
        <div>
          <p class="text-3xl font-bold text-emerald-500">2,450</p>
          <p class="text-xs text-gray-500 font-medium">Sekolah Terdaftar</p>
        </div>
        <div>
          <p class="text-3xl font-bold text-amber-500">125K+</p>
          <p class="text-xs text-gray-500 font-medium">Porsi Harian</p>
        </div>
        <div>
          <p class="text-3xl font-bold text-blue-500">98%</p>
          <p class="text-xs text-gray-500 font-medium">Target Gizi</p>
        </div>
        <div>
          <p class="text-3xl font-bold text-purple-500">24/7</p>
          <p class="text-xs text-gray-500 font-medium">Monitoring</p>
        </div>
      </div>
    </main>

    <footer class="text-center py-6 border-t border-gray-800 mt-auto">
      <p class="text-xs text-gray-600">© 2026 AmanahGizi. Platform Smart Governance untuk Program Makan Bergizi Gratis.</p>
    </footer>
  </div>
</template>

