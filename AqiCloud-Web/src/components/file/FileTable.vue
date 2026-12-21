<template>
  <div class="file-table-wrapper">
    <el-table
      :key="isMobile ? 'mobile' : 'desktop'"
      :data="fileList"
      style="width: 100%"
      @selection-change="handleSelectionChange"
      :row-class-name="tableRowClassName"
      class="file-table"
    >
      <el-table-column
        type="selection"
        :width="isMobile ? 44 : 55"
        class-name="selection-col"
      />
      <el-table-column
        prop="fileName"
        :label="t('file.name')"
        :min-width="isMobile ? 120 : 200"
      >
        <template #default="scope">
          <div
            class="file-name"
            @click="handleFileClick(scope.row)"
            @contextmenu.prevent="handleContextMenu($event, scope.row)"
          >
            <DSFileIcon
              :fileSuffix="scope.row.fileSuffix"
              :isFolder="
                scope.row.fileType === 'folder' || scope.row.fileType === 'DIR'
              "
              size="medium"
            />
            <span class="file-name-text">{{ scope.row.fileName }}</span>
          </div>
        </template>
      </el-table-column>
      <el-table-column
        v-if="!isMobile"
        prop="fileType"
        :label="t('file.type')"
        width="100"
        class-name="type-col"
      >
        <template #default="scope">
          {{ getFileTypeName(scope.row.fileType) }}
        </template>
      </el-table-column>
      <el-table-column
        prop="fileSize"
        :label="t('file.size')"
        :width="isMobile ? 72 : 100"
        align="right"
        class-name="size-col"
      >
        <template #default="scope">
          {{ formatFileSize(scope.row.fileSize) }}
        </template>
      </el-table-column>
      <el-table-column
        v-if="!isMobile"
        prop="gmtModified"
        :label="t('file.updateTime')"
        width="160"
        align="right"
        class-name="date-col"
      >
        <template #default="scope">
          {{ formatDateTime(scope.row.gmtModified) }}
        </template>
      </el-table-column>
      <el-table-column
        v-if="isMobile"
        width="44"
        align="center"
        class-name="actions-col"
      >
        <template #default="scope">
          <button
            class="mobile-more-btn"
            type="button"
            aria-label="更多操作"
            @click.stop="handleContextMenu($event, scope.row)"
          >
            ⋯
          </button>
        </template>
      </el-table-column>
    </el-table>
  </div>

  <ContextMenu
    v-model:visible="showContextMenu"
    :x="contextMenuPosition.x"
    :y="contextMenuPosition.y"
    @action="handleContextMenuAction"
  />
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from "vue";
import { useI18n } from "vue-i18n";
import { DSFileIcon } from "@/components/design-system";
import {
  formatFileSize,
  formatDateTime,
  getFileTypeName,
} from "@/utils/format";
import ContextMenu from "./ContextMenu.vue";

const { t } = useI18n();

/**
 * FileTable 组件
 * 以表格形式展示文件列表，支持选择、右键菜单等操作
 */

const props = defineProps<{
  fileList: API.FileDTO[];
  currentPath?: string;
}>();

const emit = defineEmits<{
  fileClick: [file: API.FileDTO];
  selectionChange: [selection: API.FileDTO[]];
  openRenameDialog: [file: API.FileDTO];
  moveFile: [files: API.FileDTO[], currentPath: string];
  deleteFile: [file: API.FileDTO];
  shareFiles: [files: API.FileDTO[]];
  openFileInfo: [file: API.FileDTO];
  copyFile: [files: API.FileDTO[], currentPath: string];
}>();

// 移动端断点（与全局移动端样式一致：≤768px）
const isMobile = ref(window.innerWidth <= 768);
const handleResize = (): void => {
  isMobile.value = window.innerWidth <= 768;
};
onMounted(() => {
  window.addEventListener("resize", handleResize);
});
onUnmounted(() => {
  window.removeEventListener("resize", handleResize);
});

// 右键菜单相关状态
const showContextMenu = ref(false);
const contextMenuPosition = ref({ x: 0, y: 0 });
const selectedFile = ref<API.FileDTO | null>(null);

/**
 * 处理右键菜单事件
 * @param event - 鼠标事件
 * @param file - 当前操作的文件对象
 */
const handleContextMenu = (event: MouseEvent, file: API.FileDTO): void => {
  event.preventDefault();
  showContextMenu.value = true;
  contextMenuPosition.value = { x: event.clientX, y: event.clientY };
  selectedFile.value = file;
};

/**
 * 处理右键菜单选项点击
 * @param action - 操作类型：'view'|'move'|'share'|'rename'|'info'|'delete'|'copy'
 */
const handleContextMenuAction = (action: string): void => {
  if (!selectedFile.value) return;

  switch (action) {
    case "view":
      handleFileClick(selectedFile.value);
      break;
    case "copy":
      emit("copyFile", [selectedFile.value], props.currentPath || "/");
      break;
    case "move":
      emit("moveFile", [selectedFile.value], props.currentPath || "/");
      break;
    case "share":
      emit("shareFiles", [selectedFile.value]);
      break;
    case "rename":
      emit("openRenameDialog", selectedFile.value);
      break;
    case "info":
      emit("openFileInfo", selectedFile.value);
      break;
    case "delete":
      emit("deleteFile", selectedFile.value);
      break;
  }
};

/**
 * 处理文件点击事件
 * @param file - 被点击的文件对象
 */
const handleFileClick = (file: API.FileDTO): void => {
  emit("fileClick", file);
};

/**
 * 处理表格选择变化事件
 * @param selection - 当前选中的文件列表
 */
const handleSelectionChange = (selection: API.FileDTO[]): void => {
  emit("selectionChange", selection);
};

/**
 * 设置表格行的类名
 * @returns 自定义行类名
 */
const tableRowClassName = (): string => {
  return "custom-row";
};
</script>

<style scoped>
.file-table-wrapper {
  width: 100%;
  overflow-x: auto;
}

.file-table {
  min-width: 600px;
}

.file-name {
  display: flex;
  align-items: center;
  cursor: pointer;
  transition: color 0.3s;
}

.file-name:hover .file-name-text {
  text-decoration: underline;
  color: #d4a853;
}

.file-icon {
  width: 28px;
  height: 28px;
  margin-right: 14px;
  object-fit: contain;
}

.file-name-text {
  font-size: 18px;
  color: var(--color-text-primary, #f8fafc);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition: color 0.2s ease;
}

/* ===== 自定义暗色复选框 (HOK设计) ===== */
::v-deep(.el-checkbox) {
  --el-checkbox-input-width: 18px;
  --el-checkbox-input-height: 18px;
}

::v-deep(.el-checkbox__inner) {
  width: 18px;
  height: 18px;
  border-radius: 5px;
  border: 2px solid rgba(255, 255, 255, 0.15);
  background: rgba(255, 255, 255, 0.04);
  transition: all 0.2s ease;
}

::v-deep(.el-checkbox__inner:hover) {
  border-color: rgba(212, 168, 83, 0.5);
  box-shadow: 0 0 0 3px rgba(212, 168, 83, 0.08);
}

::v-deep(.el-checkbox.is-checked .el-checkbox__inner) {
  background: linear-gradient(135deg, #c9a96e 0%, #d4a853 100%);
  border-color: transparent;
  box-shadow: 0 2px 8px rgba(212, 168, 83, 0.3);
}

::v-deep(.el-checkbox.is-checked .el-checkbox__inner::after) {
  border-color: white;
  border-width: 2px;
  height: 9px;
  left: 5px;
  top: 1px;
  width: 5px;
}

::v-deep(.el-checkbox__input.is-indeterminate .el-checkbox__inner) {
  background: rgba(212, 168, 83, 0.3);
  border-color: rgba(212, 168, 83, 0.5);
}

/* Selection column background */
::v-deep(.selection-col) {
  background: transparent !important;
}

::v-deep(.el-table .cell) {
  padding-left: 8px;
  padding-right: 8px;
}

::v-deep(.custom-row) {
  height: 54px;
}

::v-deep(.el-table__header) th {
  font-size: 15px;
  font-weight: bold;
  background-color: rgba(20, 22, 40, 0.9) !important;
  color: #e8d5b0;
  padding: 14px 0;
  border-bottom: 1px solid rgba(212, 168, 83, 0.15);
}

::v-deep(.el-table__body) td {
  padding: 14px 0;
  font-size: 14px;
  border-bottom-color: rgba(212, 168, 83, 0.06);
}

::v-deep(.el-table--enable-row-hover .el-table__body tr:hover > td) {
  background-color: rgba(212, 168, 83, 0.06) !important;
}

::v-deep(.el-table) {
  background-color: transparent !important;
  --el-table-bg-color: transparent;
  --el-table-tr-bg-color: transparent;
}

::v-deep(.el-table__body tr) {
  background-color: transparent !important;
}

::v-deep(.el-table td.el-table__cell),
::v-deep(.el-table th.el-table__cell) {
  background-color: transparent !important;
  color: #b8b0a0;
}

::v-deep(.el-table th.el-table__cell) {
  color: #e8d5b0;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.03em;
  font-size: 13px;
}

::v-deep(.el-checkbox__inner) {
  width: 18px;
  height: 18px;
}

/* 移动端适配 */
@media (max-width: 768px) {
  .file-table-wrapper {
    overflow-x: hidden;
    -webkit-overflow-scrolling: touch;
  }

  .file-table {
    min-width: 100%;
  }

  /* 选择框列（含 44px 触控热区） */
  ::v-deep(.selection-col) {
    width: 44px !important;
    min-width: 44px !important;
  }

  .mobile-more-btn {
    width: 44px;
    height: 44px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    background: transparent;
    border: none;
    color: #d4a853;
    font-size: 22px;
    line-height: 1;
    cursor: pointer;
    padding: 0;
  }

  .mobile-more-btn:active {
    opacity: 0.7;
  }

  ::v-deep(.selection-col) .el-checkbox {
    margin: 0;
  }

  /* 文件名列占据主要空间 */
  ::v-deep(.el-table__body) td:nth-child(2) {
    min-width: auto;
    max-width: none;
  }

  /* 类型/日期列在移动端不渲染，大小列宽度由组件 prop 控制 */

  .file-name {
    min-width: 0;
  }

  .file-name-text {
    font-size: 14px;
    max-width: none;
    flex: 1;
    min-width: 0;
  }

  ::v-deep(.el-table__header) th {
    font-size: 13px;
    padding: 6px 4px;
  }

  ::v-deep(.el-table__body) td {
    padding: 6px 4px;
    font-size: 13px;
  }

  ::v-deep(.custom-row) {
    height: 56px;
  }

  /* 文件图标缩小 */
  ::v-deep(.file-name) .ds-file-icon {
    width: 32px;
    height: 32px;
    flex-shrink: 0;
  }
}

@media (max-width: 480px) {
  .file-table {
    min-width: 100%;
  }

  .file-name-text {
    font-size: 13px;
  }

  ::v-deep(.el-table__header) th {
    font-size: 12px;
    padding: 4px 2px;
  }

  ::v-deep(.el-table__body) td {
    padding: 4px 2px;
    font-size: 12px;
  }
}
</style>
