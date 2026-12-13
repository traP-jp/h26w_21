import { createRouter, createWebHistory } from "vue-router";

const PlaceholderView = () => import("./views/PlaceholderView.vue");

const router = createRouter({
  history: createWebHistory(),
  async scrollBehavior(to, from, savedPosition) {
    if (!savedPosition) return to.path !== from.path ? { top: 0 } : false;
    await to.meta.contentReady;
    return router.currentRoute.value === to ? savedPosition : false;
  },
  routes: [
    {
      path: "/",
      name: "home",
      component: () => import("./views/HomeView.vue"),
    },
    {
      path: "/ranking",
      name: "ranking",
      component: PlaceholderView,
      meta: { title: "ランキング / マスター" },
    },
    {
      path: "/questions/new",
      name: "question-new",
      component: PlaceholderView,
      meta: { title: "質問する" },
    },
    {
      path: "/questions/:id(\\d+)",
      name: "question-detail",
      component: PlaceholderView,
      meta: { title: "質問詳細" },
    },
    {
      path: "/:pathMatch(.*)*",
      name: "not-found",
      component: PlaceholderView,
    },
  ],
});

export default router;
