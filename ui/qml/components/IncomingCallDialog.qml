import QtQuick 6.4
import QtQuick.Controls 6.4
import QtQuick.Layouts 6.4

Dialog {
    id: root

    property string callID: ""
    property string callType: "audio"
    property string peerName: ""
    property string selectedInputDevice:  ""
    property string selectedOutputDevice: ""

    property var _inputList:  [{name: "", label: "Défaut (système)"}]
    property var _outputList: [{name: "", label: "Défaut (système)"}]

    property string _devicesData: typeof audioDevicesJSON !== "undefined" ? audioDevicesJSON : ""
    on_DevicesDataChanged: {
        if (_devicesData !== "") {
            try {
                var data = JSON.parse(_devicesData)
                if (data.inputs  && data.inputs.length  > 0) root._inputList  = data.inputs
                if (data.outputs && data.outputs.length > 0) root._outputList = data.outputs
            } catch(e) {}
        }
    }

    onOpened: {
        inCombo.currentIndex  = 0
        outCombo.currentIndex = 0
        selectedInputDevice   = ""
        selectedOutputDevice  = ""
        bridge.GetAudioDevices()
    }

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

                Image {
                    anchors.centerIn: parent
                    source: "../../../assets/icons/call.svg"
                    width: 32
                    height: 32
                    fillMode: Image.PreserveAspectFit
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

        // ── Compact device pickers ────────────────────────────────────────
        ColumnLayout {
            Layout.fillWidth: true
            spacing: 6

            RowLayout {
                Layout.fillWidth: true
                spacing: 6
                Image {
                    source: "../../../assets/icons/mic.svg"
                    width: 16
                    height: 16
                    fillMode: Image.PreserveAspectFit
                    Layout.preferredWidth: 20
                    Layout.alignment: Qt.AlignVCenter
                }
                ComboBox {
                    id: inCombo
                    Layout.fillWidth: true
                    model: root._inputList.map(function(d) { return d.label })
                    onCurrentIndexChanged: {
                        var item = root._inputList[currentIndex]
                        root.selectedInputDevice = item ? item.name : ""
                    }
                    contentItem: Text {
                        leftPadding: 8
                        rightPadding: inCombo.indicator.width + 6
                        text: inCombo.displayText
                        color: root.textNormal
                        font.pixelSize: 12
                        elide: Text.ElideRight
                        verticalAlignment: Text.AlignVCenter
                        function positionToRectangle(pos) { return Qt.rect(0, 0, width, height) }
                    }
                    background: Rectangle {
                        color: inCombo.pressed ? root.bgBase : root.bgAlternate
                        radius: 5
                        border.color: inCombo.activeFocus ? root.accent : root.borderColor
                        border.width: 1
                    }
                    indicator: Image {
                        x: inCombo.width - width - 6
                        anchors.verticalCenter: parent.verticalCenter
                        source: "../../../assets/icons/keyboard_arrow_down.svg"
                        width: 14; height: 14
                        fillMode: Image.PreserveAspectFit
                    }
                    popup: Popup {
                        y: inCombo.height; width: inCombo.width; padding: 1
                        background: Rectangle { color: root.bgAlternate; radius: 5; border.color: root.borderColor; border.width: 1 }
                        contentItem: ListView {
                            clip: true; implicitHeight: Math.min(contentHeight, 160)
                            model: inCombo.delegateModel
                            ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }
                        }
                    }
                    delegate: ItemDelegate {
                        width: inCombo.width; highlighted: inCombo.highlightedIndex === index
                        contentItem: Text { leftPadding: 8; text: modelData; color: root.textNormal; font.pixelSize: 12; verticalAlignment: Text.AlignVCenter }
                        background: Rectangle { color: highlighted ? root.bgBase : "transparent" }
                    }
                }
            }

            RowLayout {
                Layout.fillWidth: true
                spacing: 6
                Image {
                    source: "../../../assets/icons/speaker.svg"
                    width: 16
                    height: 16
                    fillMode: Image.PreserveAspectFit
                    Layout.preferredWidth: 20
                    Layout.alignment: Qt.AlignVCenter
                }
                ComboBox {
                    id: outCombo
                    Layout.fillWidth: true
                    model: root._outputList.map(function(d) { return d.label })
                    onCurrentIndexChanged: {
                        var item = root._outputList[currentIndex]
                        root.selectedOutputDevice = item ? item.name : ""
                    }
                    contentItem: Text {
                        leftPadding: 8
                        rightPadding: outCombo.indicator.width + 6
                        text: outCombo.displayText
                        color: root.textNormal
                        font.pixelSize: 12
                        elide: Text.ElideRight
                        verticalAlignment: Text.AlignVCenter
                        function positionToRectangle(pos) { return Qt.rect(0, 0, width, height) }
                    }
                    background: Rectangle {
                        color: outCombo.pressed ? root.bgBase : root.bgAlternate
                        radius: 5
                        border.color: outCombo.activeFocus ? root.accent : root.borderColor
                        border.width: 1
                    }
                    indicator: Image {
                        x: outCombo.width - width - 6
                        anchors.verticalCenter: parent.verticalCenter
                        source: "../../../assets/icons/keyboard_arrow_down.svg"
                        width: 14; height: 14
                        fillMode: Image.PreserveAspectFit
                    }
                    popup: Popup {
                        y: outCombo.height; width: outCombo.width; padding: 1
                        background: Rectangle { color: root.bgAlternate; radius: 5; border.color: root.borderColor; border.width: 1 }
                        contentItem: ListView {
                            clip: true; implicitHeight: Math.min(contentHeight, 160)
                            model: outCombo.delegateModel
                            ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }
                        }
                    }
                    delegate: ItemDelegate {
                        width: outCombo.width; highlighted: outCombo.highlightedIndex === index
                        contentItem: Text { leftPadding: 8; text: modelData; color: root.textNormal; font.pixelSize: 12; verticalAlignment: Text.AlignVCenter }
                        background: Rectangle { color: highlighted ? root.bgBase : "transparent" }
                    }
                }
            }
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
                    Image {
                        source: "../../../assets/icons/call.svg"
                        width: 16
                        height: 16
                        fillMode: Image.PreserveAspectFit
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
                    Image {
                        source: "../../../assets/icons/call_end.svg"
                        width: 16
                        height: 16
                        fillMode: Image.PreserveAspectFit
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
