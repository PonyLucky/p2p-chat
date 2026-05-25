import QtQuick 6.4
import QtQuick.Controls 6.4
import QtQuick.Layouts 6.4

Dialog {
    id: root

    signal confirmed()

    property string peerName: ""

    title: "Supprimer le pair"
    modal: true
    standardButtons: Dialog.NoButton
    parent: Overlay.overlay
    anchors.centerIn: parent
    padding: 24

    readonly property color bgNormal:    "#31363b"
    readonly property color bgAlternate: "#3d4248"
    readonly property color textNormal:  "#eff0f1"
    readonly property color textSubtle:  "#9fa4aa"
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
        width: 320

        // Icon
        Rectangle {
            width: 56
            height: 56
            radius: 28
            color: "#c0392b"
            Layout.alignment: Qt.AlignHCenter

            Image {
                anchors.centerIn: parent
                source: "../../../assets/icons/delete.svg"
                width: 28
                height: 28
                fillMode: Image.PreserveAspectFit
            }
        }

        Label {
            text: "Supprimer " + (root.peerName || "ce pair") + " ?"
            font.pixelSize: 16
            font.bold: true
            color: root.textNormal
            Layout.alignment: Qt.AlignHCenter
            horizontalAlignment: Text.AlignHCenter
            wrapMode: Text.WordWrap
            Layout.fillWidth: true
        }

        Label {
            text: "Toutes les données de ce pair seront supprimées\ndéfinitivement : messages, clé publique et historique."
            font.pixelSize: 13
            color: root.textSubtle
            Layout.alignment: Qt.AlignHCenter
            horizontalAlignment: Text.AlignHCenter
            wrapMode: Text.WordWrap
            Layout.fillWidth: true
        }

        RowLayout {
            Layout.fillWidth: true
            spacing: 10

            Rectangle {
                Layout.fillWidth: true
                height: 40
                radius: 20
                color: deleteMouse.containsMouse ? "#a93226" : "#c0392b"
                Behavior on color { ColorAnimation { duration: 100 } }

                Label {
                    anchors.centerIn: parent
                    text: "Supprimer"
                    color: "white"
                    font.pixelSize: 13
                    font.bold: true
                }

                MouseArea {
                    id: deleteMouse
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: {
                        root.close()
                        root.confirmed()
                    }
                }
            }

            Rectangle {
                Layout.fillWidth: true
                height: 40
                radius: 20
                color: cancelMouse.containsMouse ? "#4a5057" : root.bgAlternate
                border.color: cancelMouse.containsMouse ? "transparent" : root.borderColor
                border.width: 1
                Behavior on color { ColorAnimation { duration: 100 } }

                Label {
                    anchors.centerIn: parent
                    text: "Annuler"
                    color: root.textNormal
                    font.pixelSize: 13
                }

                MouseArea {
                    id: cancelMouse
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: root.close()
                }
            }
        }
    }
}
