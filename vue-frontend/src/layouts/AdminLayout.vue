<script setup lang="ts">
import { useRouter } from 'vue-router';
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const router = useRouter()

async function logout() {
  try {
    await auth.logout
  } finally {
    await router.push('/login')
  }
}
</script>

<template>
  <div class="admin-shell">
    <aside class="admin-sidebar">
      <div class="aside-title">
        STUDIO / WRITEWISE
      </div>
      <p class="aside-desc">Ruang Kerja Kreator</p>
      <nav aria-label="Navigasi Dashboard">
        <RouterLink to="/admin" end>Ringkasan</RouterLink>
        <RouterLink to="/admin/artikel/baru">Tulis Artikel</RouterLink>
        <RouterLink to="/admin/kategori">Kategori</RouterLink>
        <RouterLink to="/admin/tag">Tag</RouterLink>
        <RouterLink to="/">Lihat Website</RouterLink>
      </nav>
      <div class="aside-bottom">
        <span class="sidebar-version">Go v1. CRUD dasar</span>
        <div class="aside-user">
          <span class="avatar" aria-hidden="true">{{auth.user?.name?.slice(0,1)}}</span>
          <div>
            <strong>{{ auth.user?.name }}</strong>
            <small>{{ auth.user?.email}}</small>
          </div>
        </div>
        <button type="button" class="aside-logout" @click="logout">
          Keluar dari dashboard
        </button>
      </div>
    </aside>
    <main id="main-content" class="admin-main">
      <RouterView/>
    </main>
  </div>
</template>
