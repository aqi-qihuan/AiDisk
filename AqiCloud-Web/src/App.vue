<template>
  <el-config-provider :locale="epLocale">
    <div id="app">
      <template v-if="route.path.startsWith('/user')">
        <router-view />
      </template>
      <template v-else>
        <BasicLayout />
      </template>
    </div>
  </el-config-provider>
</template>

<script setup lang="ts">
import BasicLayout from "@/layouts/BasicLayout.vue";
import zhCn from "element-plus/es/locale/lang/zh-cn";
import enUS from "element-plus/es/locale/lang/en";
import { getStoredLocale } from "@/locales";
import { onMounted } from "vue";
import { useRoute } from "vue-router";

const route = useRoute();
const epLocale = getStoredLocale() === "zh-CN" ? zhCn : enUS;

const doInit = () => {
  console.log("欢迎来到小七云盘");
};

onMounted(() => {
  doInit();
});
</script>

<style>
#app {
  min-height: 100vh; min-height: 100dvh;
  margin: 0;
  padding: 0;
}

body {
  margin: 0;
  padding: 0;
}
</style>
