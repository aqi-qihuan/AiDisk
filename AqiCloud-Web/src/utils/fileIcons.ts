import dir from "@/assets/images/file/dir.png";
import fileAvi from "@/assets/images/file/file_avi.png";
import fileJar from "@/assets/images/file/file_jar.png";
import fileC from "@/assets/images/file/file_c.png";
import fileChm from "@/assets/images/file/file_chm.png";
import fileCss from "@/assets/images/file/file_css.png";
import fileCsv from "@/assets/images/file/file_csv.png";
import fileDmg from "@/assets/images/file/file_dmg.png";
import fileGo from "@/assets/images/file/file_go.png";
import fileJava from "@/assets/images/file/file_java.png";
import fileJs from "@/assets/images/file/file_js.png";
import fileJsp from "@/assets/images/file/file_jsp.png";
import fileKotlin from "@/assets/images/file/file_kotlin.png";
import fileLess from "@/assets/images/file/file_less.png";
import fileLua from "@/assets/images/file/file_lua.png";
import fileMarkdown from "@/assets/images/file/file_markdown.png";
import fileMusic from "@/assets/images/file/file_music.png";
import fileNginx from "@/assets/images/file/file_nginx.png";
import fileOa from "@/assets/images/file/file_oa.png";
import fileOpen from "@/assets/images/file/file_open.png";
import filePhp from "@/assets/images/file/file_php.png";
import filePowershell from "@/assets/images/file/file_powershell.png";
import fileProperties from "@/assets/images/file/file_properties.png";
import filePython from "@/assets/images/file/file_python.png";
import fileR from "@/assets/images/file/file_r.png";
import fileRar from "@/assets/images/file/file_rar.png";
import fileRtf from "@/assets/images/file/file_rtf.png";
import fileRust from "@/assets/images/file/file_rust.png";
import fileSass from "@/assets/images/file/file_sass.png";
import fileScss from "@/assets/images/file/file_scss.png";
import fileShell from "@/assets/images/file/file_shell.png";
import fileSql from "@/assets/images/file/file_sql.png";
import fileStylus from "@/assets/images/file/file_stylus.png";
import fileSvg from "@/assets/images/file/file_svg.png";
import fileSwift from "@/assets/images/file/file_swift.png";
import fileVue from "@/assets/images/file/file_vue.png";
import fileXml from "@/assets/images/file/file_xml.png";
import fileYaml from "@/assets/images/file/file_yaml.png";
import fileTypescript from "@/assets/images/file/file_typescript.png";
import fileWord from "@/assets/images/file/file_word.png";
import fileExcel from "@/assets/images/file/file_excel.png";
import fileExe from "@/assets/images/file/file_exe.png";
import fileGif from "@/assets/images/file/file_gif.png";
import fileHtml from "@/assets/images/file/file_html.png";
import fileJson from "@/assets/images/file/file_json.png";
import filePdf from "@/assets/images/file/file_pdf.png";
import filePpt from "@/assets/images/file/file_ppt.png";
import fileTxt from "@/assets/images/file/file_txt.png";
import fileZip from "@/assets/images/file/file_zip.png";
import fileImage from "@/assets/images/file/file_image.png";
import fileRpm from "@/assets/images/file/file_rpm.png";
import fileUnknown from "@/assets/images/file/file_unknown.png";

const fileImgMap = {
  folder: dir,
  avi: fileAvi,
  jar: fileJar,
  c: fileC,
  chm: fileChm,
  css: fileCss,
  csv: fileCsv,
  dmg: fileDmg,
  go: fileGo,
  java: fileJava,
  js: fileJs,
  jsp: fileJsp,
  kotlin: fileKotlin,
  less: fileLess,
  lua: fileLua,
  markdown: fileMarkdown,
  music: fileMusic,
  nginx: fileNginx,
  oa: fileOa,
  open: fileOpen,
  php: filePhp,
  powershell: filePowershell,
  properties: fileProperties,
  python: filePython,
  r: fileR,
  rar: fileRar,
  rtf: fileRtf,
  rust: fileRust,
  sass: fileSass,
  scss: fileScss,
  shell: fileShell,
  sql: fileSql,
  stylus: fileStylus,
  svg: fileSvg,
  swift: fileSwift,
  vue: fileVue,
  xml: fileXml,
  yaml: fileYaml,
  typescript: fileTypescript,
  doc: fileWord,
  docx: fileWord,
  xls: fileExcel,
  xlsx: fileExcel,
  exe: fileExe,
  gif: fileGif,
  html: fileHtml,
  json: fileJson,
  mp3: fileMusic,
  flac: fileMusic,
  pdf: filePdf,
  ppt: filePpt,
  pptx: filePpt,
  txt: fileTxt,
  zip: fileZip,
  wav: fileMusic,
  mp4: fileAvi,
  jpg: fileImage,
  png: fileImage,
  jpeg: fileImage,
  bmp: fileImage,
  rpm: fileRpm,
  unknown: fileUnknown,
};

/**
 * 获取文件图标
 * @param fileSuffix - 文件后缀名
 * @param isFolder - 是否为文件夹
 * @returns 图标URL
 */
export function getFileIcon(fileSuffix: string, isFolder?: boolean): string {
  // 如果是文件夹，返回文件夹图标
  if (isFolder) {
    return fileImgMap.folder;
  }

  // 处理后缀名
  fileSuffix = (fileSuffix || "").toLowerCase();

  // 返回对应图标或未知文件图标
  return (
    fileImgMap[fileSuffix as keyof typeof fileImgMap] || fileImgMap.unknown
  );
}
