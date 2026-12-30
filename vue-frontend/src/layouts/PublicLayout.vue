<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import BrandLogo from '../components/BrandLogo.vue'

const auth = useAuthStore()
const router = useRouter()

async function logout() {
  try {
    await auth.logout()
  } finally {
    await router.push('/')
  }
}
</script>

<template>
  <div class="app-shell">
    <header class="site-header">
      <BrandLogo/>
        <nav class="top-links" aria-label="Navigasi Utama">
          <RouterLink to="/">Jelajahi Artikel</RouterLink>
          <span class="nav-divider" aria-hidden="true"/>
          <RouterLink v-if="auth.isLoggedIn" to="/admin">Dashboard</RouterLink>
          <RouterLink v-else class="top-login" to="/login">
            Masuk <span aria-hidden="true">↗</span>
          </RouterLink>
          <button v-if="auth.isLoggedIn" type="button" class="text-button" @click="logout">
            Keluar
          </button>
        </nav>
    </header>

    <RouterView/>

    <footer class="site-footer">
      <span>WriteWise - ruang untuk ide yang lebih besar</span>
      <span>Belajar Vue + Pinia + Go API secara bertahap.</span>
    </footer>
  </div>
</template>
