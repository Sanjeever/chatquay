import QtQuick
import QtQuick.Controls

Choice {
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
    popup.width: Math.max(width, 200)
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
