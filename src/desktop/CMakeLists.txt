find_package(Qt6 6.8 REQUIRED COMPONENTS Quick QuickControls2 LinguistTools)
qt_add_executable(ChatQuay MACOSX_BUNDLE WIN32 main.cpp controller.cpp messagemodel.cpp)
set_source_files_properties(Errors.qml PROPERTIES QT_QML_SINGLETON_TYPE TRUE)
qt_add_qml_module(ChatQuay URI ChatQuay VERSION 1.0
    SOURCES markdown.h markdown.cpp
    QML_FILES Main.qml MessageView.qml SettingsDialog.qml ProfileDialog.qml Errors.qml)
target_link_libraries(ChatQuay PRIVATE chatquay_core Qt6::Quick Qt6::QuickControls2)
qt_add_translations(ChatQuay TS_FILES i18n/zh_CN.ts RESOURCE_PREFIX /i18n)
set_target_properties(ChatQuay PROPERTIES MACOSX_BUNDLE_GUI_IDENTIFIER io.chatquay.desktop
    MACOSX_BUNDLE_BUNDLE_VERSION ${PROJECT_VERSION} MACOSX_BUNDLE_SHORT_VERSION_STRING ${PROJECT_VERSION})
install(TARGETS ChatQuay BUNDLE DESTINATION . RUNTIME DESTINATION bin)
qt_generate_deploy_qml_app_script(TARGET ChatQuay OUTPUT_SCRIPT deploy_script)
install(SCRIPT ${deploy_script})
if(BUILD_TESTING)
    add_test(NAME desktop_smoke COMMAND ChatQuay --smoke-test)
    set_tests_properties(desktop_smoke PROPERTIES ENVIRONMENT "QT_QPA_PLATFORM=offscreen;QT_QUICK_BACKEND=software")
endif()
