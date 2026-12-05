import QtQuick
import QtQuick.Controls.Basic

Menu {
    id: menu
    popupType: Popup.Item
    padding: 4
    margins: 8
    font.family: Theme.sans
    font.pixelSize: 13
    transformOrigin: Item.TopLeft
    background: Rectangle {
        implicitWidth: 226
        radius: Theme.menuRadius
        color: Theme.surface
        border.color: Theme.controlLine
        Rectangle {
            anchors.fill: parent
            anchors.margins: -1
            z: -1
            radius: parent.radius + 1
            color: "transparent"
            border.color: Theme.surfaceShadow
        }
    }
    enter: PopupEnter {}
    exit: PopupExit {}
    onClosed: transformOrigin = Item.TopLeft

    function openFor(anchor: Item, alignEnd: bool) {
        const above = anchor.mapToItem(null, 0, 0).y
        const below = anchor.Window.height - above - anchor.height
        const flip = implicitHeight + margins + 4 > below && above > below
        transformOrigin = flip ? (alignEnd ? Item.BottomRight : Item.BottomLeft)
                               : (alignEnd ? Item.TopRight : Item.TopLeft)
        popup(anchor, alignEnd ? anchor.width - implicitWidth : 0, flip ? -implicitHeight - 4 : anchor.height + 4)
    }
}
