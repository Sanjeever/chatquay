include(FetchContent)
FetchContent_Declare(md4c
    URL https://codeload.github.com/mity/md4c/tar.gz/729e6b8b320caa96328968ab27d7db2235e4fb47
    URL_HASH SHA256=bec8b1e6006873c23a06693be41399628f811bc084ed3dde35fe40957a97fa26
    DOWNLOAD_EXTRACT_TIMESTAMP TRUE SOURCE_SUBDIR disabled)
FetchContent_MakeAvailable(md4c)
FetchContent_Declare(dagre
    URL https://registry.npmjs.org/dagre/-/dagre-0.8.5.tgz
    URL_HASH SHA256=ffaf576ea24546aed65aa2bed174d77fe4fbfe7985aa6c4a7cd0293c1994c4ed
    DOWNLOAD_EXTRACT_TIMESTAMP TRUE)
FetchContent_MakeAvailable(dagre)
qt_add_library(chatquay_ui STATIC controller.cpp messagemodel.cpp richblocks.cpp flowchart.cpp "${md4c_SOURCE_DIR}/src/md4c.c")
qt_add_resources(chatquay_ui diagram_layout PREFIX /layout BASE "${dagre_SOURCE_DIR}/dist"
    FILES "${dagre_SOURCE_DIR}/dist/dagre.min.js")
target_include_directories(chatquay_ui PRIVATE "${md4c_SOURCE_DIR}/src")
find_package(Qt6 REQUIRED COMPONENTS Concurrent)
target_sources(chatquay_ui PRIVATE mermaiddiagram.cpp)
target_link_libraries(chatquay_ui PRIVATE Qt6::Concurrent Qt6::Svg)
set_source_files_properties(Errors.qml Theme.qml PROPERTIES QT_QML_SINGLETON_TYPE TRUE)
file(GLOB workspace_icons CONFIGURE_DEPENDS RELATIVE "${CMAKE_CURRENT_SOURCE_DIR}" "icons/*.svg")
qt_add_qml_module(chatquay_ui URI ChatQuay VERSION 1.0
    OUTPUT_DIRECTORY ${CMAKE_CURRENT_BINARY_DIR}/ChatQuay
    RESOURCES ${workspace_icons} fonts/Geist.ttf fonts/GeistMono.ttf
    SOURCES markdown.h markdown.cpp desktopstyle.h desktopstyle.cpp
    QML_FILES Main.qml MessageView.qml MessageHistory.qml SettingsDialog.qml ProfileEditor.qml Errors.qml
        Theme.qml ChatButton.qml ChatRow.qml DialogActions.qml Sidebar.qml AssistantSelector.qml ModelSelector.qml Composer.qml
        Sheet.qml Field.qml FieldFrame.qml NotesField.qml Choice.qml ChoicePopup.qml HistorySearch.qml SearchInput.qml
        SearchPanel.qml ActionMenu.qml PopupRow.qml PopupSurface.qml PopupScrim.qml PopupEnter.qml PopupExit.qml
        ThemeSelector.qml ToggleSwitch.qml ThinScrollBar.qml KbdBadge.qml MenuDivider.qml PulseDot.qml DisclosureButton.qml)
target_include_directories(chatquay_ui PUBLIC ${CMAKE_CURRENT_SOURCE_DIR})
target_link_libraries(chatquay_ui PUBLIC chatquay_core Qt6::Quick Qt6::QuickControls2)
if(APPLE)
    enable_language(OBJCXX)
    set_source_files_properties(desktopstyle.cpp PROPERTIES LANGUAGE OBJCXX)
    target_link_libraries(chatquay_ui PRIVATE "-framework AppKit")
elseif(WIN32)
    target_link_libraries(chatquay_ui PRIVATE user32)
endif()
qt_add_executable(ChatQuay MACOSX_BUNDLE WIN32 main.cpp)
if(APPLE)
    target_sources(ChatQuay PRIVATE assets/chatquay.icns)
    set_source_files_properties(assets/chatquay.icns PROPERTIES MACOSX_PACKAGE_LOCATION Resources)
    set_target_properties(ChatQuay PROPERTIES MACOSX_BUNDLE_ICON_FILE chatquay.icns)
elseif(WIN32)
    enable_language(RC)
    target_sources(ChatQuay PRIVATE assets/chatquay.rc)
    set_property(SOURCE assets/chatquay.rc APPEND PROPERTY OBJECT_DEPENDS ${CMAKE_CURRENT_SOURCE_DIR}/assets/chatquay.ico)
    qt_add_resources(ChatQuay window_icon PREFIX / FILES assets/chatquay.ico)
endif()
target_link_libraries(ChatQuay PRIVATE chatquay_ui chatquay_uiplugin)
qt_add_translations(ChatQuay SOURCE_TARGETS ChatQuay chatquay_ui chatquay_core
    TS_FILES "${CMAKE_CURRENT_SOURCE_DIR}/i18n/zh_CN.ts" RESOURCE_PREFIX /i18n)
get_filename_component(qt_target_prefix "${Qt6_DIR}/../../.." ABSOLUTE)
find_path(qt_catalogs qtbase_zh_CN.qm HINTS "${qt_target_prefix}/translations"
    "${qt_target_prefix}/share/qt/translations" "${qt_target_prefix}/share/qt6/translations"
    NO_DEFAULT_PATH NO_CMAKE_FIND_ROOT_PATH REQUIRED)
qt_add_resources(ChatQuay qt_catalogs PREFIX /i18n BASE "${qt_catalogs}"
    FILES "${qt_catalogs}/qtbase_zh_CN.qm" "${qt_catalogs}/qtdeclarative_zh_CN.qm")
set_target_properties(ChatQuay PROPERTIES MACOSX_BUNDLE_GUI_IDENTIFIER io.chatquay.desktop
    MACOSX_BUNDLE_BUNDLE_VERSION ${PROJECT_VERSION} MACOSX_BUNDLE_SHORT_VERSION_STRING ${PROJECT_VERSION})
# Qt's deployment helper needs an absolute prefix when writing qt.conf.
install(CODE [[cmake_path(ABSOLUTE_PATH CMAKE_INSTALL_PREFIX NORMALIZE)]])
install(TARGETS ChatQuay BUNDLE DESTINATION . RUNTIME DESTINATION bin)
if(APPLE)
    set(notice_dir ChatQuay.app/Contents/Resources)
else()
    set(notice_dir share/ChatQuay)
endif()
install(FILES ${PROJECT_SOURCE_DIR}/LICENSE ${PROJECT_SOURCE_DIR}/THIRD-PARTY-NOTICES.md DESTINATION ${notice_dir})
install(DIRECTORY ${PROJECT_SOURCE_DIR}/licenses DESTINATION ${notice_dir})
include(${PROJECT_SOURCE_DIR}/cmake/Mermaid.cmake)
install(FILES "${md4c_SOURCE_DIR}/LICENSE.md" DESTINATION "${notice_dir}/licenses" RENAME MD4C-MIT.md)
install(FILES "${dagre_SOURCE_DIR}/LICENSE" DESTINATION "${notice_dir}/licenses" RENAME Dagre-Graphlib-MIT.txt)
include(${PROJECT_SOURCE_DIR}/cmake/MathText.cmake)
find_package(Qt6 REQUIRED COMPONENTS Widgets Xml)
chatquay_add_mathtext()
target_link_libraries(chatquay_ui PRIVATE JKQTMathText6)
if(APPLE)
    set_property(TARGET ChatQuay APPEND PROPERTY INSTALL_RPATH "@executable_path/../Frameworks")
elseif(WIN32)
    install(FILES $<TARGET_FILE:Qt6::Widgets> $<TARGET_FILE:Qt6::Xml> DESTINATION bin)
endif()
get_filename_component(qt_data_root "${qt_catalogs}/.." ABSOLUTE)
install(DIRECTORY "${qt_data_root}/sbom/" DESTINATION "${notice_dir}/sbom" OPTIONAL
    FILES_MATCHING PATTERN "qtbase*.spdx" PATTERN "qtdeclarative*.spdx" PATTERN "qtimageformats*.spdx"
    PATTERN "qtshadertools*.spdx" PATTERN "qtsvg*.spdx" PATTERN "qttranslations*.spdx")
if(NOT CMAKE_CROSSCOMPILING)
    if(APPLE)
        # Deploy the SQLite driver and OS TLS backend without pulling in third-party database clients.
        set(mac_plugins platforms/libqcocoa.dylib sqldrivers/libqsqlite.dylib
            tls/libqsecuretransportbackend.dylib imageformats/libqsvg.dylib imageformats/libqgif.dylib
            imageformats/libqjpeg.dylib imageformats/libqwebp.dylib)
        file(GLOB reachability RELATIVE "${qt_data_root}/plugins" "${qt_data_root}/plugins/networkinformation/libq*network*.dylib")
        list(APPEND mac_plugins ${reachability})
        set(deploy_options DEPLOY_TOOL_OPTIONS -no-plugins -codesign=-)
        foreach(plugin IN LISTS mac_plugins)
            get_filename_component(group "${plugin}" DIRECTORY)
            file(REAL_PATH "${qt_data_root}/plugins/${plugin}" plugin_file)
            install(FILES "${plugin_file}" DESTINATION "ChatQuay.app/Contents/PlugIns/${group}")
            list(APPEND deploy_options "-executable=ChatQuay.app/Contents/PlugIns/${plugin}")
        endforeach()
    endif()
    qt_generate_deploy_qml_app_script(TARGET ChatQuay OUTPUT_SCRIPT deploy_script ${deploy_options})
    install(SCRIPT ${deploy_script})
elseif(MINGW)
    find_path(qt_target_data NAMES qml/QtQuick/qmldir
        HINTS "${qt_target_prefix}/share/qt6" "${qt_target_prefix}" NO_DEFAULT_PATH NO_CMAKE_FIND_ROOT_PATH REQUIRED)
    find_program(qml_scanner qmlimportscanner
        HINTS "${QT_HOST_PATH}/libexec" "${QT_HOST_PATH}/share/qt/libexec" NO_DEFAULT_PATH REQUIRED)
    configure_file(${PROJECT_SOURCE_DIR}/cmake/StageMinGW.cmake.in StageMinGW.cmake @ONLY)
    file(GENERATE OUTPUT "${CMAKE_CURRENT_BINARY_DIR}/StageMinGW-$<CONFIG>.cmake"
        INPUT "${CMAKE_CURRENT_BINARY_DIR}/StageMinGW.cmake")
    install(SCRIPT "${CMAKE_CURRENT_BINARY_DIR}/StageMinGW-$<CONFIG>.cmake")
endif()
if(BUILD_TESTING)
    add_test(NAME desktop_smoke COMMAND ChatQuay --smoke-test)
    set_tests_properties(desktop_smoke PROPERTIES ENVIRONMENT "QT_QPA_PLATFORM=offscreen;QT_QUICK_BACKEND=software")
endif()
