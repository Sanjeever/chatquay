pragma Singleton
import QtQuick

QtObject {
    // Fluent selects its dark palette when a platform does not report a color scheme.
    readonly property bool dark: Qt.styleHints.colorScheme === Qt.Dark
                                 || (Qt.platform.os === "windows" && Qt.styleHints.colorScheme === Qt.Unknown)
    readonly property int sidebarWidth: 232
    readonly property int readingWidth: 760
    readonly property int bodySize: 16
    readonly property color focusLine: dark ? "#728a81" : "#8caaa0"
    readonly property color canvas: dark ? "#191c1d" : "#faf9f6"
    readonly property color sidebar: dark ? "#141717" : "#efefea"
    readonly property color surface: dark ? "#232728" : "#ffffff"
    readonly property color hover: dark ? "#283236" : "#e5eae4"
    readonly property color selected: dark ? "#263c38" : "#dbe9df"
    readonly property color line: dark ? "#364144" : "#d9dfd9"
    readonly property color ink: dark ? "#edf1ed" : "#202c28"
    readonly property color muted: dark ? "#acb9b5" : "#586861"
    readonly property color accent: dark ? "#96d8b7" : "#246347"
    readonly property color danger: dark ? "#ffb1a4" : "#a0392c"
}
