import QtQuick
import QtQuick.Controls.Basic

Button {
    id: control
    property string glyph
    property string hint
    property bool primary: false
    property bool destructive: false
    property bool framed: false
    property bool selected: false
    property bool fillSelection: true
    property bool confirmed: false
    property bool pill: false
    property int glyphSize: 16
    readonly property bool filledSelection: checked || (selected && fillSelection)
    readonly property color foreground: !enabled ? Theme.muted : destructive ? Theme.dangerFillText
                                       : primary ? Theme.primaryInk : confirmed ? Theme.success : Theme.ink
    highlighted: primary
    implicitWidth: text ? implicitContentWidth + leftPadding + rightPadding : implicitHeight
    implicitHeight: 32
    horizontalPadding: text ? (pill ? 14 : 10) : 6
    verticalPadding: 4
    spacing: 6
    font.family: Theme.sans
    font.pixelSize: 13
    font.weight: primary || selected ? Font.Medium : Font.Normal
    palette.buttonText: foreground
    palette.brightText: foreground
    icon.source: glyph ? Qt.resolvedUrl("icons/" + glyph + ".svg") : ""
    icon.width: glyphSize
    icon.height: glyphSize
    icon.color: foreground
    display: text ? AbstractButton.TextBesideIcon : AbstractButton.IconOnly
    Accessible.name: text || hint
    ToolTip.visible: hint.length > 0 && hovered
    ToolTip.text: hint
    ToolTip.delay: 450
    scale: enabled && down && (primary || destructive || framed || pill) ? 0.98 : 1.0
    Behavior on scale {
        enabled: DesktopStyle.animationsEnabled
        NumberAnimation { duration: Theme.microDuration; easing.type: Theme.enterEasing }
    }
    background: Rectangle {
        radius: control.pill ? height / 2 : Theme.controlRadius
        color: !control.enabled && (control.primary || control.destructive) ? Theme.hover
             : control.destructive ? Theme.dangerFill
             : control.primary ? Theme.primaryFill
             : control.down ? Theme.pressed
             : control.filledSelection ? Theme.selected
             : control.framed ? Theme.surface : "transparent"
        border.width: control.visualFocus ? 2 : control.framed ? 1 : 0
        border.color: control.visualFocus ? Theme.accent : control.hovered ? Theme.hoverLine : Theme.controlLine

        // Animate hover strength so both layers can switch palettes together.
        Rectangle {
            anchors.fill: parent
            anchors.margins: parent.border.width
            radius: Math.max(0, parent.radius - parent.border.width)
            color: control.destructive ? Theme.dangerFillHover
                 : control.primary ? (control.down ? Theme.primaryPressed : Theme.primaryHover)
                 : control.down || control.filledSelection ? Theme.pressed : Theme.hover
            opacity: control.enabled && (control.hovered || (control.down && (control.primary || control.destructive))) ? 1 : 0
            Behavior on opacity {
                enabled: DesktopStyle.animationsEnabled
                NumberAnimation { duration: Theme.controlDuration; easing.type: Theme.enterEasing }
            }
        }
    }
}
