import QtQuick
import QtQuick.Controls.Fusion

MenuItem {
    id: row
    property string glyph
    property bool current: false
    property bool destructive: false
    implicitHeight: 34
    leftPadding: glyph ? 36 : 10
    rightPadding: 12
    font.pixelSize: 13
    hoverEnabled: true
    indicator: null
    arrow: null
    background: Rectangle {
        radius: 6
        color: row.down ? Theme.selected : row.highlighted || row.hovered || row.visualFocus ? Theme.hover : "transparent"
    }
    contentItem: Text {
        text: row.text
        textFormat: Text.PlainText
        font: row.font
        color: !row.enabled ? Theme.muted : row.destructive ? Theme.danger : Theme.ink
        verticalAlignment: Text.AlignVCenter
        elide: Text.ElideRight
        rightPadding: row.current ? 20 : 0
    }
    Glyph {
        visible: !!row.glyph
        name: row.glyph
        ink: row.destructive ? Theme.danger : Theme.muted
        width: 16
        height: 16
        x: 10
        anchors.verticalCenter: parent.verticalCenter
    }
    Glyph {
        visible: row.current
        name: "check"
        ink: Theme.accent
        width: 15
        height: 15
        anchors { right: parent.right; rightMargin: 10; verticalCenter: parent.verticalCenter }
    }
}
