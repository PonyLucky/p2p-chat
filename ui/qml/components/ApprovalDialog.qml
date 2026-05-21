import QtQuick 6.4
import QtQuick.Controls 6.4
import QtQuick.Layouts 6.4

Dialog {
    id: root

    property string peerName: ""
    property string peerKey: ""
    property int peerID: -1

    title: "Nouveau contact"
    modal: true
    standardButtons: Dialog.NoButton
    anchors.centerIn: parent

    background: Rectangle {
        color: "#16213e"
        radius: 8
        border.color: "#e94560"
        border.width: 2
    }

    ColumnLayout {
        anchors.fill: parent
        spacing: 12

        Label {
            text: "👤"
            font.pixelSize: 40
            anchors.horizontalCenter: parent.horizontalCenter
        }

        Label {
            text: "Autoriser " + (peerName || "ce pair") + " ?"
            font.pixelSize: 16
            font.bold: true
            color: "white"
            anchors.horizontalCenter: parent.horizontalCenter
        }

        Label {
            text: "Premier contact — vérifiez l'identité"
            font.pixelSize: 13
            color: "#aaaacc"
            anchors.horizontalCenter: parent.horizontalCenter
        }

        Rectangle {
            Layout.fillWidth: true
            height: 48
            color: "#2a2a4e"
            radius: 4

            Label {
                anchors {
                    fill: parent
                    margins: 8
                }
                text: peerKey
                color: "#66aaff"
                font.family: "monospace"
                font.pixelSize: 10
                wrapMode: Text.WrapAnywhere
                elide: Text.ElideRight
            }
        }

        RowLayout {
            Layout.fillWidth: true
            spacing: 12

            Button {
                Layout.fillWidth: true
                text: "✓ Approuver"
                background: Rectangle {
                    color: parent.down ? "#2e7d32" : "#4caf50"
                    radius: 4
                }
                contentItem: Label {
                    text: parent.text
                    color: "white"
                    horizontalAlignment: Text.AlignHCenter
                }
                onClicked: {
                    root.approved(peerID)
                    root.close()
                }
            }

            Button {
                Layout.fillWidth: true
                text: "✗ Rejeter"
                background: Rectangle {
                    color: parent.down ? "#b71c1c" : "#e53935"
                    radius: 4
                }
                contentItem: Label {
                    text: parent.text
                    color: "white"
                    horizontalAlignment: Text.AlignHCenter
                }
                onClicked: {
                    root.rejected(peerID)
                    root.close()
                }
            }

            Button {
                text: "🚫"
                ToolTip.text: "Bloquer"
                ToolTip.visible: hovered
                background: Rectangle {
                    color: parent.down ? "#4a1a2e" : "#6a1a3e"
                    radius: 4
                }
                onClicked: {
                    root.blocked(peerID)
                    root.close()
                }
            }
        }
    }

    signal approved(int peerID)
    signal rejected(int peerID)
    signal blocked(int peerID)
}
