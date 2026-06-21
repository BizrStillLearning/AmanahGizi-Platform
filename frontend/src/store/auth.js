import { defineStore } from 'pinia'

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
                const response = await fetch('http://localhost:8080/api/v1/login', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify({ username, password })
                })

                const data = await response.json()

                if (!response.ok) {
                    throw new Error(data.error || 'Terjadi kesalahan pada server')
                }

                this.token = data.token
                this.role = data.role
                this.user = { username }
                this.isAuthenticated = true

                localStorage.setItem('token', data.token)
                localStorage.setItem('role', data.role)

                return true
            } catch (error) {
                console.error("Login failed:", error)
                throw error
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