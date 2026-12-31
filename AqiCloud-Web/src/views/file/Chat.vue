<template>
  <div class="chat-container">
    <!-- 会话书架 -->
    <aside class="session-rail" :class="{ open: railOpen }">
      <div class="rail-head">
        <span class="rail-title">{{ t("ai.sessionShelf") }}</span>
        <button type="button" class="rail-new" @click="newSession">
          ＋ {{ t("ai.newChat") }}
        </button>
      </div>
      <div class="rail-list">
        <div v-if="orderedSessions.length === 0" class="rail-empty">
          {{ t("ai.noSessions") }}
        </div>
        <div
          v-for="session in orderedSessions"
          :key="session.id"
          class="rail-item"
          :class="{ active: session.id === currentSessionId, pinned: session.pinned }"
          @click="selectSession(session.id)"
        >
          <span class="rail-item-title">{{ session.title }}</span>
          <div class="rail-item-actions">
            <button
              type="button"
              class="rail-action"
              :title="session.pinned ? t('ai.unpin') : t('ai.pin')"
              @click.stop="togglePin(session.id)"
            >
              {{ session.pinned ? "★" : "☆" }}
            </button>
            <button
              type="button"
              class="rail-action"
              :title="t('common.delete')"
              @click.stop="deleteSession(session.id)"
            >
              ×
            </button>
          </div>
        </div>
      </div>
    </aside>

    <button
      v-if="isMobileViewport"
      type="button"
      class="rail-toggle"
      @click="railOpen = !railOpen"
    >
      ☰
    </button>

    <div class="chat-main">
    <!-- 消息列表区域 -->
    <div class="message-list" ref="messageList">
      <div
        v-for="(message, index) in messages"
        :key="index"
        :class="[
          'message-item',
          message.isUser ? 'user-message' : 'assistant-message',
        ]"
      >
        <!-- 头像 -->
        <div class="avatar">
          <img
            :src="message.isUser ? userAvatar : assistantAvatar"
            alt="avatar"
          />
        </div>

        <!-- 消息内容 -->
        <div class="message-content-wrapper">
          <div class="message-content">
            <template v-if="message.isLoading">
              <LoadingDots />
            </template>
            <div v-else class="message-text" v-html="message.content"></div>
          </div>

          <!-- 时间戳 -->
          <div
            class="message-time"
            v-if="!message.isLoading && message.content"
          >
            {{ formatTime(message.timestamp) }}
          </div>
        </div>
      </div>

      <!-- 空状态提示 - 精美欢迎界面 -->
      <div v-if="messages.length === 0" class="welcome-message">
        <div class="welcome-card">
          <div class="welcome-header">
            <div class="welcome-avatar">
              <div class="avatar-ring"></div>
              <div class="avatar-inner">
                <el-icon :size="36"><ChatDotRound /></el-icon>
              </div>
            </div>
            <h3 class="welcome-title">{{ t("ai.chatAssistantTitle") }}</h3>
            <p class="welcome-subtitle">{{ t("ai.chatAssistantSubtitle") }}</p>
          </div>

          <div class="welcome-divider"></div>

          <p class="welcome-description">
            {{ t("ai.chatWelcomeDesc") }}
          </p>

          <div class="suggestions">
            <div
              v-for="(suggestion, idx) in suggestions"
              :key="idx"
              class="suggestion-card"
              @click="
                inputMessage = suggestion.text;
                sendMessage();
              "
            >
              <div class="suggestion-icon">
                <el-icon :size="24">
                  <component :is="suggestion.icon" />
                </el-icon>
              </div>
              <div class="suggestion-content">
                <span class="suggestion-text">{{ suggestion.text }}</span>
              </div>
              <div class="suggestion-arrow">→</div>
            </div>
          </div>

          <div class="welcome-footer">
            <div class="typing-indicator">
              <span class="dot"></span>
              <span class="dot"></span>
              <span class="dot"></span>
            </div>
            <span class="footer-text">{{ t("ai.alwaysReady") }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 输入区域 -->
    <div class="input-area">
      <div class="input-wrapper">
        <textarea
          v-model="inputMessage"
          :placeholder="t('ai.inputPlaceholder')"
          @keyup.enter.exact.prevent="sendMessage"
          @keydown.enter.shift.prevent="inputMessage += '\n'"
          rows="1"
          ref="textareaRef"
        ></textarea>

        <div class="input-actions">
          <div class="input-tips">
            <span class="tip-badge">{{ t("ai.enterSend") }}</span>
            <span class="tip-badge">{{ t("ai.shiftEnterNewline") }}</span>
          </div>

          <div
            class="send-btn"
            @click="sendMessage"
            :class="{ active: inputMessage.trim(), loading: isSending }"
          >
            <svg
              v-if="!isSending"
              class="icon"
              viewBox="0 0 1024 1024"
              version="1.1"
              xmlns="http://www.w3.org/2000/svg"
            >
              <path
                d="M931.4 481.3L815.9 396l0.3-0.4-604.7-249c-3.8-1.6-7.9-1.9-11.9-1l-0.3-0.7L135 171.3c-12.3 2.7-20.3 14.8-17.6 27.1 0.9 4.3 3.1 8 6.2 10.9l-0.3 0.7 155.6 130.3L492.3 436l-213.4 95.7-140.9 118c-9.7 8.1-11 22.6-2.8 32.3 3.9 4.6 9.3 7.5 15.2 8.1l0.3 0.7 63.9 26.3c4 1.6 8.1 1.9 12.1 1l0.3 0.7 201.4-83 139.3 57.4c4 1.6 8.1 1.9 12.1 0.9l0.3 0.7 63.9-26.3c12.3-2.7 20.3-14.8 17.6-27.1-0.9-4.3-3.1-8-6.2-10.9l0.3-0.7-102.8-86 389.4-174.6c11.3-5.1 16.3-18.3 11.3-29.6-2.3-4.9-6-8.6-10.8-11z"
              ></path>
            </svg>
            <div v-else class="loading-spinner"></div>
          </div>
        </div>
      </div>
    </div>
    </div>
  </div>
</template>
<script lang="ts">
import { defineComponent, ref, computed, onMounted, onUnmounted, nextTick, watch } from "vue";
import { useI18n } from "vue-i18n";
import LoadingDots from "@/components/common/LoadingDots.vue";
import { useLoginUserStore } from "@/store/user";
import { getApiUrl, API_PATHS } from "@/config/api";
import {
  listChatSessions,
  saveChatSession,
  pinChatSession,
  deleteChatSession,
  type ChatSessionItem,
} from "@/api/chatSession";
import { ElMessageBox } from "element-plus";
import { useRoute, useRouter } from "vue-router";
import userAvatar from "@/assets/assistant-avatar.png";
import assistantAvatar from "@/assets/user-avatar.png";
import {
  ChatDotRound,
  EditPen,
  Promotion,
  MagicStick,
} from "@element-plus/icons-vue";

export default defineComponent({
  name: "Chat",
  components: {
    LoadingDots,
    ChatDotRound,
    EditPen,
    Promotion,
    MagicStick,
  },
  setup() {
    const { t } = useI18n();
    const route = useRoute();
    const router = useRouter();
    const userStore = useLoginUserStore();
    const messages = ref<
      Array<{
        isUser: boolean;
        content: string;
        isLoading?: boolean;
        timestamp?: number;
      }>
    >([]);

    const inputMessage = ref("");
    const messageList = ref<HTMLElement | null>(null);
    const textareaRef = ref<HTMLTextAreaElement | null>(null);
    const isSending = ref(false);

    // 建议问题
    const suggestions = ref([
      { icon: "EditPen", text: t("ai.summarizeWork") },
      { icon: "Promotion", text: t("ai.improveEfficiency") },
      { icon: "MagicStick", text: t("ai.giveAdvice") },
    ]);

    // ===== 会话书架（本地持久化） =====
    const SESSIONS_KEY = "aidisk_chat_sessions_v1";
    const sessions = ref<
      Array<{
        id: string;
        title: string;
        messages: Array<{
          isUser: boolean;
          content: string;
          isLoading?: boolean;
          timestamp?: number;
        }>;
        updatedAt: number;
        pinned: boolean;
      }>
    >([]);
    const currentSessionId = ref("");
    const railOpen = ref(false);
    const isMobileViewport = ref(window.innerWidth <= 768);

    const orderedSessions = computed(() =>
      [...sessions.value].sort(
        (a, b) =>
          Number(b.pinned) - Number(a.pinned) || b.updatedAt - a.updatedAt,
      ),
    );

    const persistSessions = () => {
      try {
        const snapshot = sessions.value.map((s) => ({
          ...s,
          messages: s.messages.map((m) => ({
            isUser: m.isUser,
            content: m.content,
            timestamp: m.timestamp,
          })),
        }));
        localStorage.setItem(SESSIONS_KEY, JSON.stringify(snapshot));
      } catch {
        /* ignore quota errors */
      }
    };

    const normalizeRemoteSession = (item: ChatSessionItem) => ({
      id: item.id,
      title: item.title || "新对话",
      messages: Array.isArray(item.messages)
        ? item.messages.map((m) => ({
            isUser: !!m.isUser,
            content: m.content || "",
            timestamp: m.timestamp,
          }))
        : [],
      updatedAt: item.updatedAt || Date.now(),
      pinned: !!item.pinned,
    });

    const loadSessions = async () => {
      if (userStore.token) {
        try {
          const resp = await listChatSessions();
          if (resp && resp.code === 0 && Array.isArray(resp.data)) {
            sessions.value = resp.data.map(normalizeRemoteSession);
            persistSessions();
            return;
          }
        } catch (e) {
          console.error("Load chat sessions failed:", e);
        }
      }
      try {
        const raw = localStorage.getItem(SESSIONS_KEY);
        const parsed = raw ? JSON.parse(raw) : [];
        if (Array.isArray(parsed)) sessions.value = parsed;
      } catch {
        sessions.value = [];
      }
    };

    const applyLocalSessionSync = (now: number) => {
      if (!currentSessionId.value) {
        currentSessionId.value = `s_${now}_${Math.random().toString(36).slice(2, 7)}`;
        sessions.value.unshift({
          id: currentSessionId.value,
          title:
            (
              messages.value.find((m) => m.isUser)?.content || "新对话"
            ).slice(0, 24),
          messages: [],
          updatedAt: now,
          pinned: false,
        });
      }
      const session = sessions.value.find(
        (s) => s.id === currentSessionId.value,
      );
      if (!session) return;
      session.messages = messages.value.map((m) => ({
        isUser: m.isUser,
        content: m.content,
        timestamp: m.timestamp,
      }));
      session.updatedAt = now;
    };

    const syncCurrentSession = async () => {
      if (!messages.value.length) return;
      const now = Date.now();
      const payloadMessages = messages.value.map((m) => ({
        isUser: m.isUser,
        content: m.content,
        timestamp: m.timestamp,
      }));
      const title = (
        messages.value.find((m) => m.isUser)?.content || "新对话"
      )
        .replace(/\s+/g, " ")
        .trim()
        .slice(0, 24);

      if (userStore.token) {
        const savingId = currentSessionId.value;
        const existing = savingId
          ? sessions.value.find((s) => s.id === savingId)
          : undefined;
        try {
          const resp = await saveChatSession({
            id: savingId || undefined,
            title: existing?.title || title,
            messages: payloadMessages,
            pinned: existing?.pinned ?? false,
          });
          if (resp && resp.code === 0 && resp.data && resp.data.id) {
            const saved = normalizeRemoteSession(resp.data);
            const savedId = saved.id;
            if (!savingId) {
              if (!currentSessionId.value) currentSessionId.value = savedId;
              if (!sessions.value.some((s) => s.id === savedId)) {
                sessions.value.unshift(saved);
              }
            } else {
              const target = sessions.value.find((s) => s.id === savedId);
              if (target) {
                target.title = saved.title;
                target.messages = payloadMessages;
                target.updatedAt = saved.updatedAt;
              }
            }
            persistSessions();
            return;
          }
        } catch (e) {
          console.error("Save chat session failed:", e);
        }
      }
      applyLocalSessionSync(now);
      persistSessions();
    };

    let suppressNextSessionSave = false;
    let sessionSaveTimer: number | undefined;
    watch(
      messages,
      () => {
        if (suppressNextSessionSave) {
          suppressNextSessionSave = false;
          return;
        }
        if (sessionSaveTimer) window.clearTimeout(sessionSaveTimer);
        sessionSaveTimer = window.setTimeout(() => {
          void syncCurrentSession();
        }, 400);
      },
      { deep: true },
    );

    const newSession = () => {
      suppressNextSessionSave = true;
      currentSessionId.value = "";
      messages.value = [];
      railOpen.value = false;
    };

    const selectSession = (id: string) => {
      const target = sessions.value.find((s) => s.id === id);
      if (!target) return;
      suppressNextSessionSave = true;
      currentSessionId.value = target.id;
      messages.value = target.messages.map((m) => ({ ...m, isLoading: false }));
      railOpen.value = false;
      nextTick(() => scrollToBottom());
    };

    const togglePin = async (id: string) => {
      const session = sessions.value.find((s) => s.id === id);
      if (!session) return;
      const nextPinned = !session.pinned;
      session.pinned = nextPinned;
      persistSessions();
      if (userStore.token) {
        try {
          const resp = await pinChatSession(id, nextPinned);
          if (!resp || resp.code !== 0) {
            session.pinned = !nextPinned;
            persistSessions();
          }
        } catch {
          session.pinned = !nextPinned;
          persistSessions();
        }
      }
    };

    const deleteSession = async (id: string) => {
      const snapshot = sessions.value.map((s) => ({
        ...s,
        messages: s.messages.map((m) => ({ ...m })),
      }));
      sessions.value = sessions.value.filter((s) => s.id !== id);
      if (currentSessionId.value === id) {
        currentSessionId.value = "";
        suppressNextSessionSave = true;
        messages.value = [];
      }
      persistSessions();
      if (userStore.token) {
        try {
          const resp = await deleteChatSession(id);
          if (!resp || resp.code !== 0) {
            sessions.value = snapshot;
            persistSessions();
          }
        } catch {
          sessions.value = snapshot;
          persistSessions();
        }
      }
    };

    const handleViewportResize = () => {
      isMobileViewport.value = window.innerWidth <= 768;
    };

    const scrollToBottom = () => {
      if (messageList.value) {
        messageList.value.scrollTop = messageList.value.scrollHeight;
      }
    };

    // 格式化时间
    const formatTime = (timestamp?: number) => {
      if (!timestamp) return "";
      const date = new Date(timestamp);
      const hours = date.getHours().toString().padStart(2, "0");
      const minutes = date.getMinutes().toString().padStart(2, "0");
      return `${hours}:${minutes}`;
    };

    // 自动调整文本框高度
    watch(inputMessage, () => {
      if (textareaRef.value) {
        textareaRef.value.style.height = "auto";
        textareaRef.value.style.height =
          Math.min(textareaRef.value.scrollHeight, 120) + "px";
      }
    });

    const processStreamResponse = async (response: Response) => {
      const reader = response.body?.getReader();
      if (!reader) return;

      const currentMessageIndex = messages.value.length - 1;
      const decoder = new TextDecoder();

      try {
        while (true) {
          const { done, value } = await reader.read();
          if (done) break;

          const chunk = decoder.decode(value, { stream: true });
          const lines = chunk.split("\n");

          for (const line of lines) {
            if (line.trim() === "" || line.trim() === "data: [DONE]") continue;

            try {
              const jsonStr = line.replace(/^data: /, "").trim();
              if (!jsonStr) continue;

              const jsonData = JSON.parse(jsonStr);
              if (jsonData.code === 0 && jsonData.data) {
                messages.value[currentMessageIndex].isLoading = false;
                messages.value[currentMessageIndex].content += jsonData.data;

                await nextTick(() => {
                  scrollToBottom();
                });
              }
            } catch (e) {
              console.error("Error parsing JSON:", e);
            }
          }
        }
      } catch (error) {
        console.error("Stream reading error:", error);
        messages.value[currentMessageIndex].content = "[读取数据时发生错误]";
      } finally {
        messages.value[currentMessageIndex].isLoading = false;
        messages.value[currentMessageIndex].timestamp = Date.now();
        isSending.value = false;
        scrollToBottom();
      }
    };

    const sendMessage = async () => {
      if (!inputMessage.value.trim() || isSending.value) return;

      if (!userStore.token) {
        userStore.pendingGuestMessage = inputMessage.value;
        userStore.pendingGuestPath = route.path;
        ElMessageBox.confirm(
          "登录后即可发送 AI 对话并保存历史记录，是否现在登录？",
          "需要登录",
          {
            confirmButtonText: "去登录",
            cancelButtonText: "稍后再说",
            type: "info",
          },
        )
          .then(() => {
            router.push({
              path: "/user/login",
              query: { redirect: route.fullPath },
            });
          })
          .catch(() => {});
        return;
      }

      const userMessage = inputMessage.value;
      messages.value.push({
        isUser: true,
        content: userMessage,
        timestamp: Date.now(),
      });
      messages.value.push({
        isUser: false,
        content: "",
        isLoading: true,
        timestamp: Date.now(),
      });
      inputMessage.value = "";

      // 重置文本框高度
      if (textareaRef.value) {
        textareaRef.value.style.height = "auto";
      }

      scrollToBottom();

      try {
        isSending.value = true;
        const response = await fetch(getApiUrl(API_PATHS.CHAT), {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            token: useLoginUserStore().token || "",
          },
          body: JSON.stringify({
            message: userMessage,
          }),
        });

        if (!response.ok) {
          const errorText = await response.text();
          throw new Error(
            `Server responded with ${response.status}: ${errorText}`,
          );
        }

        await processStreamResponse(response);
      } catch (error) {
        console.error("Send message error:", error);
        messages.value.pop();
        messages.value.push({
          isUser: false,
          content: "抱歉，发生了错误，请稍后重试。",
          isLoading: false,
          timestamp: Date.now(),
        });
        isSending.value = false;
      }
      scrollToBottom();
    };

    let vvHandler: (() => void) | null = null;
    let vv: VisualViewport | null = null;

    onMounted(() => {
      scrollToBottom();
      void loadSessions();
      handleViewportResize();
      window.addEventListener("resize", handleViewportResize);
      // 接收首页/游客暂存的问题：已登录自动发送，未登录弹出登录引导
      if (
        userStore.pendingGuestMessage &&
        userStore.pendingGuestPath === route.path
      ) {
        const pending = userStore.pendingGuestMessage;
        userStore.pendingGuestMessage = "";
        userStore.pendingGuestPath = "";
        inputMessage.value = pending;
        nextTick(() => sendMessage());
      }
      // 仅桌面端自动聚焦，避免移动端进入页面即弹出软键盘
      if (textareaRef.value && window.innerWidth > 768) {
        textareaRef.value.focus();
      }

      // 移动端虚拟键盘适配（卸载时移除监听）
      if (window.visualViewport) {
        vv = window.visualViewport;
        vvHandler = () => {
          const chatContainer = document.querySelector(
            ".chat-container",
          ) as HTMLElement | null;
          if (chatContainer && vv) {
            chatContainer.style.height = vv.height + "px";
          }
          scrollToBottom();
        };
        vv.addEventListener("resize", vvHandler);
        vv.addEventListener("scroll", vvHandler);
      }
    });

    onUnmounted(() => {
      window.removeEventListener("resize", handleViewportResize);
      if (vv && vvHandler) {
        vv.removeEventListener("resize", vvHandler);
        vv.removeEventListener("scroll", vvHandler);
      }
    });

    return {
      t,
      messages,
      inputMessage,
      messageList,
      textareaRef,
      sendMessage,
      userAvatar,
      assistantAvatar,
      isSending,
      suggestions,
      formatTime,
      sessions,
      orderedSessions,
      currentSessionId,
      railOpen,
      isMobileViewport,
      newSession,
      selectSession,
      togglePin,
      deleteSession,
    };
  },
});
</script>

<style scoped>
.chat-container {
  display: flex;
  height: 100%;
  min-height: 0;
  background: #000000;
  position: relative;
  overflow: hidden;
}

.chat-main {
  flex: 1;
  min-width: 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

/* ===== 会话书架 ===== */
.session-rail {
  width: 240px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background: #000000;
  border-right: 1px solid #292929;
  padding: 12px 8px;
  min-height: 0;
}

.rail-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4px 8px 12px;
  gap: 8px;
}

.rail-title {
  font-size: 12px;
  font-weight: 600;
  color: #71717A;
  letter-spacing: 0.04em;
  text-transform: uppercase;
}

.rail-new {
  min-height: 28px;
  padding: 4px 10px;
  border-radius: 8px;
  border: 1px solid #292929;
  background: #121212;
  color: #E4E4E7;
  font-size: 12px;
  cursor: pointer;
  transition: all var(--transition-fast);
  white-space: nowrap;
}

.rail-new:hover {
  border-color: #3F3F46;
  color: #FFFFFF;
}

.rail-list {
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.rail-empty {
  padding: 12px 8px;
  color: #71717A;
  font-size: 12px;
}

.rail-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 10px;
  border-radius: 8px;
  color: #A1A1AA;
  font-size: 13px;
  cursor: pointer;
  transition: background var(--transition-fast), color var(--transition-fast);
}

.rail-item:hover {
  background: #1F1F1F;
  color: #FFFFFF;
}

.rail-item.active {
  background: rgba(26, 136, 255, 0.12);
  color: #FFFFFF;
}

.rail-item-title {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.rail-item-actions {
  display: flex;
  gap: 2px;
  opacity: 0;
  transition: opacity var(--transition-fast);
}

.rail-item:hover .rail-item-actions,
.rail-item.active .rail-item-actions {
  opacity: 1;
}

.rail-action {
  width: 22px;
  height: 22px;
  min-width: 22px;
  min-height: 22px;
  padding: 0;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: #71717A;
  font-size: 13px;
  line-height: 1;
  cursor: pointer;
  transition: all var(--transition-fast);
}

.rail-action:hover {
  background: #292929;
  color: #FFFFFF;
}

.rail-toggle {
  display: none;
}

@media (max-width: 768px) {
  .session-rail {
    position: absolute;
    top: 0;
    bottom: 0;
    left: 0;
    z-index: 30;
    transform: translateX(-100%);
    transition: transform var(--transition-base);
    box-shadow: 8px 0 24px rgba(0, 0, 0, 0.5);
  }

  .session-rail.open {
    transform: translateX(0);
  }

  .rail-toggle {
    display: flex;
    align-items: center;
    justify-content: center;
    position: absolute;
    top: 10px;
    left: 10px;
    z-index: 31;
    width: 36px;
    height: 36px;
    border-radius: 10px;
    border: 1px solid #292929;
    background: #121212;
    color: #E4E4E7;
    font-size: 16px;
    cursor: pointer;
  }
}

/* 消息列表 */
.message-list {
  flex: 1;
  overflow-y: auto;
  padding: var(--ds-spacing-4);
  display: flex;
  flex-direction: column;
  gap: var(--ds-spacing-4);
}

/* 消息项 */
.message-item {
  display: flex;
  gap: var(--ds-spacing-3);
  max-width: 75%;
  animation: fadeInUp 0.4s var(--motion-ease-in-out);
}

.message-item.user-message {
  margin-left: auto;
  flex-direction: row-reverse;
}

.message-item.assistant-message {
  margin-right: auto;
}

/* 头像 */
.avatar {
  width: 44px;
  height: 44px;
  border-radius: 50%;
  overflow: hidden;
  flex-shrink: 0;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
  border: 2px solid rgba(26, 136, 255, 0.25);
  transition: transform 0.3s ease;
}

.avatar:hover {
  transform: scale(1.05);
}

.avatar img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

/* 消息内容包裹器 */
.message-content-wrapper {
  display: flex;
  flex-direction: column;
  gap: var(--ds-spacing-1);
}

/* 消息内容 */
.message-content {
  padding: 14px 20px;
  border-radius: 20px;
  font-size: 15px;
  line-height: 1.7;
  word-break: break-word;
  min-height: 44px;
  max-width: 100%;
  position: relative;
  transition: all 0.3s ease;
}

/* 用户消息 - 金色渐变气泡（HOK设计） */
.message-item.user-message .message-content {
  background: linear-gradient(135deg, #00a1ff 0%, #1a88ff 100%);
  color: #000000;
  font-weight: 500;
  box-shadow:
    0 8px 24px rgba(26, 136, 255, 0.25),
    0 2px 4px rgba(0, 0, 0, 0.3);
  border-bottom-right-radius: 6px;
}

.message-item.user-message .message-content:hover {
  box-shadow:
    0 12px 32px rgba(26, 136, 255, 0.35),
    0 4px 8px rgba(0, 0, 0, 0.25);
  transform: translateY(-1px);
}

/* AI 消息 - 暗色毛玻璃气泡（HOK设计） */
.message-item.assistant-message .message-content {
  background: rgba(20, 22, 45, 0.85);
  color: #E4E4E7;
  box-shadow:
    0 4px 16px rgba(0, 0, 0, 0.3),
    0 1px 3px rgba(0, 0, 0, 0.2),
    inset 0 1px 0 rgba(26, 136, 255, 0.1);
  border-bottom-left-radius: 6px;
  -webkit-backdrop-filter: blur(16px);
  backdrop-filter: blur(16px);
  border: 1px solid rgba(26, 136, 255, 0.15);
}

.message-item.assistant-message .message-content:hover {
  box-shadow:
    0 8px 24px rgba(0, 0, 0, 0.4),
    0 2px 6px rgba(0, 0, 0, 0.25),
    inset 0 1px 0 rgba(26, 136, 255, 0.15);
  transform: translateY(-1px);
  border-color: rgba(26, 136, 255, 0.25);
}

/* 消息文本 */
.message-text {
  white-space: pre-wrap;
}

/* 时间戳 */
.message-time {
  font-size: 11px;
  color: rgba(255, 255, 255, 0.6);
  font-weight: 500;
  padding: 0 4px;
}

.message-item.assistant-message .message-time {
  color: rgba(255, 255, 255, 0.3);
}

/* 欢迎消息 - 暗色设计 */
.welcome-message {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100%;
  padding: var(--ds-spacing-6);
  animation: fadeIn 0.6s ease-out;
}

.welcome-card {
  background: #121212;
  border-radius: 16px;
  padding: var(--ds-spacing-8);
  max-width: 560px;
  width: 100%;
  border: 1px solid #292929;
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.4);
  animation: slideUp 0.4s var(--transition-base);
}

.welcome-header {
  text-align: center;
  margin-bottom: var(--ds-spacing-6);
}

.welcome-avatar {
  position: relative;
  width: 80px;
  height: 80px;
  margin: 0 auto var(--ds-spacing-4);
}

.avatar-ring {
  position: absolute;
  inset: 0;
  border-radius: 50%;
  background: linear-gradient(135deg, #1a88ff 0%, #00a1ff 50%, #0066cc 100%);
  animation: rotate 3s linear infinite;
}

.avatar-ring::before {
  content: "";
  position: absolute;
  inset: 3px;
  border-radius: 50%;
  background: #0f1125;
}

.avatar-inner {
  position: absolute;
  inset: 6px;
  border-radius: 50%;
  background: linear-gradient(135deg, #00a1ff 0%, #0066cc 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  color: #000000;
  font-size: 36px;
  animation: bounce 2s ease-in-out infinite;
}

.welcome-title {
  font-size: 28px;
  font-weight: 700;
  background: linear-gradient(135deg, #1a88ff 0%, #A0DAF7 50%, #00a1ff 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
  margin-bottom: var(--ds-spacing-2);
  text-shadow: 0 2px 10px rgba(26, 136, 255, 0.3);
}

.welcome-subtitle {
  font-size: var(--text-base);
  color: #A1A1AA;
  font-weight: 500;
}

.welcome-divider {
  height: 1px;
  background: linear-gradient(
    90deg,
    transparent,
    rgba(26, 136, 255, 0.2),
    transparent
  );
  margin: var(--ds-spacing-6) 0;
}

.welcome-description {
  font-size: var(--text-base);
  color: #A1A1AA;
  text-align: center;
  margin-bottom: var(--ds-spacing-5);
  font-weight: 500;
}

.suggestions {
  display: flex;
  flex-direction: column;
  gap: var(--ds-spacing-3);
  margin-bottom: var(--ds-spacing-6);
}

.suggestion-card {
  display: flex;
  align-items: center;
  gap: var(--ds-spacing-4);
  padding: var(--ds-spacing-4);
  background: rgba(20, 22, 40, 0.5);
  border-radius: 16px;
  border: 1px solid rgba(26, 136, 255, 0.1);
  cursor: pointer;
  transition: all 0.3s var(--motion-ease-in-out);
}

.suggestion-card:hover {
  background: rgba(30, 32, 55, 0.7);
  border-color: rgba(26, 136, 255, 0.25);
  box-shadow: 0 8px 24px rgba(26, 136, 255, 0.12);
  transform: translateY(-2px);
}

.suggestion-icon {
  width: 48px;
  height: 48px;
  background: linear-gradient(135deg, #00a1ff 0%, #0066cc 100%);
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #000000;
  flex-shrink: 0;
  box-shadow: 0 4px 12px rgba(26, 136, 255, 0.25);
}

.suggestion-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.suggestion-text {
  font-size: var(--text-base);
  font-weight: 600;
  color: #E4E4E7;
}

.suggestion-arrow {
  width: 32px;
  height: 32px;
  background: rgba(26, 136, 255, 0.1);
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #1a88ff;
  font-weight: 600;
  transition: all 0.3s ease;
}

.suggestion-card:hover .suggestion-arrow {
  background: linear-gradient(135deg, #1a88ff 0%, #00a1ff 100%);
  color: #000000;
  transform: translateX(4px);
}

.welcome-footer {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--ds-spacing-3);
  padding-top: var(--ds-spacing-4);
  border-top: 1px solid rgba(26, 136, 255, 0.15);
}

.typing-indicator {
  display: flex;
  gap: 4px;
}

.typing-indicator .dot {
  width: 6px;
  height: 6px;
  background: linear-gradient(135deg, #1a88ff 0%, #00a1ff 100%);
  border-radius: 50%;
  animation: typing 1.4s ease-in-out infinite;
}

.typing-indicator .dot:nth-child(1) {
  animation-delay: 0s;
}
.typing-indicator .dot:nth-child(2) {
  animation-delay: 0.2s;
}
.typing-indicator .dot:nth-child(3) {
  animation-delay: 0.4s;
}

.footer-text {
  font-size: var(--ds-text-size-sm);
  color: #A1A1AA;
}

/* 输入区域 - HOK暗黑史诗风格 */
.input-area {
  padding: var(--ds-spacing-4) var(--ds-spacing-6);
  background: #000000;
  border-top: 1px solid #292929;
  position: relative;
}

.input-area::before {
  display: none;
}

.input-wrapper {
  position: relative;
  max-width: 760px;
  margin: 0 auto;
  background: #121212;
  border-radius: 16px;
  border: 1px solid #292929;
  padding: var(--ds-spacing-3) var(--ds-spacing-16) var(--ds-spacing-3)
    var(--ds-spacing-5);
  transition: all 250ms var(--motion-ease-in-out);
  display: flex;
  flex-direction: column;
  gap: var(--ds-spacing-3);
}

.input-wrapper:hover {
  border-color: rgba(26, 136, 255, 0.2);
  background: rgba(25, 28, 48, 0.75);
}

.input-wrapper:focus-within {
  border-color: rgba(26, 136, 255, 0.4);
  background: rgba(25, 28, 48, 0.8);
  box-shadow: 0 0 0 4px rgba(26, 136, 255, 0.06);
}

.input-wrapper textarea {
  width: 100%;
  border: none;
  background: transparent;
  resize: none;
  outline: none;
  font-size: 15px;
  line-height: 1.7;
  max-height: 140px;
  min-height: 24px;
  overflow-y: auto;
  font-family: inherit;
  color: #E4E4E7;
}

.input-wrapper textarea::placeholder {
  color: #5a5a6e;
  font-size: 14px;
}

.input-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.input-tips {
  display: flex;
  gap: var(--ds-spacing-2);
}

.tip-badge {
  font-size: 11px;
  color: #00a1ff;
  background: rgba(26, 136, 255, 0.08);
  border: 1px solid rgba(26, 136, 255, 0.15);
  padding: 3px 10px;
  border-radius: 6px;
  font-weight: 500;
  transition: all 0.2s ease;
}

.tip-badge:hover {
  background: rgba(26, 136, 255, 0.15);
  transform: translateY(-1px);
}

/* 发送按钮 - HOK暗黑史诗风格 */
.send-btn {
  position: absolute;
  right: 12px;
  bottom: 12px;
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  border-radius: 12px;
  background: rgba(30, 32, 55, 0.8);
  border: 1px solid rgba(26, 136, 255, 0.1);
  transition: all 0.3s var(--motion-ease-in-out);
  flex-shrink: 0;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.3);
}

.send-btn svg {
  width: 18px;
  height: 18px;
  fill: #6b6b78;
  transition: all 0.3s ease;
}

.send-btn.active {
  background: linear-gradient(135deg, #00a1ff 0%, #1a88ff 100%);
  border-color: transparent;
  box-shadow: 0 4px 15px rgba(26, 136, 255, 0.35);
}

.send-btn.active svg {
  fill: #000000;
  transform: translateX(1px);
}

.send-btn:hover:not(.loading) {
  transform: scale(1.05);
}

.send-btn.active:hover:not(.loading) {
  transform: scale(1.05) translateY(-2px);
  box-shadow: 0 6px 20px rgba(26, 136, 255, 0.45);
}

.send-btn:active:not(.loading) {
  transform: scale(0.95);
}

.send-btn:disabled {
  cursor: not-allowed;
  opacity: 0.6;
}

.loading-spinner {
  width: 18px;
  height: 18px;
  border: 2px solid rgba(10, 10, 26, 0.3);
  border-top-color: #000000;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

/* 动画 */
@keyframes fadeInUp {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes fadeIn {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}

@keyframes slideUp {
  from {
    opacity: 0;
    transform: translateY(30px) scale(0.95);
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

@keyframes bounce {
  0%,
  100% {
    transform: translateY(0);
  }
  50% {
    transform: translateY(-8px);
  }
}

@keyframes rotate {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

@keyframes typing {
  0%,
  60%,
  100% {
    transform: translateY(0);
    opacity: 1;
  }
  30% {
    transform: translateY(-6px);
    opacity: 0.5;
  }
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

/* 响应式 */
@media (max-width: 768px) {
  .message-item {
    max-width: 90%;
  }

  .input-area {
    padding: var(--ds-spacing-3) var(--ds-spacing-4);
  }

  .input-wrapper {
    padding: 14px 60px 14px 16px;
    border-radius: 16px;
  }

  .send-btn {
    width: 40px;
    height: 40px;
    right: 10px;
    bottom: 10px;
    border-radius: 12px;
  }

  .send-icon {
    width: 18px;
    height: 18px;
  }

  .welcome-card {
    padding: var(--ds-spacing-5);
    border-radius: 20px;
  }

  .welcome-avatar {
    width: 64px;
    height: 64px;
  }

  .avatar-inner {
    font-size: 28px;
  }

  .welcome-title {
    font-size: 22px;
  }

  .suggestion-card {
    padding: var(--ds-spacing-3);
  }

  .suggestion-icon {
    width: 40px;
    height: 40px;
    font-size: 20px;
  }
}

@media (max-width: 640px) {
  .input-tips {
    display: none;
  }

  .input-wrapper {
    padding: 12px 50px 12px 14px;
  }

  .send-btn {
    width: 36px;
    height: 36px;
    right: 8px;
    bottom: 8px;
  }

  .send-icon {
    width: 16px;
    height: 16px;
  }

  /* 虚拟键盘弹起时固定底部输入区 */
  .input-area {
    position: fixed;
    bottom: 0;
    left: 0;
    right: 0;
    z-index: 100;
    padding-bottom: env(safe-area-inset-bottom, 0px);
  }

  .message-item .avatar {
    width: 36px;
    height: 36px;
  }

  .message-content {
    padding: 10px 14px;
    font-size: 14px;
  }
}
</style>
