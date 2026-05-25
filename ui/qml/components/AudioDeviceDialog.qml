import QtQuick 6.4
import QtQuick.Controls 6.4
import QtQuick.Layouts 6.4

Dialog {
    id: root

    signal callConfirmed(string inputDevice, string outputDevice)

    title: "Démarrer un appel audio"
    modal: true
    standardButtons: Dialog.NoButton
    parent: Overlay.overlay
    anchors.centerIn: parent
    padding: 24
    width: 380

    readonly property color bgNormal:    "#31363b"
    readonly property color bgAlternate: "#3d4248"
    readonly property color bgBase:      "#232629"
    readonly property color textNormal:  "#eff0f1"
    readonly property color textSubtle:  "#9fa4aa"
    readonly property color accent:      "#3daee9"
    readonly property color borderColor: "#54585d"

    property var inputList:  [{name: "", label: "Défaut (système)"}]
    property var outputList: [{name: "", label: "Défaut (système)"}]

    // Track the context property to react to async device list updates
    property string devicesData: audioDevicesJSON
    onDevicesDataChanged: {
        if (devicesData !== "") {
            try {
                var data = JSON.parse(devicesData)
                if (data.inputs  && data.inputs.length  > 0) root.inputList  = data.inputs
                if (data.outputs && data.outputs.length > 0) root.outputList = data.outputs
            } catch(e) {}
        }
    }

    onOpened: {
        inputCombo.currentIndex  = 0
        outputCombo.currentIndex = 0
        bridge.GetAudioDevices()
    }

    background: Rectangle {
        color: root.bgNormal
        radius: 10
        border.color: root.borderColor
        border.width: 1
    }

    ColumnLayout {
        anchors.fill: parent
        spacing: 20

        // Icon + title
        Item {
            Layout.alignment: Qt.AlignHCenter
            width: 56
            height: 56

            Rectangle {
                anchors.fill: parent
                radius: 28
                color: "#27ae60"

                Image {
                    anchors.centerIn: parent
                    source: "../../../assets/icons/mic.svg"
                    width: 28
                    height: 28
                    fillMode: Image.PreserveAspectFit
                }
            }
        }

        Label {
            text: "Sélectionnez vos périphériques audio"
            font.pixelSize: 15
            font.bold: true
            color: root.textNormal
            Layout.alignment: Qt.AlignHCenter
        }

        // Input device
        ColumnLayout {
            Layout.fillWidth: true
            spacing: 6

            Label {
                text: "Microphone (entrée)"
                font.pixelSize: 12
                color: root.textSubtle
            }

            ComboBox {
                id: inputCombo
                Layout.fillWidth: true
                model: root.inputList.map(function(d) { return d.label })

                contentItem: Text {
                    leftPadding: 12
                    rightPadding: inputCombo.indicator.width + 12
                    text: inputCombo.displayText
                    color: root.textNormal
                    font.pixelSize: 13
                    elide: Text.ElideRight
                    verticalAlignment: Text.AlignVCenter
                    function positionToRectangle(pos) { return Qt.rect(0, 0, width, height) }
                }

                background: Rectangle {
                    color: inputCombo.pressed ? root.bgBase : root.bgAlternate
                    radius: 6
                    border.color: inputCombo.activeFocus ? root.accent : root.borderColor
                    border.width: 1
                }

                indicator: Image {
                    x: inputCombo.width - width - 10
                    anchors.verticalCenter: parent.verticalCenter
                    source: "../../../assets/icons/keyboard_arrow_down.svg"
                    width: 14
                    height: 14
                    fillMode: Image.PreserveAspectFit
                }

                popup: Popup {
                    y: inputCombo.height
                    width: inputCombo.width
                    padding: 1

                    background: Rectangle {
                        color: root.bgAlternate
                        radius: 6
                        border.color: root.borderColor
                        border.width: 1
                    }

                    contentItem: ListView {
                        clip: true
                        implicitHeight: Math.min(contentHeight, 200)
                        model: inputCombo.delegateModel
                        ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }
                    }
                }

                delegate: ItemDelegate {
                    width: inputCombo.width
                    highlighted: inputCombo.highlightedIndex === index

                    contentItem: Text {
                        leftPadding: 12
                        text: modelData
                        color: root.textNormal
                        font.pixelSize: 13
                        verticalAlignment: Text.AlignVCenter
                    }

                    background: Rectangle {
                        color: highlighted ? root.bgBase : "transparent"
                    }
                }
            }
        }

        // Output device
        ColumnLayout {
            Layout.fillWidth: true
            spacing: 6

            Label {
                text: "Haut-parleurs (sortie)"
                font.pixelSize: 12
                color: root.textSubtle
            }

            ComboBox {
                id: outputCombo
                Layout.fillWidth: true
                model: root.outputList.map(function(d) { return d.label })

                contentItem: Text {
                    leftPadding: 12
                    rightPadding: outputCombo.indicator.width + 12
                    text: outputCombo.displayText
                    color: root.textNormal
                    font.pixelSize: 13
                    elide: Text.ElideRight
                    verticalAlignment: Text.AlignVCenter
                    function positionToRectangle(pos) { return Qt.rect(0, 0, width, height) }
                }

                background: Rectangle {
                    color: outputCombo.pressed ? root.bgBase : root.bgAlternate
                    radius: 6
                    border.color: outputCombo.activeFocus ? root.accent : root.borderColor
                    border.width: 1
                }

                indicator: Image {
                    x: outputCombo.width - width - 10
                    anchors.verticalCenter: parent.verticalCenter
                    source: "../../../assets/icons/keyboard_arrow_down.svg"
                    width: 14
                    height: 14
                    fillMode: Image.PreserveAspectFit
                }

                popup: Popup {
                    y: outputCombo.height
                    width: outputCombo.width
                    padding: 1

                    background: Rectangle {
                        color: root.bgAlternate
                        radius: 6
                        border.color: root.borderColor
                        border.width: 1
                    }

                    contentItem: ListView {
                        clip: true
                        implicitHeight: Math.min(contentHeight, 200)
                        model: outputCombo.delegateModel
                        ScrollBar.vertical: ScrollBar { policy: ScrollBar.AsNeeded }
                    }
                }

                delegate: ItemDelegate {
                    width: outputCombo.width
                    highlighted: outputCombo.highlightedIndex === index

                    contentItem: Text {
                        leftPadding: 12
                        text: modelData
                        color: root.textNormal
                        font.pixelSize: 13
                        verticalAlignment: Text.AlignVCenter
                    }

                    background: Rectangle {
                        color: highlighted ? root.bgBase : "transparent"
                    }
                }
            }
        }

        // Buttons
        RowLayout {
            Layout.fillWidth: true
            spacing: 10

            Rectangle {
                Layout.fillWidth: true
                height: 40
                radius: 20
                color: startMouse.containsMouse ? "#219a52" : "#27ae60"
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
                        text: "Démarrer l'appel"
                        color: "white"
                        font.pixelSize: 13
                        font.bold: true
                        anchors.verticalCenter: parent.verticalCenter
                    }
                }

                MouseArea {
                    id: startMouse
                    anchors.fill: parent
                    hoverEnabled: true
                    cursorShape: Qt.PointingHandCursor
                    onClicked: {
                        var inDev  = root.inputList[inputCombo.currentIndex]  ? root.inputList[inputCombo.currentIndex].name  : ""
                        var outDev = root.outputList[outputCombo.currentIndex] ? root.outputList[outputCombo.currentIndex].name : ""
                        root.close()
                        root.callConfirmed(inDev, outDev)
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
