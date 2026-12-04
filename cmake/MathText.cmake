include(FetchContent)

function(chatquay_add_mathtext)
    FetchContent_Declare(jkqtplotter
        URL https://codeload.github.com/jkriege2/JKQtPlotter/tar.gz/b8cc2909f2498f7bb3ee1830151b3dc71bcf6375
        URL_HASH SHA256=d21db18d1872b76fd97cc40fea4a81d4029a140f886106ad327047cf95cfac4e
        DOWNLOAD_EXTRACT_TIMESTAMP TRUE
        SOURCE_SUBDIR disabled)
    FetchContent_MakeAvailable(jkqtplotter)
    set(BUILD_SHARED_LIBS ON)
    set(JKQtPlotter_BUILD_LIB_JKQTMATH OFF)
    set(JKQtPlotter_BUILD_LIB_JKQTPLOTTER OFF)
    set(JKQtPlotter_BUILD_LIB_JKQTFASTPLOTTER OFF)
    set(JKQtPlotter_BUILD_INCLUDE_FIRAMATH_FONTS OFF)
    set(JKQtPlotter_BUILD_FORCE_NO_PRINTER_SUPPORT ON)
    set(JKQtPlotter_BUILD_DECORATE_LIBNAMES_WITH_BUILDTYPE OFF)
    add_subdirectory("${jkqtplotter_SOURCE_DIR}" "${jkqtplotter_BINARY_DIR}" EXCLUDE_FROM_ALL)
    set_target_properties(JKQTCommon6 JKQTMathText6 PROPERTIES RUNTIME_OUTPUT_DIRECTORY "${CMAKE_BINARY_DIR}")
    install(TARGETS JKQTCommon6 JKQTMathText6
        RUNTIME DESTINATION bin LIBRARY DESTINATION ChatQuay.app/Contents/Frameworks)
    install(FILES "${jkqtplotter_SOURCE_DIR}/LICENSE" DESTINATION "${notice_dir}/licenses" RENAME JKQT-LGPL-2.1.txt)
    install(FILES "${jkqtplotter_SOURCE_DIR}/lib/jkqtmathtext/resources/xits/OFL.txt"
        DESTINATION "${notice_dir}/licenses" RENAME XITS-OFL.txt)
endfunction()
