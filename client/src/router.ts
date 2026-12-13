import { createRouter, createWebHistory } from "vue-router";

const PlaceholderView = () => import("./views/PlaceholderView.vue");

const router = createRouter({
  history: createWebHistory(),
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
