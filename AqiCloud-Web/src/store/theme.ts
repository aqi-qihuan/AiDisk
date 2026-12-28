/**
 * Theme Store - Dark/Light Mode Management
 *
 * Features:
 * - Dark mode as default theme (Kimi-style single dark canvas)
 * - Light mode opt-in toggle
 * - localStorage persistence
 * - data-theme attribute on <html> element
 */
import { defineStore } from "pinia";
import { ref, watch } from "vue";

export const useThemeStore = defineStore("theme", () => {
  // State
  const isDark = ref(true); // Default to dark mode (HOK theme)

  /**
   * Apply current theme to DOM
   */
  function applyTheme() {
    document.documentElement.setAttribute(
      "data-theme",
      isDark.value ? "dark" : "light",
    );
  }

  /**
   * Toggle between dark and light mode
   */
  function toggleTheme() {
    isDark.value = !isDark.value;
    applyTheme();
    localStorage.setItem("theme", isDark.value ? "dark" : "light");
  }

  /**
   * Set specific theme mode
   */
  function setTheme(dark: boolean) {
    isDark.value = dark;
    applyTheme();
    localStorage.setItem("theme", dark ? "dark" : "light");
  }

  /**
   * Initialize theme from localStorage or system preference
   */
  function initTheme() {
    // 默认暗色，仅当用户显式选择浅色时才切换
    isDark.value = localStorage.getItem("theme") !== "light";
    applyTheme();
  }

  return {
    isDark,
    applyTheme,
    toggleTheme,
    setTheme,
    initTheme,
  };
});
