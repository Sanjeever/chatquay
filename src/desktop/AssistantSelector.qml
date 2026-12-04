import QtQuick
import QtQuick.Controls.Fusion

Choice {
    objectName: "assistantSelector"
    required property var chat
    property string assistantId: ""
    property var draftAssistants: ({})
    readonly property bool locked: !!chat.is_configured
    model: [{id: "", name: qsTr("Default assistant")}].concat(Array.from(backend.assistants))
    textRole: "name"
    currentIndex: model.findIndex(a => a.id === assistantId)
    displayText: model[currentIndex]?.name ?? qsTr("Saved assistant")
    enabled: !locked && !backend.navigating
    implicitHeight: 34
    minimumPopupWidth: 200
    leftPadding: 34
    font.pixelSize: 13
    Accessible.name: qsTr("Assistant") + " · " + displayText
    ToolTip.visible: hovered
    ToolTip.text: Accessible.name
    ToolTip.delay: 450
    indicator.visible: !locked
    rightPadding: locked ? 12 : 28
    Glyph { x: 10; anchors.verticalCenter: parent.verticalCenter; width: 16; height: 16; name: "person"; ink: Theme.muted }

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
