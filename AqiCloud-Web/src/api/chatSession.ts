import request from "@/utils/request";

export interface ChatSessionMessage {
  isUser: boolean;
  content: string;
  timestamp?: number;
}

export interface ChatSessionItem {
  id: string;
  title: string;
  messages: ChatSessionMessage[];
  pinned: boolean;
  updatedAt: number;
}

interface JsonData<T> {
  code: number;
  data: T;
  msg?: string;
  success?: boolean;
}

/** 获取当前账号的会话书架 GET /chat/session/list */
export async function listChatSessions(): Promise<JsonData<ChatSessionItem[]>> {
  const res = await request.get("/chat/session/list");
  return res.data;
}

/** 新建或更新会话 POST /chat/session/save */
export async function saveChatSession(payload: {
  id?: string;
  title: string;
  messages: ChatSessionMessage[];
  pinned?: boolean;
}): Promise<JsonData<ChatSessionItem>> {
  const res = await request.post("/chat/session/save", payload);
  return res.data;
}

/** 置顶 / 取消置顶 POST /chat/session/pin */
export async function pinChatSession(
  id: string,
  pinned: boolean,
): Promise<JsonData<boolean>> {
  const res = await request.post("/chat/session/pin", { id, pinned });
  return res.data;
}

/** 删除会话 POST /chat/session/delete */
export async function deleteChatSession(
  id: string,
): Promise<JsonData<boolean>> {
  const res = await request.post("/chat/session/delete", { id });
  return res.data;
}
