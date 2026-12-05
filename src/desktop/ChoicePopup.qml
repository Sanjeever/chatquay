import QtQuick
import QtQuick.Controls.Basic

Popup {
    id: panel
    required property ComboBox trigger
    property bool opensAbove: false
    readonly property int maximumHeight: 280
    property real heightLimit: maximumHeight
    readonly property real preferredHeight: Math.min(maximumHeight, trigger.count * Theme.rowHeight + topPadding + bottomPadding)
    readonly property int gap: 4
    popupType: Popup.Item
    width: trigger.width
    height: Math.min(heightLimit, preferredHeight)
    y: opensAbove ? -height - gap : trigger.height + gap
    margins: 8
    padding: 4
    transformOrigin: opensAbove ? Item.BottomLeft : Item.TopLeft
    enter: PopupEnter {}
    exit: PopupExit {}
    onAboutToShow: {
        const top = trigger.mapToItem(null, 0, 0).y
        const above = top - topMargin - gap
        const below = trigger.Window.height - top - trigger.height - bottomMargin - gap
        opensAbove = preferredHeight > below && above > below
        heightLimit = Math.max(0, Math.min(maximumHeight, opensAbove ? above : below))
    }
    background: Rectangle {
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
    contentItem: ListView {
        clip: true
        model: panel.trigger.delegateModel
        currentIndex: panel.trigger.highlightedIndex
        highlightMoveDuration: 0
        boundsBehavior: Flickable.StopAtBounds
        ScrollBar.vertical: ThinScrollBar {}
    }
}
