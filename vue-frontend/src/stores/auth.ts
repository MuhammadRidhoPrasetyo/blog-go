import { defineStore } from 'pinia'
import { api, json, setBearerToken } from '../api'
import type { User, LoginResponse } from '../types'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null as User | null,
    loading: false,
  }),
  getters: {
    isLoggedIn: (s) => Boolean(s.user)
  },
  actions: {

  }
})
