import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import api from '../services/api'

export const useAuthStore = defineStore('auth', () => {
  const user = ref(null)
  const token = ref(localStorage.getItem('token') || null)

  const isAuthenticated = computed(() => !!token.value && !!user.value)

  // Initialize user from token if available
  if (token.value) {
    api.get('/auth/profile')
      .then(response => {
        user.value = response.data.user
      })
      .catch(() => {
        // Token invalid, clear it
        token.value = null
        localStorage.removeItem('token')
      })
  }

  function setAuth(userData, authToken) {
    user.value = userData
    token.value = authToken
    localStorage.setItem('token', authToken)
  }

  function clearAuth() {
    user.value = null
    token.value = null
    localStorage.removeItem('token')
  }

  async function login(credentials) {
    try {
      const response = await api.post('/auth/login', credentials)
      setAuth(response.data.user, response.data.access_token)
      return { success: true }
    } catch (error) {
      return {
        success: false,
        error: error.response?.data?.error || 'Login failed'
      }
    }
  }

  async function register(userData) {
    try {
      const response = await api.post('/auth/register', userData)
      setAuth(response.data.user, response.data.access_token)
      return { success: true }
    } catch (error) {
      return {
        success: false,
        error: error.response?.data?.error || 'Registration failed'
      }
    }
  }

  async function logout() {
    try {
      await api.post('/auth/logout')
    } catch (error) {
      // Continue with logout even if API call fails
    } finally {
      clearAuth()
    }
  }

  async function fetchProfile() {
    try {
      const response = await api.get('/auth/profile')
      user.value = response.data.user
      return { success: true }
    } catch (error) {
      clearAuth()
      return {
        success: false,
        error: error.response?.data?.error || 'Failed to fetch profile'
      }
    }
  }

  return {
    user,
    token,
    isAuthenticated,
    login,
    register,
    logout,
    fetchProfile
  }
})

