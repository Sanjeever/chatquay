import QtQuick
import QtQuick.Controls

TextArea {
    implicitHeight: Math.max(68, contentHeight + topPadding + bottomPadding)
    wrapMode: TextEdit.Wrap
    selectByMouse: true
}
