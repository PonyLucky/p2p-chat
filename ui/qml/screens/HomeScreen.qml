import QtQuick 6.4
import QtQuick.Controls 6.4
import QtQuick.Layouts 6.4

import "../components"

Item {
    id: root

    signal peerSelected(int peerID, string peerName)
    signal callRequested(int peerID, string peerName)
    signal settingsRequested()

    // Inherit palette from root window
    readonly property color bgBase:       "#232629"
    readonly property color bgNormal:     "#31363b"
    readonly property color bgAlternate:  "#3d4248"
    readonly property color textNormal:   "#eff0f1"
    readonly property color textSubtle:   "#9fa4aa"
    readonly property color accent:       "#3daee9"
    readonly property color accentHover:  "#5bc4f5"
    readonly property color borderColor:  "#54585d"

    RowLayout {
        anchors.fill: parent
        spacing: 0

        // ── Sidebar ──────────────────────────────────────────────────────────
        Rectangle {
            Layout.preferredWidth: 288
            Layout.fillHeight: true
            color: root.bgBase

            ColumnLayout {
                anchors.fill: parent
                spacing: 0

                // Header
                Rectangle {
                    Layout.fillWidth: true
                    height: 56
                    color: root.bgBase

                    RowLayout {
                        anchors {
                            fill: parent
                            leftMargin: 16
                            rightMargin: 8
                            topMargin: 0
                            bottomMargin: 0
                        }
                        spacing: 8

                        Column {
                            spacing: 2
                            Label {
                                text: "p2p-chat"
                                font.pixelSize: 16
                                font.bold: true
                                color: root.textNormal
                            }
                            Label {
                                text: "Réseau local"
                                font.pixelSize: 11
                                color: root.textSubtle
                            }
                        }

                        Item { Layout.fillWidth: true }

                        // Settings button
                        RoundButton {
                            id: settingsBtn
                            width: 36
                            height: 36
                            flat: true
                            ToolTip.text: "Paramètres"
                            ToolTip.visible: hovered
                            ToolTip.delay: 600
                            onClicked: root.settingsRequested()

                            contentItem: Text {
                                text: "⚙"
                                font.pixelSize: 16
                                color: settingsBtn.hovered ? root.accent : root.textSubtle
                                horizontalAlignment: Text.AlignHCenter
                                verticalAlignment: Text.AlignVCenter
                            }
                            background: Rectangle {
                                radius: 18
                                color: settingsBtn.hovered ? Qt.rgba(61, 174, 233, 0.12) : "transparent"
                            }
                        }
                    }
                }

                // Divider
                Rectangle { Layout.fillWidth: true; height: 1; color: root.borderColor }

                // Search bar
                Rectangle {
                    Layout.fillWidth: true
                    height: 52
                    color: root.bgBase

                    TextField {
                        id: searchField
                        anchors {
                            fill: parent
                            margins: 10
                        }
                        placeholderText: "Rechercher un pair…"
                        leftPadding: 32
                        font.pixelSize: 13
                        color: root.textNormal
                        placeholderTextColor: root.textSubtle
                        selectByMouse: true

                        background: Rectangle {
                            color: searchField.activeFocus ? root.bgNormal : root.bgAlternate
                            radius: 6
                            border.color: searchField.activeFocus ? root.accent : "transparent"
                            border.width: 1

                            Behavior on border.color {
                                ColorAnimation { duration: 120 }
                            }
                            Behavior on color {
                                ColorAnimation { duration: 120 }
                            }

                            Text {
                                x: 10
                                anchors.verticalCenter: parent.verticalCenter
                                text: "🔍"
                                font.pixelSize: 13
                                opacity: 0.5
                            }
                        }
                    }
                }

                // Peer list label
                Label {
                    text: "Pairs disponibles"
                    font.pixelSize: 11
                    font.capitalization: Font.AllUppercase
                    color: root.textSubtle
                    leftPadding: 16
                    bottomPadding: 6
                    topPadding: 4
                }

                // Peer list
                ListView {
                    id: peerList
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    model: peerModel
                    clip: true
                    spacing: 2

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

                    ScrollBar.vertical: ScrollBar {
                        policy: ScrollBar.AsNeeded
                    }
                }
            }
        }

        // ── Vertical divider ─────────────────────────────────────────────────
        Rectangle {
            Layout.preferredWidth: 1
            Layout.fillHeight: true
            color: root.borderColor
        }

        // ── Chat area ────────────────────────────────────────────────────────
        Rectangle {
            Layout.fillWidth: true
            Layout.fillHeight: true
            color: root.bgNormal

            ColumnLayout {
                anchors.fill: parent
                spacing: 0

                // Chat header
                Rectangle {
                    Layout.fillWidth: true
                    height: 56
                    color: root.bgNormal
                    visible: activePeerID >= 0

                    Rectangle {
                        anchors.bottom: parent.bottom
                        width: parent.width
                        height: 1
                        color: root.borderColor
                    }

                    RowLayout {
                        anchors {
                            fill: parent
                            leftMargin: 20
                            rightMargin: 16
                        }
                        spacing: 12

                        // Peer avatar
                        Rectangle {
                            width: 36
                            height: 36
                            radius: 18
                            color: root.accent

                            Label {
                                anchors.centerIn: parent
                                text: activePeerName.length > 0 ? activePeerName[0].toUpperCase() : "?"
                                font.pixelSize: 15
                                font.bold: true
                                color: "white"
                            }
                        }

                        Column {
                            Layout.fillWidth: true
                            spacing: 2
                            Label {
                                text: activePeerName
                                font.pixelSize: 15
                                font.bold: true
                                color: root.textNormal
                            }
                            Label {
                                text: "En ligne"
                                font.pixelSize: 11
                                color: "#27ae60"
                            }
                        }
                    }
                }

                // Placeholder when no peer selected
                Item {
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    visible: activePeerID < 0

                    Column {
                        anchors.centerIn: parent
                        spacing: 16

                        Rectangle {
                            width: 80
                            height: 80
                            radius: 40
                            color: root.bgAlternate
                            anchors.horizontalCenter: parent.horizontalCenter

                            Text {
                                anchors.centerIn: parent
                                text: "💬"
                                font.pixelSize: 36
                            }
                        }

                        Label {
                            text: "Sélectionnez un pair"
                            color: root.textNormal
                            font.pixelSize: 16
                            font.bold: true
                            anchors.horizontalCenter: parent.horizontalCenter
                        }

                        Label {
                            text: "Choisissez un contact dans la liste pour démarrer\nune conversation chiffrée de bout en bout."
                            color: root.textSubtle
                            font.pixelSize: 13
                            horizontalAlignment: Text.AlignHCenter
                            anchors.horizontalCenter: parent.horizontalCenter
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
                    topMargin: 12
                    bottomMargin: 12
                    leftMargin: 8
                    rightMargin: 8

                    onCountChanged: Qt.callLater(positionViewAtEnd)

                    delegate: MessageBubble {
                        width: messageList.width - 16
                        direction: model.direction
                        content: model.content
                        sentAt: model.sentAt
                        delivered: model.delivered
                    }

                    ScrollBar.vertical: ScrollBar {
                        policy: ScrollBar.AsNeeded
                    }
                }

                // Message input bar
                Rectangle {
                    Layout.fillWidth: true
                    height: 64
                    color: root.bgNormal
                    visible: activePeerID >= 0

                    Rectangle {
                        anchors.top: parent.top
                        width: parent.width
                        height: 1
                        color: root.borderColor
                    }

                    RowLayout {
                        anchors {
                            fill: parent
                            leftMargin: 16
                            rightMargin: 16
                            topMargin: 10
                            bottomMargin: 10
                        }
                        spacing: 10

                        TextField {
                            id: messageInput
                            Layout.fillWidth: true
                            placeholderText: "Écrivez un message…"
                            color: root.textNormal
                            placeholderTextColor: root.textSubtle
                            font.pixelSize: 14
                            selectByMouse: true
                            leftPadding: 14
                            rightPadding: 14

                            background: Rectangle {
                                color: messageInput.activeFocus ? root.bgAlternate : root.bgBase
                                radius: 20
                                border.color: messageInput.activeFocus ? root.accent : root.borderColor
                                border.width: 1

                                Behavior on border.color {
                                    ColorAnimation { duration: 120 }
                                }
                            }

                            Keys.onReturnPressed: sendMessage()
                        }

                        // Send button
                        Rectangle {
                            id: sendBtn
                            width: 38
                            height: 38
                            radius: 19
                            color: messageInput.text.trim() !== ""
                                   ? (sendMouse.containsMouse ? root.accentHover : root.accent)
                                   : root.bgAlternate

                            Behavior on color { ColorAnimation { duration: 120 } }

                            Text {
                                anchors.centerIn: parent
                                text: "↑"
                                font.pixelSize: 18
                                font.bold: true
                                color: messageInput.text.trim() !== "" ? "white" : root.textSubtle
                            }

                            MouseArea {
                                id: sendMouse
                                anchors.fill: parent
                                hoverEnabled: true
                                enabled: messageInput.text.trim() !== ""
                                cursorShape: enabled ? Qt.PointingHandCursor : Qt.ArrowCursor
                                onClicked: sendMessage()
                            }
                        }
                    }
                }
            }
        }
    }

    function sendMessage() {
        var msg = messageInput.text.trim()
        if (msg !== "") {
            bridge.SendMessage(activePeerID, msg)
            messageInput.text = ""
        }
    }
}
