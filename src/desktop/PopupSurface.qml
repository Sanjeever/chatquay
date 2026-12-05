import QtQuick
import QtQuick.Effects

Item {
    id: material
    property bool raised: false

    MultiEffect {
        anchors.fill: surface
        source: surface
        shadowEnabled: true
        shadowColor: Theme.floatingShadow
        shadowBlur: material.raised ? 0.65 : 0.42
        shadowVerticalOffset: material.raised ? 10 : 4
    }

    Rectangle {
        id: surface
        anchors.fill: parent
        radius: Theme.floatingRadius
        color: material.raised ? Theme.dialogSurface : Theme.floatingSurface
        border.color: Theme.floatingLine
    }
}
