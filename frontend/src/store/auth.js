import { defineStore } from 'pinia'

export const useAuthStore = defineStore('auth', {
    state: () => ({
        user: null,
        role: null,
        isAuthenticated: false
    }),

    actions: {
        login(username, password) {
            const lowerUsername = username.toLowerCase()

            if (lowerUsername === 'admin') {
                this.role = 1
            } else if (lowerUsername === 'vendor') {
                this.role = 2
            } else if (lowerUsername === 'sekolah') {
                this.role = 3
            } else if (lowerUsername === 'kurir') {
                this.role = 4
            } else {
                return false
            }

            this.user = { username: lowerUsername }
            this.isAuthenticated = true
            return true
        },

        logout() {
            this.user = null
            this.role = null
            this.isAuthenticated = false
        }
    }
})

