cmake_minimum_required(VERSION 3.16)
if(NOT DEFINED CMAKE_TOOLCHAIN_FILE)
  set(CMAKE_TOOLCHAIN_FILE "$ENV{VITASDK}/share/vita.toolchain.cmake" CACHE PATH "")
endif()
project(DL-castellano-Vita C)
include("$ENV{VITASDK}/share/vita.cmake" REQUIRED)
set(CMAKE_C_FLAGS "${CMAKE_C_FLAGS} -std=gnu11 -O2 -Wall -ffile-prefix-map=${CMAKE_SOURCE_DIR}=.")
add_executable(${PROJECT_NAME} src/main.c src/consola.c src/red.c
  motor/vcdiff.c motor/sha256.c motor/catalogo.c motor/instalar.c motor/archivos_vita.c terceros/cJSON.c)
target_link_libraries(${PROJECT_NAME} -Wl,--wrap=inet_pton vita2d freetype png jpeg bz2 curl ssl crypto z zstd pthread m c
  SceAppMgr_stub SceAppUtil_stub SceCommonDialog_stub SceCtrl_stub SceDisplay_stub SceGxm_stub SceIofilemgr_stub
  SceNet_stub SceNetCtl_stub ScePgf_stub ScePvf_stub ScePower_stub SceRtc_stub SceShellSvc_stub SceSysmem_stub SceSysmodule_stub
  SceKernelModulemgr_stub)
vita_create_self(eboot.bin ${PROJECT_NAME} UNSAFE)
vita_create_vpk(${PROJECT_NAME}.vpk DLCAST001 eboot.bin VERSION 01.00 NAME "DL en castellano"
  FILE recursos/icon0.png sce_sys/icon0.png
  FILE recursos/bg.png sce_sys/livearea/contents/bg.png
  FILE recursos/startup.png sce_sys/livearea/contents/startup.png
  FILE recursos/template.xml sce_sys/livearea/contents/template.xml
  FILE recursos/Lato-Regular.ttf Lato-Regular.ttf
  FILE recursos/Lato-Bold.ttf Lato-Bold.ttf
  FILE recursos/licencias.txt licencias.txt
  FILE recursos/Lato-OFL.txt Lato-OFL.txt
  FILE ${CMAKE_BINARY_DIR}/cacert.pem cacert.pem
  FILE ${CMAKE_BINARY_DIR}/catalogo.json catalogo.json)
