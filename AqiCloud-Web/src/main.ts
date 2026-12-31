import "@/access";
import "@/styles/design-tokens.css";
import { ElLoading } from "element-plus";
import "element-plus/es/components/message/style/css";
import "element-plus/es/components/message-box/style/css";
import "element-plus/es/components/notification/style/css";
import "element-plus/es/components/loading/style/css";
import { createPinia } from "pinia";
import piniaPluginPersistedstate from "pinia-plugin-persistedstate";
import { createApp } from "vue";
import App from "./App.vue";
import router from "./router";
import i18n from "./locales";
import { useThemeStore } from "@/store/theme";
import "@/styles/global-reset.css"; // 全局样式重置
import "@/styles/design-system.css"; // 设计系统CSS变量
import "@/styles/mobile.css"; // 移动端样式
import "@/styles/content-pages.css"; // 关于 / 条款 / 隐私 / 联系统一视觉

// 修复 ResizeObserver loop 警告
const resizeObserverErrorHandler = (e: ErrorEvent) => {
  if (
    e.message ===
    "ResizeObserver loop completed with undelivered notifications."
  ) {
    e.stopImmediatePropagation();
    e.preventDefault();
    e.stopPropagation();
  }
};

window.addEventListener("error", resizeObserverErrorHandler);

const pinia = createPinia();
pinia.use(piniaPluginPersistedstate);

const app = createApp(App);

app.use(router);
// 注册 v-loading 指令（Element Plus 按需引入）
app.use(ElLoading);
app.use(pinia);
app.use(i18n);

// 初始化主题（暗色模式为默认）
const themeStore = useThemeStore();
themeStore.initTheme();

app.mount("#app");
