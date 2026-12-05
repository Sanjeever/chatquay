import QtQuick
import QtQuick.Controls
import QtQuick.Controls.Basic as Basic

Basic.ComboBox {
    id: choice
    objectName: "assistantSelector"
    required property var chat
    property bool compact
    readonly property string assistantName: model[currentIndex]?.name ?? qsTr("Saved assistant")
    property string assistantId: ""
    property var draftAssistants: ({})
    readonly property bool locked: !!chat.is_configured
    model: [{id: "", name: qsTr("Default assistant")}].concat(Array.from(backend.assistants))
    textRole: "name"
    currentIndex: model.findIndex(a => a.id === assistantId)
    displayText: compact ? "" : assistantName
    popup: ChoicePopup {
        trigger: choice
        width: Math.max(choice.width, 200)
    }
    implicitHeight: 32
    leftPadding: compact ? 28 : 8
    rightPadding: 24
    topPadding: 6
    bottomPadding: 6
    spacing: 4
    font.family: Theme.sans
    font.pixelSize: 13
    palette.buttonText: enabled ? Theme.ink : Theme.muted
    palette.dark: Theme.muted
    palette.base: Theme.surface
    indicator: Image {
        x: choice.width - width - 6
        y: (choice.height - height) / 2
        width: 14
        height: 14
        opacity: choice.enabled ? 0.85 : 0.4
        source: Theme.dark ? "icons/chevron-light.svg" : "icons/chevron.svg"
        rotation: choice.popup.visible ? 180 : 0
        Behavior on rotation {
            enabled: DesktopStyle.animationsEnabled
            NumberAnimation { duration: Theme.popupEnterDuration; easing.type: Theme.enterEasing }
        }
    }
    contentItem: Text {
        text: choice.displayText
        textFormat: Text.PlainText
        font: choice.font
        color: choice.enabled ? Theme.ink : Theme.muted
        verticalAlignment: Text.AlignVCenter
        elide: Text.ElideRight
    }
    background: Rectangle {
        radius: Theme.controlRadius
        color: choice.down || choice.popup.visible ? Theme.pressed : choice.hovered ? Theme.hover : "transparent"
        border.width: choice.visualFocus ? 2 : 0
        border.color: Theme.accent
        Behavior on color {
            enabled: DesktopStyle.animationsEnabled
            ColorAnimation { duration: Theme.controlDuration; easing.type: Theme.enterEasing }
        }
    }
    delegate: ChatRow {
        required property int index
        width: ListView.view.width
        height: Theme.rowHeight
        text: choice.textAt(index)
        highlighted: choice.highlightedIndex === index
    }
    Image {
        visible: compact
        anchors.left: parent.left
        anchors.leftMargin: 8
        anchors.verticalCenter: parent.verticalCenter
        width: 16; height: 16
        source: Theme.dark ? "icons/person-light.svg" : "icons/person.svg"
    }
    enabled: !locked && !backend.navigating
    Accessible.name: qsTr("Assistant") + " · " + assistantName
    ToolTip.visible: hovered
    ToolTip.text: Accessible.name
    ToolTip.delay: 450

    function sync() {
        if (locked) {
            delete draftAssistants[chat.id]
            assistantId = chat.assistant_id || ""
            return
        }
        const snapshot = !!chat.provider_id
        const saved = draftAssistants[chat.id] ?? (snapshot ? chat.assistant_id : backend.settings.current_assistant_id) ?? ""
        assistantId = model.some(a => a.id === saved) || (snapshot && saved === chat.assistant_id) ? saved : ""
    }
    onActivated: index => {
        assistantId = model[index].id
        draftAssistants[chat.id] = assistantId
    }
}
