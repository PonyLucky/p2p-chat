import QtQuick 6.4
import QtQuick.Controls 6.4
import QtQuick.Layouts 6.4

import "../components"

Item {
    id: root

    signal peerSelected(int peerID, string peerName)
    signal callRequested(int peerID, string peerName)
    signal settingsRequested()

    RowLayout {
        anchors.fill: parent
        spacing: 0

        // Left panel: peer list
        Rectangle {
            Layout.preferredWidth: 280
            Layout.fillHeight: true
            color: "#16213e"

            ColumnLayout {
                anchors.fill: parent
                spacing: 0

                // Header
                Rectangle {
                    Layout.fillWidth: true
                    height: 56
                    color: "#0f3460"

                    RowLayout {
                        anchors {
                            fill: parent
                            margins: 12
                        }

                        Label {
                            text: "p2p-chat"
                            font.pixelSize: 18
                            font.bold: true
                            color: "#e94560"
                        }

                        Item { Layout.fillWidth: true }

                        ToolButton {
                            text: "⚙"
                            font.pixelSize: 18
                            ToolTip.text: "Paramètres"
                            ToolTip.visible: hovered
                            onClicked: root.settingsRequested()
                        }
                    }
                }

                // Search bar
                Rectangle {
                    Layout.fillWidth: true
                    height: 40
                    color: "#1a1a2e"

                    TextField {
                        id: searchField
                        anchors {
                            fill: parent
                            margins: 6
                        }
                        placeholderText: "Rechercher..."
                        background: Rectangle {
                            color: "#2a2a4e"
                            radius: 4
                        }
                        color: "white"
                        font.pixelSize: 13
                    }
                }

                // Peer list
                ListView {
                    id: peerList
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    model: peerModel
                    clip: true

                    delegate: PeerCard {
                        width: peerList.width
                        peerID: model.peerId
                        displayName: model.displayName
                        hostname: model.hostname
                        status: model.status
                        onSelected: root.peerSelected(peerID, displayName)
                        onCallClicked: root.callRequested(peerID, displayName)
                        visible: searchField.text === "" ||
                                 displayName.toLowerCase().includes(searchField.text.toLowerCase())
                    }

                    ScrollBar.vertical: ScrollBar {}
                }
            }
        }

        // Divider
        Rectangle {
            Layout.preferredWidth: 1
            Layout.fillHeight: true
            color: "#0f3460"
        }

        // Right panel: chat
        Rectangle {
            Layout.fillWidth: true
            Layout.fillHeight: true
            color: "#1a1a2e"

            ColumnLayout {
                anchors.fill: parent
                spacing: 0

                // Chat header
                Rectangle {
                    Layout.fillWidth: true
                    height: 56
                    color: "#16213e"
                    visible: activePeerID >= 0

                    Label {
                        anchors {
                            left: parent.left
                            leftMargin: 16
                            verticalCenter: parent.verticalCenter
                        }
                        text: activePeerName
                        font.pixelSize: 16
                        font.bold: true
                        color: "white"
                    }
                }

                // Placeholder when no peer selected
                Item {
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    visible: activePeerID < 0

                    Column {
                        anchors.centerIn: parent
                        spacing: 12

                        Label {
                            anchors.horizontalCenter: parent.horizontalCenter
                            text: "💬"
                            font.pixelSize: 48
                        }
                        Label {
                            text: "Sélectionnez un pair pour démarrer"
                            color: "#666688"
                            font.pixelSize: 15
                        }
                    }
                }

                // Message list
                ListView {
                    id: messageList
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    model: messageModel
                    clip: true
                    visible: activePeerID >= 0
                    verticalLayoutDirection: ListView.BottomToTop

                    delegate: MessageBubble {
                        width: messageList.width
                        direction: model.direction
                        content: model.content
                        sentAt: model.sentAt
                        delivered: model.delivered
                    }

                    ScrollBar.vertical: ScrollBar {}
                }

                // Message input
                Rectangle {
                    Layout.fillWidth: true
                    height: 56
                    color: "#16213e"
                    visible: activePeerID >= 0

                    RowLayout {
                        anchors {
                            fill: parent
                            margins: 8
                        }
                        spacing: 8

                        TextField {
                            id: messageInput
                            Layout.fillWidth: true
                            placeholderText: "Votre message..."
                            color: "white"
                            background: Rectangle {
                                color: "#2a2a4e"
                                radius: 20
                            }
                            font.pixelSize: 14
                            Keys.onReturnPressed: sendButton.clicked()
                        }

                        Button {
                            id: sendButton
                            text: "Envoyer"
                            enabled: messageInput.text.trim() !== ""
                            onClicked: {
                                if (messageInput.text.trim() !== "") {
                                    bridge.sendMessage(activePeerID, messageInput.text.trim())
                                    messageInput.text = ""
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}
