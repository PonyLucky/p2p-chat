import QtQuick 6.4
import QtQuick.Controls 6.4
import QtQuick.Layouts 6.4
import QtMultimedia 6.4

Item {
    id: root

    property string peerName: ""
    property string callID: ""
    property bool screenshareActive: false
    property bool micMuted: false
    property string audioError: ""
    property string screenshareError: ""

    SoundEffect { id: sndClick; source: "../../../assets/audio/click.wav" }

    signal hangUp()
    signal screenshareToggled(bool enabled)

    Component.onCompleted: {
        // Register this VideoOutput's sink with Go so it can push screenshare frames.
        if (typeof videoSinkMap !== "undefined") {
            videoSinkMap["sink"] = videoOutput.videoSink
        }
    }

    readonly property color bgBase:      "#232629"
    readonly property color bgNormal:    "#31363b"
    readonly property color bgAlternate: "#3d4248"
    readonly property color textNormal:  "#eff0f1"
    readonly property color textSubtle:  "#9fa4aa"
    readonly property color accent:      "#3daee9"
    readonly property color borderColor: "#54585d"

    Rectangle {
        anchors.fill: parent
        color: root.bgBase

        ColumnLayout {
            anchors.fill: parent
            spacing: 0

            // ── Top bar ───────────────────────────────────────────────────────
            Rectangle {
                Layout.fillWidth: true
                height: 56
                color: root.bgBase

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
                        rightMargin: 20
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
                            text: peerName.length > 0 ? peerName[0].toUpperCase() : "?"
                            font.pixelSize: 15
                            font.bold: true
                            color: "white"
                        }
                    }

                    Column {
                        spacing: 2
                        Label {
                            text: "Appel avec " + peerName
                            font.pixelSize: 15
                            font.bold: true
                            color: root.textNormal
                        }
                        Label {
                            text: root.screenshareActive ? "Partage d'écran actif" : "Audio uniquement"
                            font.pixelSize: 11
                            color: root.screenshareActive ? root.accent : root.textSubtle
                        }
                    }

                    Item { Layout.fillWidth: true }

                    // Timer badge
                    Rectangle {
                        height: 28
                        width: timerLabel.implicitWidth + 20
                        radius: 14
                        color: root.bgAlternate

                        Label {
                            id: timerLabel
                            anchors.centerIn: parent
                            text: "00:00"
                            color: "#27ae60"
                            font.pixelSize: 13
                            font.family: "monospace"
                        }
                    }
                }
            }

            // ── Video / placeholder area ──────────────────────────────────────
            Rectangle {
                Layout.fillWidth: true
                Layout.fillHeight: true
                color: "#18191e"

                VideoOutput {
                    id: videoOutput
                    anchors.fill: parent
                    fillMode: VideoOutput.PreserveAspectFit
                    visible: root.screenshareActive
                }

                Column {
                    anchors.centerIn: parent
                    spacing: 20
                    visible: !root.screenshareActive

                    // Pulsing circle
                    Rectangle {
                        width: 120
                        height: 120
                        radius: 60
                        color: Qt.rgba(61, 174, 233, 0.12)
                        border.color: Qt.rgba(61, 174, 233, 0.3)
                        border.width: 2
                        anchors.horizontalCenter: parent.horizontalCenter

                        SequentialAnimation on scale {
                            running: true
                            loops: Animation.Infinite
                            NumberAnimation { to: 1.06; duration: 900; easing.type: Easing.InOutSine }
                            NumberAnimation { to: 1.00; duration: 900; easing.type: Easing.InOutSine }
                        }

                        Image {
                            anchors.centerIn: parent
                            source: "../../../assets/icons/mic.svg"
                            width: 48
                            height: 48
                            fillMode: Image.PreserveAspectFit
                        }
                    }

                    Label {
                        text: root.audioError !== "" ? "Erreur audio" : "Appel audio en cours"
                        color: root.audioError !== "" ? "#e74c3c" : root.textNormal
                        font.pixelSize: 18
                        font.bold: true
                        anchors.horizontalCenter: parent.horizontalCenter
                    }

                    Label {
                        text: root.audioError !== "" ? root.audioError
                                                     : "Partagez votre écran pour activer la vidéo"
                        color: root.audioError !== "" ? "#e74c3c" : root.textSubtle
                        font.pixelSize: 13
                        wrapMode: Text.WordWrap
                        anchors.horizontalCenter: parent.horizontalCenter
                    }
                }
            }

            // ── Controls bar ─────────────────────────────────────────────────
            Rectangle {
                Layout.fillWidth: true
                height: 80
                color: root.bgBase

                Rectangle {
                    anchors.top: parent.top
                    width: parent.width
                    height: 1
                    color: root.borderColor
                }

                Row {
                    anchors.centerIn: parent
                    spacing: 16

                    // Screenshare toggle
                    Rectangle {
                        width: 160
                        height: 44
                        radius: 22
                        color: root.screenshareActive ? Qt.rgba(61, 174, 233, 0.2)
                               : (ssHover.containsMouse ? root.bgAlternate : root.bgNormal)
                        border.color: root.screenshareActive ? root.accent : root.borderColor
                        border.width: 1

                        Behavior on color { ColorAnimation { duration: 120 } }

                        Row {
                            anchors.centerIn: parent
                            spacing: 8

                            Image {
                                source: "../../../assets/icons/screen_share.svg"
                                width: 16
                                height: 16
                                fillMode: Image.PreserveAspectFit
                                anchors.verticalCenter: parent.verticalCenter
                            }
                            Label {
                                text: root.screenshareActive ? "Arrêter" : "Partager"
                                color: root.screenshareActive ? root.accent : root.textNormal
                                font.pixelSize: 14
                                font.bold: root.screenshareActive
                                anchors.verticalCenter: parent.verticalCenter
                            }
                        }

                        MouseArea {
                            id: ssHover
                            anchors.fill: parent
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            onClicked: {
                                root.screenshareActive = !root.screenshareActive
                                root.screenshareToggled(root.screenshareActive)
                            }
                        }
                    }

                    // Mute toggle
                    Rectangle {
                        width: 140
                        height: 44
                        radius: 22
                        color: root.micMuted ? Qt.rgba(231, 76, 60, 0.2)
                               : (muteHover.containsMouse ? root.bgAlternate : root.bgNormal)
                        border.color: root.micMuted ? "#e74c3c" : root.borderColor
                        border.width: 1

                        Behavior on color { ColorAnimation { duration: 120 } }

                        Row {
                            anchors.centerIn: parent
                            spacing: 8

                            Image {
                                source: root.micMuted ? "../../../assets/icons/mic_off.svg" : "../../../assets/icons/mic.svg"
                                width: 16
                                height: 16
                                fillMode: Image.PreserveAspectFit
                                anchors.verticalCenter: parent.verticalCenter
                            }
                            Label {
                                text: root.micMuted ? "Muet" : "Micro"
                                color: root.micMuted ? "#e74c3c" : root.textNormal
                                font.pixelSize: 14
                                font.bold: root.micMuted
                                anchors.verticalCenter: parent.verticalCenter
                            }
                        }

                        MouseArea {
                            id: muteHover
                            anchors.fill: parent
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            onClicked: {
                                sndClick.play()
                                root.micMuted = !root.micMuted
                                bridge.MuteMic(root.micMuted)
                            }
                        }
                    }

                    // Hang up button
                    Rectangle {
                        width: 140
                        height: 44
                        radius: 22
                        color: hangMouse.containsMouse ? "#c0392b" : "#e74c3c"

                        Behavior on color { ColorAnimation { duration: 100 } }

                        Row {
                            anchors.centerIn: parent
                            spacing: 8

                            Image {
                                source: "../../../assets/icons/call_end.svg"
                                width: 16
                                height: 16
                                fillMode: Image.PreserveAspectFit
                                anchors.verticalCenter: parent.verticalCenter
                            }
                            Label {
                                text: "Raccrocher"
                                color: "white"
                                font.pixelSize: 14
                                font.bold: true
                                anchors.verticalCenter: parent.verticalCenter
                            }
                        }

                        MouseArea {
                            id: hangMouse
                            anchors.fill: parent
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            onClicked: root.hangUp()
                        }
                    }
                }
            }
        }
    }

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
            timerLabel.text = (m < 10 ? "0" : "") + m + ":" + (s < 10 ? "0" : "") + s
        }
    }

    // Auto-hangup 3 s after an audio failure so the user can read the error.
    Timer {
        id: audioFailTimer
        interval: 3000
        repeat: false
        onTriggered: root.hangUp()
    }

    // Watch context properties set by the daemon notification handler.
    property string _shmKey: typeof screenshareSHMKey !== "undefined" ? screenshareSHMKey : ""
    on_ShmKeyChanged: {
        root.screenshareActive = (_shmKey !== "")
        if (_shmKey === "") root.screenshareError = ""
    }

    property string _audioFailedProp: typeof callAudioFailed !== "undefined" ? callAudioFailed : ""
    on_AudioFailedPropChanged: {
        if (_audioFailedProp !== "") {
            root.audioError = _audioFailedProp
            audioFailTimer.start()
        }
    }

    property string _screenshareFailedProp: typeof screenshareFailed !== "undefined" ? screenshareFailed : ""
    on_ScreenshareFailedPropChanged: {
        if (_screenshareFailedProp !== "") {
            root.screenshareError = _screenshareFailedProp
            root.screenshareActive = false
        }
    }
}
