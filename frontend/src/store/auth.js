import { defineStore } from 'pinia'
import api from '../utils/api'

export const useAuthStore = defineStore('auth', {
    state: () => ({
        user: null,
        role: localStorage.getItem('role') ? parseInt(localStorage.getItem('role')) : null,
        token: localStorage.getItem('token') || null,
        isAuthenticated: !!localStorage.getItem('token')
    }),

    actions: {
        async login(username, password) {
            try {
                const response = await api.post('/login', { username, password })

                const data = response.data

                this.token = data.token
                this.role = data.role
                this.user = { username }
                this.isAuthenticated = true

                localStorage.setItem('token', data.token)
                localStorage.setItem('role', data.role)

                return true
            } catch (error) {
                console.error("Login failed:", error)

                const errorMessage = error.response?.data?.error || 'Terjadi kesalahan pada server'
                throw new Error(errorMessage)
            }
        },

        logout() {
            this.user = null
            this.role = null
            this.token = null
            this.isAuthenticated = false
            localStorage.removeItem('token')
            localStorage.removeItem('role')
        }
    }
})