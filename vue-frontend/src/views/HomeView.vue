<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { storeToRefs } from 'pinia'
import ArticleCard from '@/components/ArticleCard.vue'
import { useContentStore } from '@/stores/content'

const store = useContentStore()
const { articles, categories, loading, error } = storeToRefs(store)
const search = ref('')
const category = ref(0)
const filtered = computed(() => articles.value.filter((article) => (category.value === 0 || article.category.id === category.value) && article.title.toLowerCase().includes(search.value.toLocaleLowerCase()),
))

onMounted(() => {store.load().catch(() => undefined)})
</script>

<template>
  <div class="public-page">
    <section class="hero container">
      <div class="hero-copy">
        <span class="eyebrow"><span class="dot"/>BLOG & IDE</span>
        <h1>Ruang Untuk <em>ide</em>yang lebih besar</h1>
        <p>Bacaan tentang teknologi, desain, dan hal-hal kecil yang membentuk cara kita bekerja. Ditulis untuk dibaca pelan-pelan, bukan sekedar dilewati.</p>
        <div class="hero-actions">
          <a href="#articles" class="primary-btn">Jelajahi Artikel <span aria-hidden="true">↗</span></a>
          <span class="muted">Cerita, Tutorial, dan Inspirasi</span>
        </div>
      </div>
      <div class="hero-visual" aria-hidden="true">
      	<div class="hero-orbit orbit-one"></div>
      	<div class="hero-orbit orbit-two"></div>
      	<div class="hero-letter">W</div>
        <div class="hero-label">THINK • MAKE • SHARE</div>
      </div>
    </section>

    <section id="articles" class="container article-section">
      <div class="section-head">
        <div>
          <span class="eyebrow">ARTIKEL TERBARU</span>
          <h2>Pilihan untuk dibaca</h2>
          <p>Temukan perspektif baru dari setiap tulisan.</p>
        </div>
        <span class="count-pill">{{filtered.length}} Artikel</span>
      </div>

      <div class="filters">
        <label for="" class="search-wrap">
          <span class="sr-only">Cari Judul Artikel</span>
          <input type="search" v-model.trim="search" placeholder="Cari Artikel....">
        </label>
        <label for="" class="select-wrap">
          <span class="sr-only">Filter Kategori</span>
          <select v-model.number="category">
            <option :value="0">Semua Kategori</option>
            <option v-for="item in categories" :key="item.id" :value="item.id">{{item.name}}</option>
          </select>
        </label>
      </div>

      <p v-if="loading" class="state-box" role="status">Sedang Mengambil Artikel...</p>
      <p v-else-if="error" class="state-box error">
        {{error}} <button type="button" @click="store.load().catch(()=> undefined)">Coba Lagi</button>
      </p>
      <p v-else-if="filtered.length === 0" class="state-box">Belum ada artikel yang cocok...</p>
      <div v-else class="card-grid">
        <ArticleCard
          v-for="article in filtered"
          :key="article.id"
          :article="article"
          :category-name="categories.find((item) => item.id === article.category_id)?.name"
        />
      </div>
    </section>
  </div>
</template>
