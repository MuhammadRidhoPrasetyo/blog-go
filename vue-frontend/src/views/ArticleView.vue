<script setup lang="ts">
import { ref, watch } from "vue";
import { useRoute } from "vue-router";
import { useContentStore } from "../stores/content";
import type { Article } from "../types";
const route = useRoute(),
  store = useContentStore(),
  article = ref<Article | null>(null),
  loading = ref(false),
  error = ref("");
watch(
  () => route.params.id,
  async (raw) => {
    const id = Number(raw);
    if (!Number.isSafeInteger(id) || id <= 0) {
      error.value = "ID artikel tidak valid";
      return;
    }
    loading.value = true;
    error.value = "";
    try {
      article.value = await store.loadOne(id);
    } catch (e) {
      error.value = e instanceof Error ? e.message : "Artikel tidak tersedia";
    } finally {
      loading.value = false;
    }
  },
  { immediate: true },
);
</script>
<template>
  <main class="container detail-page">
    <RouterLink to="/" class="back-link">← Kembali ke artikel</RouterLink>
    <p v-if="loading" class="state-box">Memuat artikel...</p>
    <p v-else-if="error" class="state-box error" role="alert">{{ error }}</p>
    <article v-else-if="article">
      <span class="eyebrow">WRITEWISE / ARTIKEL #{{ article.id }}</span>
      <h1>{{ article.title }}</h1>
      <p class="detail-meta">
        {{ article.category?.name || "Artikel" }} ·
        {{
          article.created_at
            ? new Date(article.created_at).toLocaleDateString("id-ID")
            : "Bacaan pilihan"
        }}
      </p>
      <div class="detail-cover">
        <span aria-hidden="true">✦</span><strong>Ideas worth sharing.</strong>
      </div>
      <div class="detail-text">{{ article.content }}</div>
      <div class="tag-list">
        <span v-for="tag in article.tags || []" :key="tag.id">#{{ tag.name }}</span>
      </div>
    </article>
  </main>
</template>
