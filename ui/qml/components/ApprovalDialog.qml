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
    padding: 24

    readonly property color bgBase:      "#232629"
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

        // Drop shadow simulation
        layer.enabled: true
    }

    ColumnLayout {
        anchors.fill: parent
        spacing: 20
        width: 340

        // Avatar
        Rectangle {
            width: 64
            height: 64
            radius: 32
            color: root.accent
            Layout.alignment: Qt.AlignHCenter

            Text {
                anchors.centerIn: parent
                text: root.peerName.length > 0 ? root.peerName[0].toUpperCase() : "?"
                font.pixelSize: 28
                font.bold: true
                color: "white"
            }
        }

        // Title
        Label {
            text: "Nouveau pair"
            font.pixelSize: 18
            font.bold: true
            color: root.textNormal
            Layout.alignment: Qt.AlignHCenter
        }

        Label {
            text: (peerName || "Ce pair") + " veut se connecter.\nVérifiez son identité avant d'approuver."
            font.pixelSize: 13
            color: root.textSubtle
            Layout.alignment: Qt.AlignHCenter
            horizontalAlignment: Text.AlignHCenter
        }

        // Key fingerprint
        Rectangle {
            Layout.fillWidth: true
            height: 56
            color: root.bgBase
            radius: 6
            border.color: root.borderColor
            border.width: 1

            Label {
                anchors {
                    fill: parent
                    margins: 10
                }
                text: peerKey
                color: root.accent
                font.family: "monospace"
                font.pixelSize: 10
                wrapMode: Text.WrapAnywhere
                elide: Text.ElideRight
            }
        }

        // Action buttons
        RowLayout {
            Layout.fillWidth: true
            spacing: 10

            // Approve
            Rectangle {
                Layout.fillWidth: true
                height: 40
                radius: 20
                color: approveMouse.containsMouse ? "#219a52" : "#27ae60"
                Behavior on color { ColorAnimation { duration: 100 } }

                Label {
                    anchors.centerIn: parent
                    text: "Approuver"
                    color: "white"
                    font.pixelSize: 14
                    font.bold: true
                }

                MouseArea {
                    id: approveMouse
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: {
                        root.approved(peerID)
                        root.close()
                    }
                }
            }

            // Reject
            Rectangle {
                Layout.fillWidth: true
                height: 40
                radius: 20
                color: rejectMouse.containsMouse ? "#c0392b" : root.bgAlternate
                border.color: rejectMouse.containsMouse ? "transparent" : root.borderColor
                border.width: 1
                Behavior on color { ColorAnimation { duration: 100 } }

                Label {
                    anchors.centerIn: parent
                    text: "Rejeter"
                    color: root.textNormal
                    font.pixelSize: 14
                }

                MouseArea {
                    id: rejectMouse
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: root.reject()
                }
            }

            // Block (icon only)
            Rectangle {
                width: 40
                height: 40
                radius: 20
                color: blockMouse.containsMouse ? "#7b1a2e" : root.bgAlternate
                border.color: root.borderColor
                border.width: 1
                Behavior on color { ColorAnimation { duration: 100 } }

                Text {
                    anchors.centerIn: parent
                    text: "🚫"
                    font.pixelSize: 16
                }

                ToolTip.text: "Bloquer"
                ToolTip.visible: blockMouse.containsMouse
                ToolTip.delay: 400

                MouseArea {
                    id: blockMouse
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: {
                        root.blocked(peerID)
                        root.close()
                    }
                }
            }
        }
    }

    signal approved(int peerID)
    signal blocked(int peerID)
}
