<template>
  <div class="home-view">
    <!-- 顶部欢迎区域 - Hero Section -->
    <div class="hero-section">
      <div class="hero-background">
        <div class="gradient-orb orb-1"></div>
        <div class="gradient-orb orb-2"></div>
        <div class="gradient-orb orb-3"></div>
      </div>

      <div class="hero-content">
        <div class="hero-text">
          <div class="badge">
            <span class="badge-dot"></span>
            <span>{{ t("app.aiPowered") }} · {{ t("app.name") }}</span>
          </div>
          <h1 class="title">
            <span class="title-gold">暗冕</span>
            <span class="title-highlight">暗面加冕</span>
          </h1>
          <p class="subtitle">
            {{ t("home.hero.subtitle") }}
          </p>
          <p class="hero-slogan">{{ t("home.hero.slogan") }}</p>
        </div>

        <div class="hero-prompt">
          <div class="hero-input-card">
            <textarea
              v-model="heroMessage"
              class="hero-input"
              :placeholder="t('ai.inputPlaceholder')"
              rows="2"
              @keyup.enter.exact.prevent="heroSubmit"
              @keydown.enter.shift.prevent="heroMessage += '\n'"
            ></textarea>
            <div class="hero-input-footer">
              <div class="capability-pills">
                <button
                  v-for="cap in capabilities"
                  :key="cap.key"
                  type="button"
                  class="cap-pill"
                  :class="{ active: heroMode === cap.key }"
                  @click="heroMode = cap.key"
                >
                  {{ cap.label }}
                </button>
              </div>
              <button
                type="button"
                class="hero-send-btn"
                :class="{ active: heroMessage.trim() }"
                aria-label="send"
                @click="heroSubmit"
              >
                →
              </button>
            </div>
          </div>

          <div class="hero-chips">
            <button
              v-for="suggestion in heroSuggestions"
              :key="suggestion.key"
              type="button"
              class="hero-chip"
              @click="heroMessage = suggestion.text"
            >
              {{ suggestion.text }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 特性展示区域 -->
    <div class="features-section" ref="featuresSection">
      <div class="section-header">
        <DSTag variant="info" size="sm">
          <svg class="tag-icon" width="14" height="14">
            <use href="#icon-ai"></use>
          </svg>
          {{ t("home.features.ai") }}
        </DSTag>
        <h2 class="section-title">{{ t("home.features.title") }}</h2>
        <p class="section-description">
          {{ t("home.features.subtitle") }}
        </p>
      </div>

      <div class="feature-grid">
        <div class="feature-card glass-card cursor-pointer">
          <div class="feature-header">
            <div class="feature-icon-wrapper">
              <svg class="feature-icon" width="32" height="32">
                <use href="#icon-brain"></use>
              </svg>
            </div>
            <h3 class="feature-title">{{ t("home.features.qa.title") }}</h3>
          </div>
          <p class="feature-description">
            {{ t("home.features.qa.desc") }}
          </p>
        </div>

        <div class="feature-card glass-card cursor-pointer">
          <div class="feature-header">
            <div class="feature-icon-wrapper">
              <svg class="feature-icon" width="32" height="32">
                <use href="#icon-document"></use>
              </svg>
            </div>
            <h3 class="feature-title">{{ t("home.features.doc.title") }}</h3>
          </div>
          <p class="feature-description">
            {{ t("home.features.doc.desc") }}
          </p>
        </div>

        <div class="feature-card glass-card cursor-pointer">
          <div class="feature-header">
            <div class="feature-icon-wrapper">
              <svg class="feature-icon" width="32" height="32">
                <use href="#icon-chat"></use>
              </svg>
            </div>
            <h3 class="feature-title">{{ t("home.features.chat.title") }}</h3>
          </div>
          <p class="feature-description">
            {{ t("home.features.chat.desc") }}
          </p>
        </div>

        <div class="feature-card glass-card cursor-pointer">
          <div class="feature-header">
            <div class="feature-icon-wrapper">
              <svg class="feature-icon" width="32" height="32">
                <use href="#icon-search"></use>
              </svg>
            </div>
            <h3 class="feature-title">{{ t("home.features.search.title") }}</h3>
          </div>
          <p class="feature-description">
            {{ t("home.features.search.desc") }}
          </p>
        </div>
      </div>
    </div>

    <!-- 统计数据展示 -->
    <div class="stats-section">
      <div class="stats-container">
        <div class="stat-card glass-card cursor-pointer">
          <div class="stat-icon">
            <svg width="28" height="28">
              <use href="#icon-user"></use>
            </svg>
          </div>
          <div class="stat-content">
            <div class="stat-number" ref="userCount">
              <span class="count">100</span>
              <span class="unit">万+</span>
            </div>
            <div class="stat-label">{{ t("home.stats.users") }}</div>
          </div>
        </div>

        <div class="stat-card glass-card cursor-pointer">
          <div class="stat-icon">
            <svg width="28" height="28">
              <use href="#icon-check-circle"></use>
            </svg>
          </div>
          <div class="stat-content">
            <div class="stat-number">
              <span class="count">99.9</span>
              <span class="unit">%</span>
            </div>
            <div class="stat-label">{{ t("home.stats.availability") }}</div>
          </div>
        </div>

        <div class="stat-card glass-card cursor-pointer">
          <div class="stat-icon">
            <svg width="28" height="28">
              <use href="#icon-files"></use>
            </svg>
          </div>
          <div class="stat-content">
            <div class="stat-number">
              <span class="count">50</span>
              <span class="unit">PB+</span>
            </div>
            <div class="stat-label">{{ t("home.stats.storage") }}</div>
          </div>
        </div>

        <div class="stat-card glass-card cursor-pointer">
          <div class="stat-icon">
            <svg width="28" height="28">
              <use href="#icon-clock"></use>
            </svg>
          </div>
          <div class="stat-content">
            <div class="stat-number">
              <span class="count">24/7</span>
              <span class="unit"></span>
            </div>
            <div class="stat-label">{{ t("home.stats.support") }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- CTA区域 -->
    <div class="cta-section">
      <div class="cta-content">
        <h2 class="cta-title">{{ t("home.cta.title") }}</h2>
        <p class="cta-description">
          {{ t("home.cta.desc") }}
        </p>
        <div class="cta-buttons">
          <DSButton
            variant="primary"
            size="lg"
            @click="goToRegister"
            class="cta-primary"
          >
            <svg class="btn-icon" width="20" height="20">
              <use href="#icon-user-add"></use>
            </svg>
            {{ t("home.cta.register") }}
          </DSButton>
          <DSButton
            variant="outline"
            size="lg"
            @click="goToLogin"
            class="cta-secondary"
          >
            <svg class="btn-icon" width="20" height="20">
              <use href="#icon-login"></use>
            </svg>
            {{ t("home.cta.login") }}
          </DSButton>
        </div>
      </div>
    </div>

    <!-- Footer 区域 -->
    <footer class="footer-section">
      <div class="footer-content">
        <!-- 顶部品牌区 -->
        <div class="footer-top">
          <div class="footer-brand">
            <div class="footer-logo">
              <svg class="logo-icon" width="36" height="36">
                <use href="#icon-cloud-ai"></use>
              </svg>
              <span class="logo-text">暗冕</span>
            </div>
            <p class="footer-slogan">{{ t("home.footer.slogan") }}</p>
          </div>

          <div class="footer-nav">
            <router-link to="/about" class="footer-link cursor-pointer">{{
              t("home.footer.about")
            }}</router-link>
            <router-link to="/terms" class="footer-link cursor-pointer">{{
              t("home.footer.terms")
            }}</router-link>
            <router-link to="/privacy" class="footer-link cursor-pointer">{{
              t("home.footer.privacy")
            }}</router-link>
            <router-link to="/about" class="footer-link cursor-pointer">{{
              t("home.footer.contact")
            }}</router-link>
          </div>
        </div>

        <!-- 分隔线 -->
        <div class="footer-divider"></div>

        <!-- 底部信息区 -->
        <div class="footer-bottom">
          <div class="footer-copyright">
            <span>{{ t("home.footer.copyright") }}</span>
          </div>

          <div class="footer-icp">
            <a
              href="https://beian.miit.gov.cn/"
              target="_blank"
              rel="noopener noreferrer"
              class="icp-link cursor-pointer"
            >
              豫ICP备2021007034号-1
            </a>
          </div>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { useLoginUserStore } from "@/store/user";
import {
  Cpu,
  Document,
  ChatDotRound,
  Search,
  Check,
  Rocket,
  InfoFilled,
  User,
  CircleCheck,
  Files,
  Timer,
  UserFilled,
} from "@element-plus/icons-vue";
import DSButton from "@/components/design-system/DSButton.vue";
import DSTag from "@/components/design-system/DSTag.vue";

const router = useRouter();
const { t } = useI18n();
const userStore = useLoginUserStore();

// Hero 居中输入框 + 能力胶囊
const heroMessage = ref("");
const heroMode = ref<"chat" | "answer" | "doc">("chat");

const capabilities = computed(() => [
  { key: "chat" as const, label: t("ai.chat") },
  { key: "answer" as const, label: t("ai.answer") },
  { key: "doc" as const, label: t("ai.document") },
]);

const heroSuggestions = computed(() => [
  { key: "summarize", text: t("ai.summarizeWork") },
  { key: "efficiency", text: t("ai.improveEfficiency") },
  { key: "advice", text: t("ai.giveAdvice") },
]);

const heroSubmit = () => {
  const message = heroMessage.value.trim();
  if (heroMode.value === "doc") {
    if (!userStore.token) {
      router.push({
        path: "/user/login",
        query: { redirect: "/Document" },
      });
      return;
    }
    router.push("/Document");
    return;
  }

  const target = heroMode.value === "answer" ? "/Answer" : "/Chat";
  if (message) {
    userStore.pendingGuestMessage = message;
    userStore.pendingGuestPath = target;
  }
  router.push(target);
};

// 跳转到注册页面
const goToRegister = () => {
  router.push("/user/register");
};

// 跳转到登录页面
const goToLogin = () => {
  router.push("/user/login");
};
</script>

<style>
/* HOK 暗色设计系统 — Home (页面级变量，不污染全局) */

.home-view {
  --primary: #00a1ff;
  --secondary: #a0daf7;
  --cta: #1a88ff;
  --gold: #a0daf7;
  --bg-dark: #0b0b10;
  --bg-surface: #14141c;
  --bg-card: #1a1a24;
  --text-primary: #f8fafc;
  --text-secondary: #94a3b8;
  --text-tertiary: #64748b;
  --font-display: "Plus Jakarta Sans", sans-serif;
  --font-primary: "Fira Sans", sans-serif;
  --font-heading: "Fira Code", monospace;
}
</style>

<style scoped>
.home-view {
  min-height: 100vh; min-height: 100dvh;
  background: #0b0b10;
  overflow-x: hidden;
  font-family: var(--font-primary);
}

/* ===== Hero Section ===== */
.hero-section {
  position: relative;
  min-height: 100vh; min-height: 100dvh;
  display: flex;
  align-items: center;
  padding: 120px 48px;
  overflow: hidden;
  background: linear-gradient(135deg, #0b0b10 0%, #14141c 50%, #1a1a24 100%);
}

.hero-background {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  overflow: hidden;
  z-index: 0;
}

.gradient-orb {
  position: absolute;
  border-radius: 50%;
  filter: blur(120px);
  opacity: 0.3;
  animation: float 20s infinite ease-in-out;
}

.orb-1 {
  width: 500px;
  height: 500px;
  background: linear-gradient(135deg, #1a88ff 0%, #00a1ff 50%, #1a88ff 100%);
  top: -150px;
  right: -100px;
  animation-delay: 0s;
}

.orb-2 {
  width: 400px;
  height: 400px;
  background: linear-gradient(135deg, #00a1ff 0%, #00A1FF 50%, #fbcfe8 100%);
  bottom: -100px;
  left: -100px;
  animation-delay: 7s;
}

.orb-3 {
  width: 300px;
  height: 300px;
  background: linear-gradient(135deg, #00A1FF 0%, #1a88ff 50%, #00a1ff 100%);
  top: 40%;
  left: 30%;
  transform: translate(-50%, -50%);
  animation-delay: 14s;
}

.hero-content {
  position: relative;
  z-index: 1;
  max-width: 1280px;
  margin: 0 auto;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--ds-spacing-xxl);
  align-items: center;
  width: 100%;
}

.hero-text {
  animation: slideInLeft 1s ease-out;
}

.badge {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin-bottom: var(--spacing-lg);
  padding: 6px 14px;
  background: rgba(26, 136, 255, 0.1);
  backdrop-filter: blur(10px);
  border-radius: 20px;
  border: 1px solid rgba(26, 136, 255, 0.2);
  color: var(--secondary);
  font-size: 13px;
  font-weight: 500;
  transition: all 0.3s ease;
  letter-spacing: 0.2px;
}

.badge-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--primary);
  box-shadow: 0 0 8px rgba(26, 136, 255, 0.5);
  animation: pulse-dot 2s ease-in-out infinite;
}

@keyframes pulse-dot {
  0%,
  100% {
    opacity: 1;
  }
  50% {
    opacity: 0.4;
  }
}

.badge-icon {
  color: var(--primary);
}

.badge:hover {
  background: rgba(26, 136, 255, 0.15);
  border-color: rgba(26, 136, 255, 0.4);
  transform: translateY(-2px);
}

.title {
  font-size: 3.5rem;
  font-weight: 800;
  color: var(--text-primary);
  line-height: 1.1;
  margin-bottom: var(--spacing-lg);
  font-family: var(--font-display);
  letter-spacing: -0.03em;
}

.title-highlight {
  display: block;
  background: linear-gradient(135deg, #1a88ff 0%, #00a1ff 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  filter: drop-shadow(0 0 20px rgba(26, 136, 255, 0.3));
}

.title-gold {
  display: block;
  background: linear-gradient(135deg, #1a88ff 0%, #a0daf7 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  filter: drop-shadow(0 0 20px rgba(160, 218, 247, 0.3));
}

.subtitle {
  font-size: var(--text-lg);
  color: var(--text-secondary);
  line-height: 1.6;
  margin-bottom: var(--spacing-xl);
  font-family: var(--font-primary);
  max-width: 520px;
}

.hero-buttons {
  display: flex;
  gap: var(--spacing-md);
}

.btn-icon {
  color: currentColor;
  transition: transform 0.3s ease;
}

.cta-button:hover .btn-icon,
.learn-more-button:hover .btn-icon {
  transform: translateX(2px);
}

.hero-visual {
  display: flex;
  justify-content: center;
  align-items: center;
  animation: slideInRight 1s ease-out;
}

/* 玻璃态卡片效果 */
.glass-card {
  background: rgba(255, 255, 255, 0.9);
  backdrop-filter: blur(20px) saturate(180%);
  -webkit-backdrop-filter: blur(20px) saturate(180%);
  border: 1px solid rgba(255, 255, 255, 0.3);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
}

.visual-card {
  position: relative;
  width: 100%;
  max-width: 500px;
  padding: var(--spacing-lg);
  background: rgba(255, 255, 255, 0.04);
  backdrop-filter: blur(24px) saturate(180%);
  -webkit-backdrop-filter: blur(24px) saturate(180%);
  border-radius: 20px;
  border: 1px solid rgba(255, 255, 255, 0.06);
  box-shadow:
    0 8px 32px rgba(0, 0, 0, 0.4),
    0 0 60px rgba(26, 136, 255, 0.05);
  overflow: hidden;
  transition: all 0.4s var(--motion-ease-in-out);
}

.visual-card::before {
  content: "";
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 4px;
  background: linear-gradient(90deg, #1a88ff 0%, #1a88ff 100%);
}

.visual-card:hover {
  transform: translateY(-8px) scale(1.02);
  box-shadow:
    0 20px 48px rgba(0, 0, 0, 0.5),
    0 0 80px rgba(26, 136, 255, 0.1);
}

.visual-card img {
  width: 100%;
  height: auto;
  display: block;
  filter: brightness(0.9);
}

/* ===== Features Section ===== */
.features-section {
  padding: 100px 48px;
  background: #14141c;
}

.section-header {
  text-align: center;
  margin-bottom: var(--spacing-xxl);
}

.section-title {
  font-size: var(--text-3xl);
  font-weight: var(--font-bold);
  color: var(--text-primary);
  margin: var(--spacing-md) 0;
}

.section-description {
  font-size: var(--text-lg);
  color: var(--text-secondary);
  max-width: 600px;
  margin: 0 auto;
}

.feature-grid {
  max-width: 1280px;
  margin: 0 auto;
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: var(--spacing-xl);
}

.feature-card {
  position: relative;
  padding: var(--spacing-xl);
  background: rgba(255, 255, 255, 0.04);
  backdrop-filter: blur(24px) saturate(180%);
  -webkit-backdrop-filter: blur(24px) saturate(180%);
  border-radius: 20px;
  border: 1px solid rgba(255, 255, 255, 0.06);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
  transition: all 0.4s var(--motion-ease-in-out);
  overflow: hidden;
}

.feature-card::before {
  content: "";
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 3px;
  background: linear-gradient(90deg, #1a88ff 0%, #1a88ff 100%);
  transform: scaleX(0);
  transition: transform 0.4s var(--motion-ease-in-out);
}

.feature-card::after {
  content: "";
  position: absolute;
  inset: 0;
  background: linear-gradient(
    135deg,
    rgba(26, 136, 255, 0.05) 0%,
    rgba(26, 136, 255, 0.03) 100%
  );
  opacity: 0;
  transition: opacity 0.4s ease;
}

.feature-card:hover {
  transform: translateY(-8px);
  box-shadow:
    0 20px 40px rgba(0, 0, 0, 0.4),
    0 0 40px rgba(26, 136, 255, 0.08);
  border-color: rgba(26, 136, 255, 0.2);
}

.feature-card:hover::before {
  transform: scaleX(1);
}

.feature-card:hover::after {
  opacity: 1;
}

.feature-icon-wrapper {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 64px;
  height: 64px;
  border-radius: 16px;
  background: linear-gradient(135deg, #1a88ff 0%, #00a1ff 100%);
  box-shadow: 0 8px 24px rgba(26, 136, 255, 0.3);
  flex-shrink: 0;
  transition: all 0.3s ease;
  margin-bottom: var(--spacing-md);
}

.feature-card:hover .feature-icon-wrapper {
  transform: scale(1.1) rotate(5deg);
  box-shadow: 0 12px 32px rgba(26, 136, 255, 0.5);
}

.feature-icon {
  color: white;
  transition: transform 0.3s ease;
}

.feature-card:hover .feature-icon {
  transform: scale(1.1);
}

.feature-title {
  font-size: 22px;
  font-weight: 700;
  color: var(--text-primary);
  margin: 0 0 var(--spacing-sm) 0;
  font-family: var(--font-display);
}

.feature-description {
  font-size: var(--text-lg);
  color: var(--text-secondary);
  line-height: 1.7;
}

/* ===== Stats Section ===== */
.stats-section {
  padding: 80px 48px;
  background: linear-gradient(135deg, #1a88ff 0%, #0066cc 50%, #1a1a24 100%);
  position: relative;
  overflow: hidden;
}

.stats-section::before {
  content: "";
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: url("data:image/svg+xml,%3Csvg width='60' height='60' viewBox='0 0 60 60' xmlns='http://www.w3.org/2000/svg'%3E%3Cg fill='none' fill-rule='evenodd'%3E%3Cg fill='%23ffffff' fill-opacity='0.05'%3E%3Cpath d='M36 34v-4h-2v4h-4v2h4v4h2v-4h4v-2h-4zm0-30V0h-2v4h-4v2h4v4h2V6h4V4h-4zM6 34v-4H4v4H0v2h4v4h2v-4h4v-2H6zM6 4V0H4v4H0v2h4v4h2V6h4V4H6z'/%3E%3C/g%3E%3C/g%3E%3C/svg%3E");
  opacity: 0.3;
}

.stats-container {
  max-width: 1280px;
  margin: 0 auto;
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: var(--spacing-xl);
  position: relative;
  z-index: 1;
}

.stat-card {
  display: flex;
  align-items: center;
  gap: var(--spacing-md);
  padding: var(--spacing-xl);
  background: rgba(255, 255, 255, 0.08);
  backdrop-filter: blur(20px) saturate(180%);
  -webkit-backdrop-filter: blur(20px) saturate(180%);
  border-radius: 20px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2);
  transition: all 0.4s var(--motion-ease-in-out);
  position: relative;
  overflow: hidden;
}

.stat-card::before {
  content: "";
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: linear-gradient(90deg, transparent, var(--gold), transparent);
  transform: translateX(-100%);
  transition: transform 0.6s ease;
}

.stat-card:hover {
  transform: translateY(-6px);
  background: rgba(255, 255, 255, 0.12);
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.3);
}

.stat-card:hover::before {
  transform: translateX(100%);
}

.stat-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 60px;
  height: 60px;
  background: linear-gradient(
    135deg,
    rgba(255, 255, 255, 0.15) 0%,
    rgba(255, 255, 255, 0.05) 100%
  );
  border-radius: 16px;
  font-size: 28px;
  color: var(--gold);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.2);
  transition: all 0.3s ease;
}

.stat-card:hover .stat-icon {
  transform: scale(1.1) rotate(5deg);
  background: linear-gradient(
    135deg,
    rgba(255, 255, 255, 0.25) 0%,
    rgba(255, 255, 255, 0.15) 100%
  );
}

.stat-content {
  flex: 1;
}

.stat-number {
  display: flex;
  align-items: baseline;
  gap: var(--spacing-xs);
  margin-bottom: var(--spacing-xs);
}

.stat-number .count {
  font-size: var(--text-3xl);
  font-weight: var(--font-bold);
  color: var(--gold);
  text-shadow: 0 0 20px rgba(160, 218, 247, 0.3);
}

.stat-number .unit {
  font-size: var(--text-lg);
  color: rgba(255, 255, 255, 0.9);
}

.stat-label {
  font-size: var(--text-sm);
  color: rgba(255, 255, 255, 0.8);
}

/* ===== CTA Section ===== */
.cta-section {
  padding: 100px 48px;
  background: #14141c;
  position: relative;
}

.cta-section::before {
  content: "";
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 1px;
  background: linear-gradient(
    90deg,
    transparent,
    rgba(26, 136, 255, 0.2),
    transparent
  );
}

.cta-content {
  max-width: 800px;
  margin: 0 auto;
  text-align: center;
  position: relative;
}

.cta-title {
  font-size: 3rem;
  font-weight: 800;
  font-family: var(--font-display);
  color: var(--text-primary);
  margin-bottom: var(--spacing-md);
  letter-spacing: -0.03em;
}

.cta-description {
  font-size: var(--text-lg);
  color: var(--text-secondary);
  margin-bottom: var(--spacing-xl);
  line-height: 1.6;
}

.cta-buttons {
  display: flex;
  justify-content: center;
  gap: var(--spacing-md);
}

.cta-primary,
.cta-secondary {
  display: flex;
  align-items: center;
  gap: var(--spacing-sm);
  padding: 16px 32px;
  border-radius: 12px;
  font-size: 16px;
  font-weight: 600;
  transition: all 0.3s var(--motion-ease-in-out);
}

.cta-primary {
  background: linear-gradient(135deg, #1a88ff 0%, #00a1ff 100%);
  color: white;
  border: none;
  box-shadow: 0 4px 20px rgba(26, 136, 255, 0.4);
}

.cta-primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 30px rgba(26, 136, 255, 0.5);
}

.cta-secondary {
  background: rgba(255, 255, 255, 0.06);
  color: var(--text-primary);
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.cta-secondary:hover {
  background: rgba(255, 255, 255, 0.1);
  border-color: rgba(26, 136, 255, 0.3);
  transform: translateY(-2px);
}

/* ===== Footer Section ===== */
.footer-section {
  padding: 60px 48px 30px;
  background: #0b0b10;
  position: relative;
}

.footer-section::before {
  content: "";
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 1px;
  background: linear-gradient(
    90deg,
    transparent,
    rgba(26, 136, 255, 0.15),
    transparent
  );
}

.footer-content {
  max-width: 1280px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 30px;
}

/* Footer Top - 品牌和导航 */
.footer-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 30px;
}

.footer-brand {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.footer-logo {
  display: flex;
  align-items: center;
  gap: 12px;
}

.logo-icon {
  color: var(--primary);
  transition: transform 0.3s ease;
}

.footer-logo:hover .logo-icon {
  transform: scale(1.1) rotate(5deg);
}

.logo-text {
  font-size: 28px;
  font-weight: 700;
  font-family: var(--font-display);
  background: linear-gradient(135deg, #1a88ff 0%, #a0daf7 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.footer-slogan {
  font-size: 15px;
  color: var(--text-secondary);
  font-weight: 500;
  padding-left: 48px;
}

.footer-nav {
  display: flex;
  align-items: center;
  gap: 40px;
}

.footer-link {
  font-size: 15px;
  color: var(--text-secondary);
  text-decoration: none;
  font-weight: 500;
  transition: all 0.3s ease;
  position: relative;
  padding: 8px 0;
}

.footer-link::after {
  content: "";
  position: absolute;
  bottom: 0;
  left: 0;
  width: 0;
  height: 2px;
  background: linear-gradient(90deg, #1a88ff 0%, #1a88ff 100%);
  transition: width 0.3s ease;
}

.footer-link:hover {
  color: var(--secondary);
}

.footer-link:hover::after {
  width: 100%;
}

/* Footer Divider */
.footer-divider {
  width: 100%;
  height: 1px;
  background: linear-gradient(
    90deg,
    transparent,
    rgba(26, 136, 255, 0.15),
    transparent
  );
}

/* Footer Bottom - 版权和备案 */
.footer-bottom {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 20px;
}

.footer-copyright {
  font-size: 14px;
  color: var(--text-tertiary);
  font-weight: 500;
}

.footer-icp {
  display: flex;
  align-items: center;
  gap: 16px;
}

.icp-link {
  font-size: 13px;
  color: var(--text-tertiary);
  text-decoration: none;
  transition: all 0.3s ease;
}

.icp-link:hover {
  color: var(--secondary);
}

/* ===== Animations ===== */
@keyframes float {
  0%,
  100% {
    transform: translateY(0) scale(1) rotate(0deg);
  }
  25% {
    transform: translateY(-40px) scale(1.05) rotate(5deg);
  }
  50% {
    transform: translateY(20px) scale(0.95) rotate(-5deg);
  }
  75% {
    transform: translateY(-20px) scale(1.02) rotate(3deg);
  }
}

@keyframes slideInLeft {
  from {
    opacity: 0;
    transform: translateX(-50px);
  }
  to {
    opacity: 1;
    transform: translateX(0);
  }
}

@keyframes slideInRight {
  from {
    opacity: 0;
    transform: translateX(50px);
  }
  to {
    opacity: 1;
    transform: translateX(0);
  }
}

/* ===== Responsive Design ===== */
@media (max-width: 1280px) {
  .feature-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .stats-container {
    grid-template-columns: repeat(2, 1fr);
  }
}

@media (max-width: 1024px) {
  .hero-content {
    grid-template-columns: 1fr;
    text-align: center;
  }

  .hero-text {
    order: 1;
  }

  .hero-visual {
    order: 0;
    margin-bottom: var(--ds-spacing-xl);
  }

  .hero-features {
    justify-content: center;
  }

  .hero-buttons {
    justify-content: center;
  }

  .title {
    font-size: 2.5rem;
  }

  .visual-card {
    max-width: 400px;
  }
}

@media (max-width: 768px) {
  .hero-section {
    padding: var(--ds-spacing-xl) var(--ds-spacing-md);
    min-height: auto;
    padding-top: var(--ds-spacing-xxl);
  }

  .hero-visual {
    display: none;
  }

  .title {
    font-size: 2rem;
  }

  .subtitle {
    font-size: var(--ds-text-size-lg);
  }

  .feature-grid {
    grid-template-columns: 1fr;
    gap: var(--ds-spacing-lg);
  }

  .feature-card {
    padding: var(--ds-spacing-lg);
  }

  .feature-header {
    gap: var(--ds-spacing-sm);
  }

  .feature-icon-wrapper {
    width: 48px;
    height: 48px;
  }

  .feature-icon {
    font-size: 24px;
  }

  .feature-title {
    font-size: 18px;
  }

  .stats-container {
    grid-template-columns: 1fr;
    gap: var(--ds-spacing-md);
  }

  .stat-card {
    padding: var(--ds-spacing-md);
    flex-direction: row;
    align-items: center;
  }

  .stat-icon {
    width: 44px;
    height: 44px;
    font-size: 20px;
  }

  .stat-number .count {
    font-size: 20px;
  }

  .stat-label {
    font-size: 13px;
  }

  .hero-buttons {
    flex-direction: column;
    align-items: stretch;
  }

  .cta-buttons {
    flex-direction: column;
    align-items: stretch;
  }

  .gradient-orb {
    display: none;
  }

  .section-header {
    margin-bottom: var(--ds-spacing-lg);
  }

  .section-title {
    font-size: var(--ds-text-size-xl);
  }

  .section-description {
    font-size: var(--ds-text-size-base);
  }
}

@media (max-width: 640px) {
  .title {
    font-size: 1.75rem;
  }

  .section-title {
    font-size: var(--ds-text-size-xl);
  }

  .stat-card {
    padding: var(--ds-spacing-md);
  }

  .stat-icon {
    width: 48px;
    height: 48px;
    font-size: 20px;
  }

  .stat-number .count {
    font-size: var(--ds-text-size-xl);
  }
}

/* Footer Responsive */
@media (max-width: 768px) {
  .footer-top {
    flex-direction: column;
    text-align: center;
  }

  .footer-slogan {
    padding-left: 0;
  }

  .footer-nav {
    gap: 24px;
  }

  .footer-bottom {
    flex-direction: column;
    text-align: center;
  }
}

/* ===== P2 — Kimi-style centered hero prompt ===== */
.hero-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  grid-template-columns: none;
  gap: 28px;
  max-width: 760px;
  margin: 0 auto;
  text-align: center;
}

.hero-text {
  animation: fadeIn 0.5s var(--motion-ease-out, var(--motion-ease-out));
}

.hero-slogan {
  margin-top: 12px;
  font-size: 13px;
  letter-spacing: 0.06em;
  color: #71717A;
}

.hero-prompt {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.hero-input-card {
  background: #121212;
  border: 1px solid #292929;
  border-radius: 20px;
  padding: 16px 16px 12px;
  text-align: left;
  transition: border-color var(--transition-fast), box-shadow var(--transition-fast);
}

.hero-input-card:focus-within {
  border-color: #1A88FF;
  box-shadow: 0 0 0 3px rgba(26, 136, 255, 0.12);
}

.hero-input {
  width: 100%;
  background: transparent;
  border: none;
  outline: none;
  resize: none;
  color: #FFFFFF;
  font-size: 15px;
  line-height: 1.6;
  font-family: var(--font-primary);
  min-height: 52px;
}

.hero-input::placeholder {
  color: #71717A;
}

.hero-input-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.capability-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.cap-pill {
  min-height: 32px;
  padding: 5px 12px;
  border-radius: 999px;
  background: transparent;
  border: 1px solid #292929;
  color: #A1A1AA;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: all var(--transition-fast);
}

.cap-pill:hover {
  color: #FFFFFF;
  border-color: #3F3F46;
}

.cap-pill.active {
  color: #FFFFFF;
  background: rgba(26, 136, 255, 0.12);
  border-color: rgba(26, 136, 255, 0.55);
}

.hero-send-btn {
  width: 36px;
  height: 36px;
  border-radius: 999px;
  border: none;
  background: #1F1F22;
  color: #71717A;
  font-size: 18px;
  line-height: 1;
  cursor: pointer;
  transition: all var(--transition-fast);
  flex-shrink: 0;
}

.hero-send-btn.active {
  background: #1A88FF;
  color: #FFFFFF;
}

.hero-send-btn.active:hover {
  background: #007CFF;
}

.hero-chips {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 8px;
}

.hero-chip {
  min-height: 32px;
  padding: 5px 14px;
  border-radius: 999px;
  background: transparent;
  border: 1px solid #292929;
  color: #A1A1AA;
  font-size: 12px;
  cursor: pointer;
  transition: all var(--transition-fast);
}

.hero-chip:hover {
  color: #FFFFFF;
  border-color: #3F3F46;
  background: #121212;
}

@media (max-width: 640px) {
  .hero-section {
    padding: 88px 20px 56px;
  }

  .hero-input-card {
    border-radius: 16px;
    padding: 12px;
  }

  .capability-pills {
    flex-wrap: nowrap;
    overflow-x: auto;
    scrollbar-width: none;
  }

  .capability-pills::-webkit-scrollbar {
    display: none;
  }

  .hero-chips {
    justify-content: flex-start;
    overflow-x: auto;
    flex-wrap: nowrap;
    padding-bottom: 4px;
  }
}
</style>
