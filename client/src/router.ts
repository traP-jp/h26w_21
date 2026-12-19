import { createRouter, createWebHistory } from "vue-router";

import { migrateQuestionSearch } from "@/lib/questionRoutes";

const HomeView = () => import("./views/HomeView.vue");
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
      component: HomeView,
    },
    {
      path: "/interests",
      name: "interests",
      component: () => import("./views/InterestsView.vue"),
    },
    {
      path: "/profile",
      name: "profile",
      component: PlaceholderView,
      meta: { title: "プロフィール" },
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
      component: HomeView,
    },
    {
      path: "/questions/:id(\\d+)",
      name: "question-detail",
      component: () => import("./views/QuestionDetailView.vue"),
    },
    {
      path: "/files/:id",
      name: "file",
      component: () => import("./views/FileView.vue"),
    },
    {
      path: "/:pathMatch(.*)*",
      name: "not-found",
      component: PlaceholderView,
    },
  ],
});

router.beforeEach((to) => {
  if (to.name !== "home" && to.name !== "question-new") return;
  const query = migrateQuestionSearch(to.query);
  if (query) return { path: to.path, query, hash: to.hash, replace: true };
});

export default router;
