import ACCESS_ENUM from "@/access/accessEnum";
import HomeView from "@/views/HomeView.vue";
import { RouteRecordRaw } from "vue-router";

export const routes: Array<RouteRecordRaw> = [
  {
    path: "/user",
    name: "用户",
    component: () => import("@/layouts/UserLayout.vue"),
    children: [
      {
        path: "/user/login",
        name: "用户登录",
        component: () => import("@/views/user/LoginView.vue"),
      },
      {
        path: "/user/register",
        name: "用户注册",
        component: () => import("@/views/user/RegisterView.vue"),
      },
    ],
    meta: {
      hideInMenu: true,
    },
  },
  {
    path: "/",
    name: "主页",
    component: HomeView,
    meta: {
      access: ACCESS_ENUM.NOT_LOGIN,
    },
  },
  {
    path: "/design-system",
    name: "设计系统",
    component: () => import("@/components/design-system/DesignSystemDemo.vue"),
    meta: {
      hideInMenu: true,
      access: ACCESS_ENUM.NOT_LOGIN,
    },
  },
  {
    path: "/component-usage",
    name: "组件使用示例",
    component: () => import("@/components/design-system/ComponentUsage.vue"),
    meta: {
      hideInMenu: true,
      access: ACCESS_ENUM.NOT_LOGIN,
    },
  },
  {
    path: "/file",
    name: "文件",
    component: () => import("@/views/file/FileView.vue"),
    meta: { isAuth: true }, // 需要登录
  },
  {
    path: "/admin/user",
    name: "管理",
    component: () => import("@/views/admin/AdminUserView.vue"),
    meta: {
      access: ACCESS_ENUM.ADMIN,
      isAuth: true,
    },
  },
  {
    path: "/about",
    name: "关于",
    component: () => import("@/views/AboutView.vue"),
    meta: {
      access: ACCESS_ENUM.NOT_LOGIN,
      isAuth: true,
    },
  },
  {
    path: "/terms",
    name: "使用条款",
    component: () => import("@/views/TermsView.vue"),
    meta: {
      access: ACCESS_ENUM.NOT_LOGIN,
      hideInMenu: true,
    },
  },
  {
    path: "/privacy",
    name: "隐私政策",
    component: () => import("@/views/PrivacyView.vue"),
    meta: {
      access: ACCESS_ENUM.NOT_LOGIN,
      hideInMenu: true,
    },
  },
  {
    path: "/share",
    name: "我的分享",
    component: () => import("@/views/file/MyShareView.vue"),
    meta: {
      hideInMenu: true,
      isAuth: true,
    },
  },
  {
    path: "/recycle",
    name: "回收站",
    component: () => import("@/views/file/RecycleView.vue"),
    meta: {
      hideInMenu: true,
      isAuth: true,
    },
  },
  {
    path: "/AI",
    name: "人工智能",
    component: () => import("@/views/file/MyShareView.vue"),
    meta: {
      hideInMenu: true,
      isAuth: true,
    },
  },

  {
    path: "/Answer",
    name: "AI网盘智答",
    component: () => import("@/views/file/Answer.vue"),
    meta: {
      hideInMenu: true,
      isAuth: true,
    },
  },

  {
    path: "/Chat",
    name: "AI聊天智能助理-可联网",
    component: () => import("@/views/file/Chat.vue"),
    meta: {
      hideInMenu: true,
      isAuth: true,
    },
  },
  {
    path: "/Document",
    name: "AI在线文档助手",
    component: () => import("@/views/file/Document.vue"),
    meta: {
      hideInMenu: true,
      isAuth: true,
    },
  },
  {
    path: "/picture",
    name: "图片管理",
    component: () => import("@/views/file/Picture.vue"),
    meta: {
      hideInMenu: true,
      isAuth: true,
    },
  },
  {
    path: "/share/:shareId",
    name: "分享",
    component: () => import("@/views/file/ShareView.vue"),
    meta: {
      hideInMenu: true,
      access: ACCESS_ENUM.NOT_LOGIN,
      isAuth: true,
    },
  },
  {
    path: "/403",
    name: "403",
    component: () => import("@/views/error/NoAuthView.vue"),
    meta: {
      hideInMenu: true,
    },
  },
  {
    path: "/404",
    name: "404",
    component: () => import("@/views/error/NotFoundView.vue"),
    meta: {
      hideInMenu: true,
    },
  },
  {
    path: "/500",
    name: "500",
    component: () => import("@/views/error/ServerErrorView.vue"),
    meta: {
      hideInMenu: true,
    },
  },
  {
    path: "/:pathMatch(.*)",
    redirect: "/404",
    meta: {
      hideInMenu: true,
    },
  },
];
