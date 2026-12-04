import QtQuick
import QtQuick.Controls

Button {
    property string glyph
    property string hint
    property bool primary: false
    property bool framed: false
    property bool selected: false
    property int glyphSize: 17
    implicitWidth: text ? implicitContentWidth + leftPadding + rightPadding
                        : Math.max(implicitHeight, glyphSize + leftPadding + rightPadding)
    flat: !primary && !framed
    highlighted: primary || selected
    icon.source: glyph ? Qt.resolvedUrl("icons/" + glyph + ".svg") : ""
    icon.width: glyphSize
    icon.height: glyphSize
    display: text ? AbstractButton.TextBesideIcon : AbstractButton.IconOnly
    Accessible.name: text || hint
    ToolTip.visible: hint.length > 0 && hovered
    ToolTip.text: hint
    ToolTip.delay: 450
}
