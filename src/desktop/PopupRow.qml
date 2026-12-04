import QtQuick
import QtQuick.Controls

MenuItem {
    property string glyph
    icon.source: glyph ? Qt.resolvedUrl("icons/" + glyph + ".svg") : ""
}
