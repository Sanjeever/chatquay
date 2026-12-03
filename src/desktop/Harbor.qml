import QtQuick

// The same pair of headlands appears in the application mark.
Canvas {
    id: scene
    implicitWidth: 246
    implicitHeight: 108
    Accessible.ignored: true
    property bool dark: Theme.dark
    onDarkChanged: requestPaint()
    onPaint: {
        const c = getContext("2d")
        c.reset()
        c.scale(width / 246, height / 108)
        const sky = c.createLinearGradient(0, 5, 0, 103)
        sky.addColorStop(0, dark ? "#30423f" : "#e1ece2")
        sky.addColorStop(1, Theme.canvas.toString())
        c.fillStyle = sky
        c.beginPath()
        c.arc(124, 91, 85, Math.PI, 2 * Math.PI)
        c.fill()
        c.fillStyle = dark ? "#cfbe89" : "#d8b676"
        c.beginPath()
        c.arc(151, 36, 10, 0, 2 * Math.PI)
        c.fill()
        function shape(points, fill) {
            c.fillStyle = fill
            c.beginPath()
            c.moveTo(points[0], points[1])
            for (let i = 2; i < points.length; i += 2) c.lineTo(points[i], points[i + 1])
            c.closePath()
            c.fill()
        }
        function line(points, stroke, thickness) {
            c.strokeStyle = stroke
            c.lineWidth = thickness
            c.lineCap = "round"
            c.beginPath()
            c.moveTo(points[0], points[1])
            for (let i = 2; i < points.length; i += 2) c.lineTo(points[i], points[i + 1])
            c.stroke()
        }
        shape([48,78,73,65,86,64,110,51,128,58,151,71,183,80], dark ? "#4b6561" : "#c0d5c9")
        shape([102,81,136,68,147,68,173,56,203,70,217,81], dark ? "#3a544e" : "#9fbfae")
        shape([24,83,52,76,62,67,78,64,91,71,102,73,121,83], dark ? "#86a99a" : "#739b88")
        const tower = dark ? "#cbe1ce" : "#edf2e6"
        const trim = dark ? "#253e37" : "#355b4b"
        shape([66,68,69,46,77,46,80,67], tower)
        shape([68,57,78,54,79,59,67,62], trim)
        shape([68,44,73,39,78,44], trim)
        line([69,46,77,46,77,51,69,51,69,46], trim, 1.6)
        line([67,52,79,52], trim, 1.8)
        const water = dark ? "#688d80" : "#a0b9a9"
        line([18,84,228,84], water, 1.4)
        line([46,89,102,89], water, 1)
        line([118,94,162,94], water, 1)
        line([72,100,92,100], water, 1)
        line([176,89,198,89], water, 1)
    }
}
