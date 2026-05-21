import QtQuick 6.4
import QtQuick.Controls 6.4
import QtQuick.Layouts 6.4

Item {
    id: root

    signal back()

    Rectangle {
        anchors.fill: parent
        color: "#1a1a2e"

        ColumnLayout {
            anchors {
                fill: parent
                margins: 24
            }
            spacing: 16

            // Header
            RowLayout {
                Layout.fillWidth: true

                Button {
                    text: "← Retour"
                    flat: true
                    onClicked: root.back()
                }

                Label {
                    text: "Paramètres"
                    font.pixelSize: 22
                    font.bold: true
                    color: "white"
                }
            }

            // Settings form
            ScrollView {
                Layout.fillWidth: true
                Layout.fillHeight: true
                clip: true

                ColumnLayout {
                    width: parent.width
                    spacing: 20

                    // Identity section
                    GroupBox {
                        Layout.fillWidth: true
                        title: "Identité"
                        label: Label {
                            text: parent.title
                            color: "#e94560"
                            font.pixelSize: 14
                            font.bold: true
                        }

                        ColumnLayout {
                            anchors.fill: parent
                            spacing: 8

                            Label { text: "Nom affiché"; color: "#aaaacc" }
                            TextField {
                                id: displayNameField
                                Layout.fillWidth: true
                                placeholderText: "Votre nom..."
                                color: "white"
                                background: Rectangle {
                                    color: "#2a2a4e"
                                    radius: 4
                                }
                                onEditingFinished: {
                                    bridge.setConfig("identity.display_name", text)
                                }
                            }

                            Label { text: "Clé publique"; color: "#aaaacc" }
                            TextArea {
                                Layout.fillWidth: true
                                readOnly: true
                                color: "#66aaff"
                                background: Rectangle { color: "#2a2a4e"; radius: 4 }
                                wrapMode: Text.WrapAnywhere
                                font.family: "monospace"
                                font.pixelSize: 11
                                text: "" // loaded from config
                            }
                        }
                    }

                    // Network section
                    GroupBox {
                        Layout.fillWidth: true
                        title: "Réseau"
                        label: Label {
                            text: parent.title
                            color: "#e94560"
                            font.pixelSize: 14
                            font.bold: true
                        }

                        GridLayout {
                            columns: 2
                            anchors.fill: parent
                            columnSpacing: 12
                            rowSpacing: 8

                            Label { text: "Port TCP"; color: "#aaaacc" }
                            SpinBox {
                                id: portField
                                from: 1024; to: 65535; value: 7777
                                onValueModified: bridge.setConfig("network.port", value.toString())
                            }

                            Label { text: "Port RTP base"; color: "#aaaacc" }
                            SpinBox {
                                id: rtpPortField
                                from: 1024; to: 65535; value: 7778
                                onValueModified: bridge.setConfig("network.rtp_port_base", value.toString())
                            }
                        }
                    }

                    // Media section
                    GroupBox {
                        Layout.fillWidth: true
                        title: "Média"
                        label: Label {
                            text: parent.title
                            color: "#e94560"
                            font.pixelSize: 14
                            font.bold: true
                        }

                        GridLayout {
                            columns: 2
                            anchors.fill: parent
                            columnSpacing: 12
                            rowSpacing: 8

                            Label { text: "Codec vidéo"; color: "#aaaacc" }
                            ComboBox {
                                model: ["av1", "h264"]
                                onActivated: bridge.setConfig("media.video_codec", currentText)
                            }

                            Label { text: "Résolution max"; color: "#aaaacc" }
                            ComboBox {
                                model: ["720p", "1080p", "2160p"]
                                currentIndex: 2
                                onActivated: bridge.setConfig("media.video_max_res", currentText)
                            }

                            Label { text: "FPS max"; color: "#aaaacc" }
                            ComboBox {
                                model: [30, 60]
                                currentIndex: 1
                                onActivated: bridge.setConfig("media.video_max_fps", currentText)
                            }

                            Label { text: "Bitrate audio (kbps)"; color: "#aaaacc" }
                            SpinBox {
                                from: 32; to: 2000; value: 1440
                                stepSize: 64
                                onValueModified: bridge.setConfig("media.audio_bitrate", value.toString())
                            }
                        }
                    }
                }
            }
        }
    }
}
