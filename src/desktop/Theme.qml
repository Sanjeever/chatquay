pragma Singleton
import QtQuick

QtObject {
    // Fluent selects its dark palette when a platform does not report a color scheme.
    readonly property bool dark: Qt.styleHints.colorScheme === Qt.Dark
                                 || (Qt.platform.os === "windows" && Qt.styleHints.colorScheme === Qt.Unknown)
    readonly property int sidebarWidth: 232
    readonly property int readingWidth: 760
    readonly property int bodySize: 16
    readonly property string sans: "Geist"
    readonly property string mono: "Geist Mono"
    readonly property int controlDuration: 100
    readonly property int popupEnterDuration: 150
    readonly property int popupExitDuration: 120
    readonly property int dialogEnterDuration: 200
    readonly property int dialogExitDuration: 160
    readonly property int drawerEnterDuration: 220
    readonly property int drawerExitDuration: 175
    readonly property int composerDuration: 180
    readonly property int enterEasing: Easing.OutCubic
    readonly property int exitEasing: Easing.OutQuad
    readonly property int rowHeight: 34
    readonly property int controlRadius: 6
    readonly property int menuRadius: 8
    readonly property int floatingRadius: 12
    readonly property color canvas: dark ? "#000000" : "#ffffff"
    readonly property color sidebar: dark ? "#0a0a0a" : "#fafafa"
    readonly property color surface: dark ? "#171717" : "#ffffff"
    readonly property color composer: dark ? "#171717" : "#fafafa"
    readonly property color userMessage: composer
    readonly property color hover: dark ? "#1f1f1f" : "#f2f2f2"
    readonly property color pressed: dark ? "#292929" : "#ebebeb"
    readonly property color line: dark ? "#2e2e2e" : "#ebebeb"
    readonly property color controlLine: dark ? "#383838" : "#d9d9d9"
    readonly property color hoverLine: dark ? "#454545" : "#c9c9c9"
    readonly property color modalScrim: dark ? "#80000000" : "#33000000"
    readonly property color strongLine: dark ? "#878787" : "#a8a8a8"
    readonly property color ink: dark ? "#ededed" : "#171717"
    readonly property color primaryHover: dark ? "#cccccc" : "#383838"
    readonly property color muted: dark ? "#a1a1a1" : "#4d4d4d"
    readonly property color accent: dark ? "#50a8ff" : "#0064e2"
    readonly property color danger: dark ? "#ff5e63" : "#d60020"
    readonly property color dangerFill: "#d60020"
    readonly property color dangerFillHover: "#b5001b"
    readonly property color dangerFillText: "#ffffff"
}
