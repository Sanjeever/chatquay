pragma Singleton
import QtQuick

QtObject {
    readonly property bool dark: Qt.styleHints.colorScheme === Qt.Dark
    readonly property color canvas: dark ? "#191f23" : "#fcfcfa"
    readonly property color sidebar: dark ? "#151a1d" : "#f0f2ee"
    readonly property color surface: dark ? "#242c30" : "#ffffff"
    readonly property color hover: dark ? "#283236" : "#e5eae4"
    readonly property color selected: dark ? "#263c38" : "#dbe9df"
    readonly property color line: dark ? "#364144" : "#d9dfd9"
    readonly property color ink: dark ? "#edf1ed" : "#202c28"
    readonly property color muted: dark ? "#acb9b5" : "#586861"
    readonly property color accent: dark ? "#96d8b7" : "#246347"
    readonly property color accentHover: dark ? "#ade4c8" : "#1d533c"
    readonly property color accentPressed: dark ? "#7bb99b" : "#153f2c"
    readonly property color accentText: dark ? "#142a21" : "#ffffff"
    readonly property color danger: dark ? "#ffb1a4" : "#a0392c"
}
