import { createRouter, createWebHistory } from 'vue-router'

const routes = [
    // {
    //     path: '/',
    //     redirect: '/login'
    // },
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
    {
        path: '/auditor',
        name: 'AuditorDashboard',
        component: () => import('../views/Auditor/AuditorView.vue')
    },
    {
        path: '/auditor/peta',
        name: 'AuditorPeta',
        component: () => import('../views/Auditor/PetaKontrolView.vue')
    },
    {
        path: '/auditor/audit',
        name: 'AuditorAudit',
        component: () => import('../views/Auditor/AuditKeuanganView.vue')
    },
    {
        path: '/auditor/rekap',
        name: 'AuditorRekap',
        component: () => import('../views/Auditor/AuditorRekapView.vue')
    },
    {
        path: '/vendor',
        name: 'VendorDashboard',
        component: () => import('../views/Vendor/VendorView.vue')
    },
    {
        path: '/vendor/uji-gizi',
        name: 'VendorUjiGizi',
        component: () => import('../views/Vendor/VendorUjiGiziView.vue')
    },
    {
        path: '/vendor/logistik',
        name: 'VendorLogistik',
        component: () => import('../views/Vendor/VendorLogistikView.vue')
    },
    {
        path: '/vendor/armada',
        name: 'VendorArmada',
        component: () => import('../views/Vendor/VendorArmadaView.vue')
    },
    {
        path: '/sekolah',
        name: 'SekolahDashboard',
        component: () => import('../views/Sekolah/SekolahView.vue')
    },
    {
        path: '/sekolah/lacak',
        name: 'SekolahLacak',
        component: () => import('../views/Sekolah/SekolahLacakView.vue')
    },
    {
        path: '/sekolah/evaluasi',
        name: 'SekolahEvaluasi',
        component: () => import('../views/Sekolah/SekolahEvaluasiView.vue')
    },

    {
        path: '/kurir',
        name: 'KurirDashboard',
        component: () => import('../views/Kurir/KurirView.vue')
    },
    {
        path: '/kurir/riwayat',
        name: 'KurirRiwayat',
        component: () => import('../views/Kurir/KurirRiwayatView.vue')
    }
]

const router = createRouter({
    history: createWebHistory(),
    routes
})

router.beforeEach((to, from, next) => {
    next()
})

export default router

