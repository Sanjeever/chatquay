pragma Singleton
import QtQuick

QtObject {
    // Fluent selects its dark palette when a platform does not report a color scheme.
    readonly property bool dark: Qt.styleHints.colorScheme === Qt.Dark
                                 || (Qt.platform.os === "windows" && Qt.styleHints.colorScheme === Qt.Unknown)
    readonly property int sidebarWidth: 236
    readonly property int headerHeight: 52
    readonly property int readingWidth: 760
    readonly property int bodySize: 16
    readonly property string sans: "Geist"
    readonly property string mono: "Geist Mono"

    // Geist motion scale (all honor DesktopStyle.animationsEnabled).
    readonly property int microDuration: 90
    readonly property int controlDuration: 120
    readonly property int popupEnterDuration: 150
    readonly property int popupExitDuration: 100
    readonly property int dialogEnterDuration: 180
    readonly property int dialogExitDuration: 120
    readonly property int drawerEnterDuration: 200
    readonly property int drawerExitDuration: 150
    readonly property int sidebarDuration: 190
    readonly property int tabDuration: 180
    readonly property int composerDuration: 180
    readonly property int panelResizeDuration: 150
    readonly property int enterEasing: Easing.OutCubic
    readonly property int exitEasing: Easing.OutQuad
    readonly property list<real> panelEnterCurve: [0.2, 0.8, 0.2, 1, 1, 1]
    readonly property list<real> panelExitCurve: [0.4, 0, 1, 1, 1, 1]

    // Geometry tokens on a 4px grid.
    readonly property int rowHeight: 34
    readonly property int controlRadius: 6
    readonly property int groupRadius: 8
    readonly property int floatingRadius: 12
    readonly property int pillRadius: 9999

    // Geist background and component scales in sRGB.
    readonly property color canvas: dark ? "#000000" : "#ffffff"
    readonly property color sidebar: dark ? "#0a0a0a" : "#fafafa"
    readonly property color surface: dark ? "#0a0a0a" : canvas
    readonly property color elevated: dark ? "#111111" : "#ffffff"
    readonly property color floatingSurface: surface
    readonly property color dialogSurface: elevated
    readonly property color composer: surface
    readonly property color hover: dark ? "#1a1a1a" : "#f2f2f2"
    readonly property color selected: dark ? "#1f1f1f" : "#ededed"
    readonly property color pressed: dark ? "#292929" : "#e6e6e6"
    readonly property color subtleFill: hover
    readonly property color userMessage: hover

    // Borders & hairline rings (--ds-gray-400..600).
    readonly property color line: dark ? "#262626" : "#ebebeb"
    readonly property color controlLine: dark ? "#2e2e2e" : "#e6e6e6"
    readonly property color hoverLine: dark ? "#454545" : "#c9c9c9"
    readonly property color strongLine: dark ? "#878787" : "#a8a8a8"
    readonly property color floatingLine: dark ? "#383838" : "#e6e6e6"
    readonly property color floatingShadow: dark ? "#80000000" : "#24000000"
    readonly property color modalScrim: dark ? "#80000000" : "#26000000"

    // Typography & foregrounds (--ds-gray-1000 / 900 / 800 / 700).
    readonly property color ink: dark ? "#ededed" : "#171717"
    readonly property color secondaryInk: dark ? "#a1a1a1" : "#4d4d4d"
    readonly property color muted: dark ? "#a1a1a1" : "#666666"
    readonly property color placeholder: dark ? "#878787" : "#737373"
    readonly property color primaryFill: ink
    readonly property color primaryInk: dark ? "#000000" : "#ffffff"
    readonly property color primaryHover: dark ? "#d4d4d4" : "#383838"
    readonly property color primaryPressed: dark ? "#bfbfbf" : "#4d4d4d"

    // Semantic accents (--ds-blue-700/900, --ds-green-900, --ds-red-700/800/900).
    readonly property color accent: dark ? "#52a8ff" : "#0070f3"
    readonly property color link: dark ? "#52a8ff" : "#0068d6"
    readonly property color success: dark ? "#62c073" : "#297a3a"
    readonly property color danger: dark ? "#ff6166" : "#cb2a2f"
    readonly property color dangerSubtle: dark ? "#2a1315" : "#ffebec"
    readonly property color dangerFill: "#d60020"
    readonly property color dangerFillHover: "#b8001b"
    readonly property color dangerFillText: "#ffffff"
}
