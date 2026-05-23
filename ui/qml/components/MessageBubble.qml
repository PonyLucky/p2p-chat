import QtQuick 6.4
import QtQuick.Layouts 6.4
import QtQuick.Controls 6.4

Item {
    id: root

    property string direction: "out"
    property string content: ""
    property string sentAt: ""
    property bool delivered: false

    readonly property bool isOut: direction === "out"

    height: bubble.height + 10

    Rectangle {
        id: bubble
        width: Math.max(Math.min(contentLabel.implicitWidth + 28, parent.width * 0.74), metaRow.implicitWidth + 28)
        height: contentLabel.implicitHeight + metaRow.height + 24
        radius: 14
        // Flatten one corner to indicate direction
        property real tl: isOut ? 14 : 4
        property real tr: isOut ? 4  : 14
        property real bl: 14
        property real br: 14

        color: isOut ? "#3daee9" : "#3d4248"

        anchors {
            right: isOut ? parent.right : undefined
            left:  isOut ? undefined    : parent.left
            rightMargin: isOut ? 8  : 0
            leftMargin:  isOut ? 0  : 8
            verticalCenter: parent.verticalCenter
        }

        Column {
            anchors {
                fill: parent
                topMargin: 10
                bottomMargin: 8
                leftMargin: 14
                rightMargin: 14
            }
            spacing: 4

            Label {
                id: contentLabel
                text: content
                color: "white"
                font.pixelSize: 14
                wrapMode: Text.WordWrap
                width: bubble.width - 28
            }

            Row {
                id: metaRow
                spacing: 4
                anchors.right: parent.right

                Label {
                    text: sentAt
                    color: isOut ? Qt.rgba(1, 1, 1, 0.65) : "#9fa4aa"
                    font.pixelSize: 11
                }

                Label {
                    visible: isOut
                    text: delivered ? "✓✓" : "✓"
                    color: delivered ? Qt.rgba(1, 1, 1, 0.9) : Qt.rgba(1, 1, 1, 0.5)
                    font.pixelSize: 11
                }
            }
        }
    }
}
