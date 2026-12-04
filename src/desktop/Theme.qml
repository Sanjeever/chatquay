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
    readonly property int floatingRadius: 12
    readonly property color canvas: dark ? "#0a0a0a" : "#ffffff"
    readonly property color sidebar: dark ? "#111111" : "#fafafa"
    readonly property color surface: dark ? "#171717" : "#ffffff"
    readonly property color hover: dark ? "#1f1f1f" : "#f2f2f2"
    readonly property color pressed: dark ? "#303030" : "#e9e9e9"
    readonly property color line: dark ? "#2a2a2a" : "#e5e5e5"
    readonly property color modalScrim: dark ? "#80000000" : "#33000000"
    readonly property color strongLine: dark ? "#545454" : "#a3a3a3"
    readonly property color ink: dark ? "#ededed" : "#171717"
    readonly property color primaryHover: dark ? "#cccccc" : "#383838"
    readonly property color muted: dark ? "#a1a1a1" : "#666666"
    readonly property color accent: dark ? "#52a8ff" : "#0068d6"
    readonly property color danger: dark ? "#ff8080" : "#c62828"
    readonly property color dangerHover: dark ? "#ffaaaa" : "#ac2020"
}
