import QtQuick 6.4
import QtQuick.Controls 6.4
import QtQuick.Layouts 6.4
import QtMultimedia 6.4

Item {
    id: root

    property string peerName: ""
    property string callID: ""
    property bool screenshareActive: false

    signal hangUp()
    signal screenshareToggled(bool enabled)

    Rectangle {
        anchors.fill: parent
        color: "#0d0d1a"

        ColumnLayout {
            anchors.fill: parent
            spacing: 0

            // Top bar
            Rectangle {
                Layout.fillWidth: true
                height: 56
                color: "#16213e"

                RowLayout {
                    anchors {
                        fill: parent
                        margins: 12
                    }

                    Label {
                        text: "Appel avec " + peerName
                        font.pixelSize: 16
                        font.bold: true
                        color: "white"
                    }

                    Item { Layout.fillWidth: true }

                    // Call timer
                    Label {
                        id: callTimer
                        text: "00:00"
                        color: "#4caf50"
                        font.pixelSize: 14
                        font.family: "monospace"
                    }
                }
            }

            // Screenshare video area
            Rectangle {
                Layout.fillWidth: true
                Layout.fillHeight: true
                color: "#050510"

                VideoOutput {
                    id: videoOutput
                    anchors.fill: parent
                    fillMode: VideoOutput.PreserveAspectFit
                    visible: root.screenshareActive
                }

                // Placeholder when no screenshare
                Column {
                    anchors.centerIn: parent
                    spacing: 16
                    visible: !root.screenshareActive

                    Label {
                        anchors.horizontalCenter: parent.horizontalCenter
                        text: "🎙"
                        font.pixelSize: 64
                    }
                    Label {
                        text: "Appel audio actif"
                        color: "#4caf50"
                        font.pixelSize: 18
                        anchors.horizontalCenter: parent.horizontalCenter
                    }
                    Label {
                        text: "Partagez votre écran pour la vidéo"
                        color: "#666688"
                        font.pixelSize: 13
                        anchors.horizontalCenter: parent.horizontalCenter
                    }
                }
            }

            // Controls bar
            Rectangle {
                Layout.fillWidth: true
                height: 72
                color: "#16213e"

                RowLayout {
                    anchors.centerIn: parent
                    spacing: 24

                    // Screenshare button
                    Button {
                        text: root.screenshareActive ? "Arrêter partage" : "Partager écran"
                        icon.name: "video-display"
                        checkable: true
                        checked: root.screenshareActive
                        highlighted: root.screenshareActive
                        onClicked: {
                            root.screenshareActive = !root.screenshareActive
                            root.screenshareToggled(root.screenshareActive)
                        }
                    }

                    // Hang up button
                    Button {
                        text: "Raccrocher"
                        highlighted: true
                        background: Rectangle {
                            color: parent.down ? "#b71c1c" : "#e53935"
                            radius: 4
                        }
                        contentItem: Label {
                            text: parent.text
                            color: "white"
                            font.pixelSize: 14
                            horizontalAlignment: Text.AlignHCenter
                            verticalAlignment: Text.AlignVCenter
                        }
                        onClicked: root.hangUp()
                    }
                }
            }
        }
    }

    // Call timer
    Timer {
        id: timerTick
        interval: 1000
        repeat: true
        running: true
        property int seconds: 0
        onTriggered: {
            seconds++
            var m = Math.floor(seconds / 60)
            var s = seconds % 60
            callTimer.text = (m < 10 ? "0" : "") + m + ":" + (s < 10 ? "0" : "") + s
        }
    }

    // Connect screenshare stream
    Connections {
        target: null
        function onScreenshareSHMKeyChanged() {
            if (typeof screenshareSHMKey !== "undefined" && screenshareSHMKey !== "") {
                root.screenshareActive = true
            }
        }
    }
}
