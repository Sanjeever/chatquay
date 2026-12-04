import QtQuick
import QtQuick.Controls.Fusion

AbstractButton {
    id: control
    property string glyph
    property bool showChevron: false
    property string hint: ""
    property bool primary: false
    property bool framed: false
    property bool selected: false
    property bool alignLeft: false
    property int glyphSize: 17
    property color foreground: !enabled ? Theme.muted : primary ? Theme.accentText : selected ? Theme.accent : Theme.ink
    implicitWidth: labelRow.implicitWidth + (text ? 26 : 16)
    implicitHeight: 34
    hoverEnabled: true
    opacity: enabled ? 1 : 0.55
    Behavior on opacity { NumberAnimation { duration: 90 } }
    Accessible.name: text || hint
    ToolTip.visible: hint.length > 0 && hovered
    ToolTip.text: hint
    ToolTip.delay: 450
    background: Rectangle {
        radius: 8
        color: control.primary && !control.enabled ? Theme.hover
              : control.primary ? (control.down ? Theme.accentPressed : control.hovered ? Theme.accentHover : Theme.accent)
              : control.down || control.selected ? Theme.selected : control.hovered ? Theme.hover
              : control.framed ? Theme.surface : "transparent"
        border.width: control.visualFocus ? 2 : control.framed ? 1 : 0
        border.color: control.visualFocus ? Theme.accent : Theme.line
        Behavior on color {
            enabled: control.enabled && !control.down && Qt.styleHints.useHoverEffects
            ColorAnimation { duration: 90 }
        }
    }
    contentItem: Item {
        Row {
            id: labelRow
            anchors.verticalCenter: parent.verticalCenter
            x: control.alignLeft ? 12 : Math.round((parent.width - width) / 2)
            spacing: 8
            Glyph {
                visible: control.glyph.length > 0
                width: control.glyphSize
                height: width
                anchors.verticalCenter: parent.verticalCenter
                name: control.glyph
                ink: control.foreground
            }
            Text {
                visible: control.text.length > 0
                anchors.verticalCenter: parent.verticalCenter
                text: control.text
                textFormat: Text.PlainText
                color: control.foreground
                font.pixelSize: 13
                font.weight: Font.Medium
            }
            Loader {
                active: control.showChevron
                visible: active
                anchors.verticalCenter: parent.verticalCenter
                sourceComponent: Glyph { width: 14; height: 14; name: "chevron"; ink: Theme.muted }
            }
        }
    }
}
