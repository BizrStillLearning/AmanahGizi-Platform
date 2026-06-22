import axios from 'axios'
import Swal from 'sweetalert2'

const api = axios.create({
    baseURL: 'http://localhost:8080/api/v1',
    headers: {
        'Content-Type': 'application/json'
    }
})

api.interceptors.request.use(
    (config) => {
        const token = localStorage.getItem('token')
        if (token) {
            config.headers.Authorization = `Bearer ${token}`
        }
        return config
    },
    (error) => Promise.reject(error)
)

api.interceptors.response.use(
    (response) => response,
    (error) => {
        const status = error.response ? error.response.status : null
        const pesanError = error.response?.data?.error || 'Terjadi kesalahan pada server.'

        if (status === 401) {
            Swal.fire({
                icon: 'warning',
                title: 'Sesi Berakhir',
                text: 'Sesi Anda telah habis. Silakan login kembali.',
                confirmButtonColor: '#059669'
            }).then(() => {
                localStorage.clear()
                window.location.href = '/login'
            })
        } else if (status >= 400 && status !== 401) {
            Swal.fire({
                icon: 'error',
                title: 'Gagal',
                text: pesanError,
                confirmButtonColor: '#ef4444'
            })
        }

        return Promise.reject(error)
    }
)

export default api