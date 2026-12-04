import QtQuick
import QtQuick.Controls.Fusion

Menu {
    id: menu
    padding: 5
    margins: 5
    implicitWidth: Math.max(174, ...Array.from(contentChildren, item => item.implicitWidth + leftPadding + rightPadding))
    popupType: Popup.Item
    background: PopupSurface {}

    function openFor(anchor: Item, alignEnd: bool) {
        const overlay = anchor.Overlay.overlay
        const below = anchor.mapToItem(overlay, 0, anchor.height).y
        const above = anchor.mapToItem(overlay, 0, 0).y
        const flip = below + implicitHeight + margins + 4 > overlay.height && above > overlay.height - below
        popup(anchor, alignEnd ? anchor.width - implicitWidth : 0, flip ? -implicitHeight - 4 : anchor.height + 4)
    }
}
