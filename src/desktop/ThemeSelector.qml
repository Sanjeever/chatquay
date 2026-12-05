import QtQuick
import QtQuick.Controls.Basic
import QtQuick.Layouts

Item {
    id: selector
    property int currentIndex: 0
    readonly property var modes: ["system", "light", "dark"]
    readonly property var labels: [qsTr("System"), qsTr("Light"), qsTr("Dark")]
    readonly property string mode: modes[currentIndex]

    implicitWidth: options.implicitWidth + 8
    implicitHeight: 36

    function step(fromIndex, direction) {
        currentIndex = (fromIndex + direction + buttons.count) % buttons.count
        buttons.itemAt(currentIndex).forceActiveFocus(Qt.TabFocusReason)
    }

    Rectangle {
        anchors.fill: parent
        radius: Theme.groupRadius
        color: Theme.surface
        border.color: Theme.controlLine
    }
    Rectangle {
        readonly property Item activeOption: selector.currentIndex < buttons.count ? buttons.itemAt(selector.currentIndex) : null
        x: options.x + (activeOption ? activeOption.x : 0)
        y: options.y
        width: activeOption ? activeOption.width : 0
        height: options.height
        radius: Theme.controlRadius
        color: Theme.selected
        Behavior on x {
            enabled: DesktopStyle.animationsEnabled && selector.visible
            NumberAnimation { duration: Theme.tabDuration; easing.type: Theme.enterEasing }
        }
    }
    RowLayout {
        id: options
        anchors.fill: parent
        anchors.margins: 4
        spacing: 2
        Repeater {
            id: buttons
            model: selector.modes.length
            RadioButton {
                id: option
                required property int index
                objectName: "themeOption" + index
                Layout.fillWidth: true
                Layout.fillHeight: true
                Layout.preferredWidth: 72
                padding: 0
                indicator: null
                text: selector.labels[index]
                checked: selector.currentIndex === index
                activeFocusOnTab: true
                Keys.onLeftPressed: selector.step(index, -1)
                Keys.onRightPressed: selector.step(index, 1)
                onClicked: selector.currentIndex = index
                contentItem: Text {
                    text: option.text
                    textFormat: Text.PlainText
                    horizontalAlignment: Text.AlignHCenter
                    verticalAlignment: Text.AlignVCenter
                    font.family: Theme.sans
                    font.pixelSize: 13
                    font.weight: option.checked ? Font.Medium : Font.Normal
                    color: option.checked || option.hovered ? Theme.ink : Theme.muted
                }
                background: Rectangle {
                    radius: Theme.controlRadius
                    color: option.down ? Theme.pressed : option.hovered && !option.checked ? Theme.hover : "transparent"
                    border.width: option.visualFocus ? 2 : 0
                    border.color: Theme.accent
                }
            }
        }
    }
}
