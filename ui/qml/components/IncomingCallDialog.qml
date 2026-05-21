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

    background: Rectangle {
        color: "#16213e"
        radius: 8
        border.color: "#0f3460"
        border.width: 2
    }

    ColumnLayout {
        anchors.fill: parent
        spacing: 16

        Label {
            text: "📞"
            font.pixelSize: 48
            anchors.horizontalCenter: parent.horizontalCenter
        }

        Label {
            text: (peerName || "Un pair") + " vous appelle"
            font.pixelSize: 16
            color: "white"
            anchors.horizontalCenter: parent.horizontalCenter
        }

        Label {
            text: "Type : " + (callType === "audio" ? "Audio" : "Audio + Partage d'écran")
            font.pixelSize: 13
            color: "#aaaacc"
            anchors.horizontalCenter: parent.horizontalCenter
        }

        RowLayout {
            Layout.fillWidth: true
            spacing: 16

            Button {
                Layout.fillWidth: true
                text: "✓ Accepter"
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
                    root.accepted()
                    root.close()
                }
            }

            Button {
                Layout.fillWidth: true
                text: "✗ Refuser"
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
                    root.rejected()
                    root.close()
                }
            }
        }
    }

    signal accepted()
    signal rejected()

    // Auto-ring animation
    SequentialAnimation {
        running: root.visible
        loops: Animation.Infinite
        NumberAnimation {
            target: root
            property: "opacity"
            from: 1.0; to: 0.85
            duration: 500
        }
        NumberAnimation {
            target: root
            property: "opacity"
            from: 0.85; to: 1.0
            duration: 500
        }
    }
}
