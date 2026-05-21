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

    height: 64
    color: mouseArea.containsMouse ? "#1e2a4a" : "transparent"

    MouseArea {
        id: mouseArea
        anchors.fill: parent
        hoverEnabled: true
        onClicked: root.selected()
    }

    RowLayout {
        anchors {
            fill: parent
            leftMargin: 12
            rightMargin: 12
        }
        spacing: 10

        // Avatar / status indicator
        Rectangle {
            width: 40
            height: 40
            radius: 20
            color: statusColor()

            Label {
                anchors.centerIn: parent
                text: displayName.length > 0 ? displayName[0].toUpperCase() : "?"
                font.pixelSize: 18
                font.bold: true
                color: "white"
            }

            // Online indicator
            Rectangle {
                width: 10
                height: 10
                radius: 5
                color: status === "connected" ? "#4caf50" :
                       status === "discovered" ? "#ff9800" : "#555577"
                border.color: "#16213e"
                border.width: 2
                anchors {
                    bottom: parent.bottom
                    right: parent.right
                }
            }
        }

        // Name and hostname
        Column {
            Layout.fillWidth: true
            spacing: 2

            Label {
                text: displayName
                font.pixelSize: 14
                font.bold: true
                color: "white"
                elide: Text.ElideRight
                width: parent.width
            }

            Label {
                text: hostname
                font.pixelSize: 11
                color: "#888899"
                elide: Text.ElideRight
                width: parent.width
            }
        }

        // Call button (visible on hover)
        ToolButton {
            text: "📞"
            font.pixelSize: 16
            visible: mouseArea.containsMouse && status === "connected"
            ToolTip.text: "Appeler"
            ToolTip.visible: hovered
            onClicked: root.callClicked()
        }
    }

    // Bottom divider
    Rectangle {
        anchors.bottom: parent.bottom
        width: parent.width
        height: 1
        color: "#1e2a4a"
    }

    function statusColor() {
        switch (status) {
            case "connected":  return "#0f3460"
            case "discovered": return "#1a3a20"
            default:           return "#2a2a4e"
        }
    }
}
