import QtQuick 6.4
import QtQuick.Controls 6.4
import QtQuick.Layouts 6.4

Dialog {
    id: root

    property string callID: ""
    property string callType: "audio"
    property string peerName: ""

    title: "Appel entrant"
    modal: true
    standardButtons: Dialog.NoButton
    anchors.centerIn: parent
    padding: 28

    readonly property color bgNormal:    "#31363b"
    readonly property color bgAlternate: "#3d4248"
    readonly property color textNormal:  "#eff0f1"
    readonly property color textSubtle:  "#9fa4aa"
    readonly property color accent:      "#3daee9"
    readonly property color borderColor: "#54585d"

    background: Rectangle {
        color: root.bgNormal
        radius: 10
        border.color: root.borderColor
        border.width: 1
    }

    ColumnLayout {
        anchors.fill: parent
        spacing: 20
        width: 300

        // Pulsing ring avatar
        Item {
            Layout.alignment: Qt.AlignHCenter
            width: 80
            height: 80

            Rectangle {
                id: ring
                anchors.centerIn: parent
                width: 80; height: 80
                radius: 40
                color: "transparent"
                border.color: "#27ae60"
                border.width: 3
                opacity: 0.0

                SequentialAnimation on opacity {
                    running: root.visible
                    loops: Animation.Infinite
                    NumberAnimation { to: 0.7; duration: 600; easing.type: Easing.OutQuad }
                    NumberAnimation { to: 0.0; duration: 600; easing.type: Easing.InQuad }
                }
                SequentialAnimation on scale {
                    running: root.visible
                    loops: Animation.Infinite
                    NumberAnimation { to: 1.3; duration: 1200; easing.type: Easing.OutQuad }
                    NumberAnimation { to: 1.0; duration: 0 }
                }
            }

            Rectangle {
                anchors.centerIn: parent
                width: 64; height: 64
                radius: 32
                color: "#27ae60"

                Text {
                    anchors.centerIn: parent
                    text: "📞"
                    font.pixelSize: 28
                }
            }
        }

        Label {
            text: (peerName || "Un pair") + " vous appelle"
            font.pixelSize: 17
            font.bold: true
            color: root.textNormal
            Layout.alignment: Qt.AlignHCenter
        }

        Label {
            text: callType === "audio" ? "Appel audio" : "Audio + Partage d'écran"
            font.pixelSize: 13
            color: root.textSubtle
            Layout.alignment: Qt.AlignHCenter
        }

        RowLayout {
            Layout.fillWidth: true
            spacing: 14

            // Accept
            Rectangle {
                Layout.fillWidth: true
                height: 44
                radius: 22
                color: acceptMouse.containsMouse ? "#219a52" : "#27ae60"
                Behavior on color { ColorAnimation { duration: 100 } }

                Row {
                    anchors.centerIn: parent
                    spacing: 8
                    Text {
                        text: "📞"
                        font.pixelSize: 16
                        anchors.verticalCenter: parent.verticalCenter
                    }
                    Label {
                        text: "Accepter"
                        color: "white"
                        font.pixelSize: 14
                        font.bold: true
                        anchors.verticalCenter: parent.verticalCenter
                    }
                }

                MouseArea {
                    id: acceptMouse
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: root.accept()
                }
            }

            // Reject
            Rectangle {
                Layout.fillWidth: true
                height: 44
                radius: 22
                color: rejectMouse2.containsMouse ? "#c0392b" : "#e74c3c"
                Behavior on color { ColorAnimation { duration: 100 } }

                Row {
                    anchors.centerIn: parent
                    spacing: 8
                    Text {
                        text: "📵"
                        font.pixelSize: 16
                        anchors.verticalCenter: parent.verticalCenter
                    }
                    Label {
                        text: "Refuser"
                        color: "white"
                        font.pixelSize: 14
                        font.bold: true
                        anchors.verticalCenter: parent.verticalCenter
                    }
                }

                MouseArea {
                    id: rejectMouse2
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: root.reject()
                }
            }
        }
    }
}
