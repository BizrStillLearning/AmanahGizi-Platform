<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
const router = useRouter()
const isDark = ref(false)


const goToLogin = (role) => {
  router.push(`/login?role=${role}`)
}

const toggleTheme = () => {
  isDark.value = !isDark.value
  if (isDark.value) {
    document.documentElement.classList.add('dark')
    localStorage.setItem('theme', 'dark')
  } else {
    document.documentElement.classList.remove('dark')
    localStorage.setItem('theme', 'light')
  }
}

onMounted(() => {
  if (localStorage.theme === 'dark' || (!('theme' in localStorage) && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
    isDark.value = true
    document.documentElement.classList.add('dark')
  } else {
    document.documentElement.classList.remove('dark')
    isDark.value = false
  }
})
</script>

<template>
  <div class="min-h-screen bg-gray-50 dark:bg-[#121212] text-gray-900 dark:text-gray-200 font-sans flex flex-col transition-colors duration-300">

    <header class="flex justify-between items-center px-6 sm:px-8 py-5 bg-white dark:bg-[#121212] border-b border-gray-200 dark:border-gray-800 transition-colors duration-300 sticky top-0 z-10">
      <div class="flex items-center">
        <div class="flex items-center gap-2">
          <img
              src="../assets/img.png"
              alt="Logo"
              class="h-12 w-auto"
          />

          <img
              src="../assets/img_1.png"
              alt="AmanahGizi"
              class="h-8 w-auto"
          />
        </div>
      </div>
      <div class="flex gap-6 text-sm font-medium items-center">
        <div class="flex items-center gap-5 min-w-[200px] justify-end">

          <button
              @click="toggleTheme"
              class="text-gray-500 dark:text-gray-300 hover:text-emerald-600 dark:hover:text-emerald-400 transition-colors"
              title="Ubah Mode Tampilan"
          >
            <svg v-if="isDark" class="w-5 h-5" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="5"></circle><line x1="12" y1="1" x2="12" y2="3"></line><line x1="12" y1="21" x2="12" y2="23"></line><line x1="4.22" y1="4.22" x2="5.64" y2="5.64"></line><line x1="18.36" y1="18.36" x2="19.78" y2="19.78"></line><line x1="1" y1="12" x2="3" y2="12"></line><line x1="21" y1="12" x2="23" y2="12"></line><line x1="4.22" y1="19.78" x2="5.64" y2="18.36"></line><line x1="18.36" y1="5.64" x2="19.78" y2="4.22"></line></svg>
            <svg v-else class="w-5 h-5" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.79A9 9 0 1111.21 3 7 7 0 0021 12.79z"></path></svg>
          </button>

          <slot name="actions"></slot>
        </div>
        <button @click="router.push('/login')" class="px-5 py-2 bg-emerald-50 dark:bg-emerald-900/30 text-emerald-600 dark:text-emerald-400 border border-emerald-200 dark:border-emerald-800/50 rounded-lg hover:bg-emerald-600 hover:text-white dark:hover:bg-emerald-600 dark:hover:text-white transition-all shadow-sm">
          Login
        </button>
      </div>
    </header>

    <main class="flex-1 px-6 sm:px-8 py-16 max-w-7xl mx-auto w-full flex flex-col items-center text-center">

      <div class="mb-16">
        <div class="inline-flex items-center justify-center px-4 py-1.5 mb-6 rounded-full bg-emerald-100 dark:bg-emerald-900/30 text-emerald-700 dark:text-emerald-400 text-xs font-bold uppercase tracking-wider">
          Platform Smart Governance
        </div>
        <h1 class="text-4xl md:text-5xl font-extrabold text-gray-900 dark:text-white mb-6 tracking-tight leading-tight">
          Transparansi & Akuntabilitas <br class="hidden md:block" /> Program Makan Bergizi
        </h1>
        <p class="text-gray-600 dark:text-gray-400 max-w-2xl mx-auto text-base leading-relaxed">
          Platform terintegrasi untuk mengaudit, memantau, dan mengamankan alur distribusi Program Makan Bergizi Gratis secara real-time.
        </p>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 w-full mb-20">

        <div class="bg-white dark:bg-[#1e1e1e] border border-gray-200 dark:border-gray-800 rounded-2xl p-6 flex flex-col text-left hover:border-emerald-500/50 dark:hover:border-emerald-500/50 shadow-sm hover:shadow-md transition-all duration-300">
          <div class="w-12 h-12 bg-emerald-50 dark:bg-gray-800 rounded-xl flex items-center justify-center text-2xl mb-5 border-t-2 border-emerald-500">🏛️</div>
          <h3 class="text-lg font-bold text-gray-900 dark:text-gray-100 mb-2">Pemerintah / Auditor</h3>
          <p class="text-sm text-gray-600 dark:text-gray-500 mb-8 flex-1 leading-relaxed">Akses dashboard audit AI, peta kontrol geofencing, dan rekapitulasi laporan.</p>
          <button @click="goToLogin(1)" class="w-full py-2.5 bg-gray-50 dark:bg-emerald-900/20 text-emerald-600 dark:text-emerald-500 border border-gray-200 dark:border-emerald-800/50 rounded-xl font-semibold hover:bg-emerald-600 hover:text-white dark:hover:bg-emerald-600 dark:hover:text-white transition-colors">
            Masuk sebagai Pemerintah
          </button>
        </div>

        <div class="bg-white dark:bg-[#1e1e1e] border border-gray-200 dark:border-gray-800 rounded-2xl p-6 flex flex-col text-left hover:border-amber-500/50 dark:hover:border-amber-500/50 shadow-sm hover:shadow-md transition-all duration-300">
          <div class="w-12 h-12 bg-amber-50 dark:bg-gray-800 rounded-xl flex items-center justify-center text-2xl mb-5 border-t-2 border-amber-500">🍳</div>
          <h3 class="text-lg font-bold text-gray-900 dark:text-gray-100 mb-2">Vendor / Dapur</h3>
          <p class="text-sm text-gray-600 dark:text-gray-500 mb-8 flex-1 leading-relaxed">Kelola logistik, uji gizi masakan via AI, dan manajemen armada kurir.</p>
          <button @click="goToLogin(2)" class="w-full py-2.5 bg-gray-50 dark:bg-amber-900/20 text-amber-600 dark:text-amber-500 border border-gray-200 dark:border-amber-800/50 rounded-xl font-semibold hover:bg-amber-500 hover:text-white dark:hover:bg-amber-600 dark:hover:text-white transition-colors">
            Masuk sebagai Vendor
          </button>
        </div>

        <div class="bg-white dark:bg-[#1e1e1e] border border-gray-200 dark:border-gray-800 rounded-2xl p-6 flex flex-col text-left hover:border-blue-500/50 dark:hover:border-blue-500/50 shadow-sm hover:shadow-md transition-all duration-300">
          <div class="w-12 h-12 bg-blue-50 dark:bg-gray-800 rounded-xl flex items-center justify-center text-2xl mb-5 border-t-2 border-blue-500">🏫</div>
          <h3 class="text-lg font-bold text-gray-900 dark:text-gray-100 mb-2">Sekolah / Guru</h3>
          <p class="text-sm text-gray-600 dark:text-gray-500 mb-8 flex-1 leading-relaxed">Terima OTP distribusi, lacak kurir, dan isi form evaluasi sisa makanan.</p>
          <button @click="goToLogin(3)" class="w-full py-2.5 bg-gray-50 dark:bg-blue-900/20 text-blue-600 dark:text-blue-500 border border-gray-200 dark:border-blue-800/50 rounded-xl font-semibold hover:bg-blue-600 hover:text-white dark:hover:bg-blue-600 dark:hover:text-white transition-colors">
            Masuk sebagai Sekolah
          </button>
        </div>

        <div class="bg-white dark:bg-[#1e1e1e] border border-gray-200 dark:border-gray-800 rounded-2xl p-6 flex flex-col text-left hover:border-purple-500/50 dark:hover:border-purple-500/50 shadow-sm hover:shadow-md transition-all duration-300">
          <div class="w-12 h-12 bg-purple-50 dark:bg-gray-800 rounded-xl flex items-center justify-center text-2xl mb-5 border-t-2 border-purple-500">🚚</div>
          <h3 class="text-lg font-bold text-gray-900 dark:text-gray-100 mb-2">Kurir / Logistik</h3>
          <p class="text-sm text-gray-600 dark:text-gray-500 mb-8 flex-1 leading-relaxed">Akses tugas pengiriman, validasi geofencing, dan input OTP sekolah.</p>
          <button @click="goToLogin(4)" class="w-full py-2.5 bg-gray-50 dark:bg-purple-900/20 text-purple-600 dark:text-purple-500 border border-gray-200 dark:border-purple-800/50 rounded-xl font-semibold hover:bg-purple-600 hover:text-white dark:hover:bg-purple-600 dark:hover:text-white transition-colors">
            Masuk sebagai Kurir
          </button>
        </div>

      </div>

      <div class="grid grid-cols-1 md:grid-cols-3 gap-10 w-full max-w-5xl mb-20 border-t border-gray-200 dark:border-gray-800 pt-16">
        <div class="text-center group">
          <div class="w-14 h-14 mx-auto bg-gray-100 dark:bg-gray-800 rounded-full flex items-center justify-center mb-5 group-hover:scale-110 transition-transform duration-300 shadow-sm">📊</div>
          <h4 class="text-md font-bold text-gray-900 dark:text-gray-200 mb-2">AI Nutrition Audit</h4>
          <p class="text-sm text-gray-500 dark:text-gray-500">Analisis sampel masakan melalui Computer Vision API untuk standar gizi minimum.</p>
        </div>
        <div class="text-center group">
          <div class="w-14 h-14 mx-auto bg-gray-100 dark:bg-gray-800 rounded-full flex items-center justify-center mb-5 group-hover:scale-110 transition-transform duration-300 shadow-sm">📍</div>
          <h4 class="text-md font-bold text-gray-900 dark:text-gray-200 mb-2">Geofencing Real-time</h4>
          <p class="text-sm text-gray-500 dark:text-gray-500">Validasi otomatis jarak spasial kurir dengan radius maksimal 50 meter dari titik sekolah.</p>
        </div>
        <div class="text-center group">
          <div class="w-14 h-14 mx-auto bg-gray-100 dark:bg-gray-800 rounded-full flex items-center justify-center mb-5 group-hover:scale-110 transition-transform duration-300 shadow-sm">💰</div>
          <h4 class="text-md font-bold text-gray-900 dark:text-gray-200 mb-2">Budget Integrity</h4>
          <p class="text-sm text-gray-500 dark:text-gray-500">Sistem deteksi markup harga logistik dari petani lokal secara terpusat.</p>
        </div>
      </div>

      <div class="bg-white dark:bg-[#1e1e1e] w-full rounded-2xl border border-gray-200 dark:border-gray-800 py-10 px-10 flex flex-wrap justify-around items-center text-center gap-8 shadow-sm">
        <div>
          <p class="text-4xl font-extrabold text-emerald-600 dark:text-emerald-500 mb-1">2,450</p>
          <p class="text-sm text-gray-500 dark:text-gray-400 font-medium uppercase tracking-wide">Sekolah Terdaftar</p>
        </div>
        <div>
          <p class="text-4xl font-extrabold text-amber-500 mb-1">125K+</p>
          <p class="text-sm text-gray-500 dark:text-gray-400 font-medium uppercase tracking-wide">Porsi Harian</p>
        </div>
        <div>
          <p class="text-4xl font-extrabold text-blue-600 dark:text-blue-500 mb-1">98%</p>
          <p class="text-sm text-gray-500 dark:text-gray-400 font-medium uppercase tracking-wide">Target Gizi</p>
        </div>
        <div>
          <p class="text-4xl font-extrabold text-purple-600 dark:text-purple-500 mb-1">24/7</p>
          <p class="text-sm text-gray-500 dark:text-gray-400 font-medium uppercase tracking-wide">Monitoring</p>
        </div>
      </div>
    </main>

    <footer class="text-center py-8 border-t border-gray-200 dark:border-gray-800 mt-auto bg-white dark:bg-[#121212] transition-colors duration-300">
      <p class="text-sm text-gray-500 dark:text-gray-600 font-medium">© 2026 AmanahGizi. Platform Smart Governance untuk Program Makan Bergizi Gratis.</p>
    </footer>
  </div>
</template>


