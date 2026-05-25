import QtQuick 6.4
import QtQuick.Controls 6.4
import QtQuick.Layouts 6.4

Rectangle {
    id: root

    property int peerID: -1
    property string displayName: ""
    property string hostname: ""
    property string status: "offline"

    signal selected()
    signal callClicked()

    readonly property color bgBase:      "#232629"
    readonly property color bgHover:     "#2d3136"
    readonly property color bgAlternate: "#3d4248"
    readonly property color textNormal:  "#eff0f1"
    readonly property color textSubtle:  "#9fa4aa"
    readonly property color accent:      "#3daee9"

    height: 64
    color: mouseArea.containsMouse ? bgHover : "transparent"
    radius: 6

    Behavior on color { ColorAnimation { duration: 100 } }

    MouseArea {
        id: mouseArea
        anchors.fill: parent
        hoverEnabled: true
        cursorShape: Qt.PointingHandCursor
        onClicked: root.selected()
    }

    RowLayout {
        anchors {
            fill: parent
            leftMargin: 12
            rightMargin: 8
            topMargin: 8
            bottomMargin: 8
        }
        spacing: 12

        // Avatar
        Rectangle {
            width: 40
            height: 40
            radius: 20
            color: avatarColor()

            Label {
                anchors.centerIn: parent
                text: displayName.length > 0 ? displayName[0].toUpperCase() : "?"
                font.pixelSize: 16
                font.bold: true
                color: "white"
            }

            // Online indicator dot
            Rectangle {
                width: 12
                height: 12
                radius: 6
                color: status === "connected"  ? "#27ae60" :
                       status === "discovered" ? "#f67400" : "#54585d"
                border.color: root.bgBase
                border.width: 2
                anchors {
                    bottom: parent.bottom
                    right: parent.right
                }
            }
        }

        // Text
        Column {
            Layout.fillWidth: true
            spacing: 3

            Label {
                text: displayName || "Inconnu"
                font.pixelSize: 14
                font.weight: Font.Medium
                color: root.textNormal
                elide: Text.ElideRight
                width: parent.width
            }

            Label {
                text: hostname
                font.pixelSize: 12
                color: root.textSubtle
                elide: Text.ElideRight
                width: parent.width
            }
        }

        // Call button (hover only, connected only)
        Rectangle {
            width: 32
            height: 32
            radius: 16
            visible: mouseArea.containsMouse && status === "connected"
            color: callMouse.containsMouse ? "#27ae60" : root.bgAlternate

            Behavior on color { ColorAnimation { duration: 100 } }

            Image {
                anchors.centerIn: parent
                source: "../../../assets/icons/call.svg"
                width: 16
                height: 16
                fillMode: Image.PreserveAspectFit
            }

            MouseArea {
                id: callMouse
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.PointingHandCursor
                onClicked: {
                    mouse.accepted = true
                    root.callClicked()
                }
            }

            ToolTip.text: "Appeler"
            ToolTip.visible: callMouse.containsMouse
            ToolTip.delay: 400
        }
    }

    function avatarColor() {
        // Stable color derived from name
        var colors = ["#3daee9", "#8e44ad", "#16a085", "#d35400", "#2980b9", "#27ae60"]
        var idx = 0
        for (var i = 0; i < displayName.length; i++) idx += displayName.charCodeAt(i)
        return colors[idx % colors.length]
    }
}
