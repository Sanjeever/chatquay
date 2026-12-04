import QtQuick
import QtQuick.Shapes

Item {
    id: icon
    property string name
    property color ink: Theme.ink
    implicitWidth: 18
    implicitHeight: 18
    Accessible.ignored: true
    readonly property var paths: ({
        brand: "M7 7L12 3L17 7Z M10 9H14V12H10Z M9 14H15L15.6 16L8 18Z M8 20L16 18L17 20Z M4 22H20",
        compose: "M14 5H6Q4 5 4 7V18Q4 20 6 20H17Q19 20 19 18V13 M11 13L17.8 6.2L20.3 8.7L13.5 15.5L10 16Z M17.8 6.2L19.2 4.8Q20 4 20.8 4.8L21.7 5.7Q22.5 6.5 21.7 7.3L20.3 8.7",
        chat: "M7 4.5H17Q20.5 4.5 20.5 8V14Q20.5 17.5 17 17.5H10L5 21V17Q3.5 16 3.5 14V8Q3.5 4.5 7 4.5Z",
        settings: "M4 7H10 M14 7H20 M4 17H14 M18 17H20 M14 7A2.5 2.5 0 1 1 9 7A2.5 2.5 0 1 1 14 7 M18 17A2.5 2.5 0 1 1 13 17A2.5 2.5 0 1 1 18 17",
        more: "M5 12H5.1 M12 12H12.1 M19 12H19.1",
        search: "M16 16L21 21 M18 10A8 8 0 1 1 2 10A8 8 0 1 1 18 10",
        pin: "M8 3H16L15 9L18 13V15H6V13L9 9Z M12 15V21",
        retry: "M20 4V10H14 M19 9A8 8 0 1 0 20 15",
        attach: "M8 14L15 7Q17 5 18.5 6.5Q20 8 18 10L10 18Q6.5 21.5 3.8 18.8Q1.2 16 4.5 12.7L14.5 2.7",
        up: "M12 19V5 M5.5 11.5L12 5L18.5 11.5",
        stop: "M6 6H18V18H6Z",
        chevron: "M7 10L12 15L17 10",
        check: "M4 12L9.5 17.5L20 6.5",
        right: "M9 6L15 12L9 18",
        sliders: "M4 6H8 M12 6H20 M4 12H14 M18 12H20 M4 18H7 M11 18H20 M10 4V8 M16 10V14 M9 16V20",
        plug: "M8 3V7 M16 3V7 M6 7H18V10Q18 16 12 16Q6 16 6 10Z M12 16V21",
        person: "M15.5 7.5A3.5 3.5 0 1 1 8.5 7.5A3.5 3.5 0 1 1 15.5 7.5 M4.5 20Q5 14 12 14Q19 14 19.5 20",
        close: "M6 6L18 18 M6 18L18 6",
        file: "M6 3H14L19 8V21H6Z M14 3V8H19",
        plus: "M12 5V19 M5 12H19",
        edit: "M4 20L5 15L16 4L20 8L9 19Z M14 6L18 10",
        trash: "M4.5 7H19.5 M9 7V4H15V7 M7 7L8 20H16L17 7",
        stack: "M3 8L12 3L21 8L12 13Z M3 12L12 17L21 12 M3 16L12 21L21 16",
        copy: "M9 8H20V21H9Z M5 16H4V3H15V5"
    })
    Shape {
        width: 24
        height: 24
        x: (icon.width - width) / 2
        y: (icon.height - height) / 2
        scale: Math.min(icon.width, icon.height) / 24
        ShapePath {
            fillColor: icon.name === "brand" || icon.name === "stop" ? icon.ink : "transparent"
            strokeColor: icon.ink
            strokeWidth: icon.name === "more" ? 3.3 : icon.name === "brand" ? 1 : 1.6
            capStyle: ShapePath.RoundCap
            joinStyle: ShapePath.RoundJoin
            PathSvg { path: icon.paths[icon.name] || "" }
        }
    }
}
