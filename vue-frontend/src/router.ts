import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from './stores/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      component: () => import('./layouts/PublicLayout.vue'),
      children: [
        { path: '', name: 'home', component: () => import('./views/HomeView.vue') },
        { path: 'artikel/:id', name: 'article', component: () => import('./views/ArticleView.vue') },
        { path: 'login', name: 'login', component: () => import('./views/AuthView.vue') },
        { path: 'register', name: 'register', component: () => import('./AuthView.vue') },
      ],
    },
    {
      path: '/admin',
      component: () => import('./layouts/AdminLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        { path: '', name:'dashboard', component: () => import('./views/DashboardView.vue')},
        { path: 'artikel/baru', name:'new-article', component: () => import('./views/ArticleEditor.vue')},
        { path: 'artikel/:id/edit', name:'edit-article', component: () => import('./views/ArticleEditor.vue')},
        { path: 'kategori', name:'categories', component: () => import('./views/CategoryView.vue')},
        { path: 'tag', name:'tags', component: () => import('./views/TagView.vue')},
      ],
    },
  ]
})

router.beforeEach((to) => {
  const auth = useAuthStore()
  if (to.meta.requiredAuth && !auth.isLoggedIn) {
    return { name: 'login', query: {redirect: to.fullPath}}
  }
})

export default router
