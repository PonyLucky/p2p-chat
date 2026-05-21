import QtQuick 6.4
import QtQuick.Layouts 6.4
import QtQuick.Controls 6.4

Item {
    id: root

    property string direction: "out"  // "in" | "out"
    property string content: ""
    property string sentAt: ""
    property bool delivered: false

    height: bubble.height + 8

    Rectangle {
        id: bubble
        width: Math.min(contentLabel.implicitWidth + 24, parent.width * 0.72)
        height: contentLabel.implicitHeight + 20
        radius: 12
        color: direction === "out" ? "#0f3460" : "#2a2a4e"

        anchors {
            right: direction === "out" ? parent.right : undefined
            left: direction === "in" ? parent.left : undefined
            rightMargin: direction === "out" ? 12 : 0
            leftMargin: direction === "in" ? 12 : 0
            verticalCenter: parent.verticalCenter
        }

        Column {
            anchors {
                fill: parent
                margins: 10
            }
            spacing: 4

            Label {
                id: contentLabel
                text: content
                color: "white"
                font.pixelSize: 14
                wrapMode: Text.WordWrap
                width: bubble.width - 20
            }

            Row {
                spacing: 4
                anchors.right: parent.right

                Label {
                    text: sentAt
                    color: "#888899"
                    font.pixelSize: 10
                }

                Label {
                    visible: direction === "out"
                    text: delivered ? "✓✓" : "✓"
                    color: delivered ? "#4caf50" : "#888899"
                    font.pixelSize: 10
                }
            }
        }
    }
}
