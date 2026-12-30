<script setup lang="ts">
import { computed } from 'vue'
import { Article } from '../types'

const props = defineProps<{
  article: Article,
  categoryName?: string
}>()

const variants = ['cobalt', 'coral', 'violet', 'mint'] as const
const symbols = ['✦', '◈', '✳', '✧'] as const
const color = computed(() => variants[props.article.id % variants.length])
const symbol = computed(() => symbols[props.article.id % symbols.length])
const category = computed(() => props.article.category?.name || props.categoryName || 'Artikel')
const excerpt = computed(() => {
  const content = props.article.content.trim()
  return content.length > 140 ? `${content.slice(0,140)}...` : content
})
</script>

<template>
  <RouterLink class="article-card" :to="`/artikel/${article.id}">
    <div class="cover" :class="color" aria-hidden="true">
      <div class="cover-circle"></div>
      <span class="cover title">Write / Wise</span>
      <span class="cover-symbol">{{symbol}}</span>
    </div>
    <div class="card-body">
      <span class="category-chip">
        {{category}}
      </span>
      <h3>{{article.title}}</h3>
      <p>{{excerpt}}</p>
      <span class="readmore">
        Baca Artikel
        <span aria-hidden="true">↗</span>
      </span>
    </div>
  </RouterLink>
</template>
