import { createRouter, createWebHistory } from 'vue-router'
import Swal from 'sweetalert2'

const routes = [
    {
        path: '/',
        name: 'Landing',
        component: () => import('../views/LandingView.vue')
    },
    {
        path: '/login',
        name: 'Login',
        component: () => import('../views/LoginView.vue')
    },

    // Admin/ Auditor/ Pemerintah
    { path: '/auditor', redirect: '/auditor/dashboard' },
    {
        path: '/auditor',
        component: () => import('../views/Auditor/AuditorRoot.vue'),
        meta: { requiresAuth: true, role: 1 },
        children: [
            {
                path: 'dashboard',
                name: 'AuditorDashboard',
                component: () => import('../views/Auditor/AuditorView.vue')
            },
            {
                path: 'peta',
                name: 'AuditorPeta',
                component: () => import('../views/Auditor/PetaKontrolView.vue')
            },
            {
                path: 'audit',
                name: 'AuditorAudit',
                component: () => import('../views/Auditor/AuditKeuanganView.vue')
            },
            {
                path: 'rekap',
                name: 'AuditorRekap',
                component: () => import('../views/Auditor/AuditorRekapView.vue')
            }
        ]
    },

    // Vendor / Dapur
    { path: '/vendor', redirect: '/vendor/dashboard' },
    {
        path: '/vendor/dashboard',
        name: 'VendorDashboard',
        component: () => import('../views/Vendor/VendorView.vue'),
        meta: { requiresAuth: true, role: 2 }
    },
    {
        path: '/vendor/uji-gizi',
        name: 'VendorUjiGizi',
        component: () => import('../views/Vendor/VendorUjiGiziView.vue'),
        meta: { requiresAuth: true, role: 2 }
    },
    {
        path: '/vendor/logistik',
        name: 'VendorLogistik',
        component: () => import('../views/Vendor/VendorLogistikView.vue'),
        meta: { requiresAuth: true, role: 2 }
    },
    {
        path: '/vendor/armada',
        name: 'VendorArmada',
        component: () => import('../views/Vendor/VendorArmadaView.vue'),
        meta: { requiresAuth: true, role: 2 }
    },

    // Sekolah
    { path: '/sekolah', redirect: '/sekolah/dashboard' },
    {
        path: '/sekolah',
        component: () => import('../views/Sekolah/SekolahRoot.vue'),
        meta: { requiresAuth: true, role: 3 },
        children: [
            {
                path: 'dashboard',
                name: 'SekolahDashboard',
                component: () => import('../views/Sekolah/SekolahView.vue')
            },
            {
                path: 'lacak',
                name: 'SekolahLacak',
                component: () => import('../views/Sekolah/SekolahLacakView.vue')
            },
            {
                path: 'evaluasi',
                name: 'SekolahEvaluasi',
                component: () => import('../views/Sekolah/SekolahEvaluasiView.vue')
            }
        ]
    },

    { path: '/kurir', redirect: '/kurir/dashboard' },
    {
        path: '/kurir/dashboard',
        name: 'KurirDashboard',
        component: () => import('../views/Kurir/KurirView.vue'),
        meta: { requiresAuth: true, role: 4 }
    },
    {
        path: '/kurir/riwayat',
        name: 'KurirRiwayat',
        component: () => import('../views/Kurir/KurirRiwayatView.vue'),
        meta: { requiresAuth: true, role: 4 }
    }
]

const router = createRouter({
    history: createWebHistory(),
    routes
})

router.beforeEach((to, from, next) => {
    const isAuthenticated = !!localStorage.getItem('token')
    const userRole = parseInt(localStorage.getItem('role'))

    if (to.meta.requiresAuth && !isAuthenticated) {
        Swal.fire({
            icon: 'warning',
            title: 'Akses Ditolak',
            text: 'Silakan login terlebih dahulu.',
            timer: 2000,
            showConfirmButton: false
        })
        next('/login')
        return
    }

    if (to.meta.requiresAuth && to.meta.role && to.meta.role !== userRole) {
        Swal.fire({
            icon: 'error',
            title: 'Akses Ilegal',
            text: 'Anda tidak memiliki otoritas untuk melihat halaman ini.'
        })
        next(false)
        return
    }

    next()
})

export default router