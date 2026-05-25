import QtQuick 6.4
import QtQuick.Controls 6.4
import QtQuick.Layouts 6.4
import QtMultimedia 6.4

Item {
    id: root

    signal back()

    property var audioAttrs: {
        try { return JSON.parse(audioAttributionsJSON) } catch(e) { return [] }
    }

    readonly property var bitrateRange: {
        switch(cfg.videoMaxRes) {
        case "720p":  return { min: 1000,  max: 8000,  rec: 3000,  step: 500  }
        case "1080p": return { min: 2000,  max: 15000, rec: 5000,  step: 500  }
        default:      return { min: 8000,  max: 50000, rec: 15000, step: 1000 }
        }
    }

    function formatBitrate(kbps) {
        return kbps >= 1000 ? (kbps / 1000).toFixed(1) + " Mbps" : kbps + " kbps"
    }

    SoundEffect { id: previewSound }

    readonly property color bgBase:      "#232629"
    readonly property color bgNormal:    "#31363b"
    readonly property color bgAlternate: "#3d4248"
    readonly property color textNormal:  "#eff0f1"
    readonly property color textSubtle:  "#9fa4aa"
    readonly property color accent:      "#3daee9"
    readonly property color borderColor: "#54585d"

    Rectangle {
        anchors.fill: parent
        color: root.bgNormal

        ColumnLayout {
            anchors.fill: parent
            spacing: 0

            // ── Header bar ───────────────────────────────────────────────────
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
                        leftMargin: 12
                        rightMargin: 20
                    }
                    spacing: 8

                    Rectangle {
                        width: 36; height: 36; radius: 18
                        color: backMouse.containsMouse ? Qt.rgba(61, 174, 233, 0.12) : "transparent"
                        Behavior on color { ColorAnimation { duration: 100 } }

                        Image {
                            anchors.centerIn: parent
                            source: "../../../assets/icons/chevron_backward.svg"
                            width: 18
                            height: 18
                            fillMode: Image.PreserveAspectFit
                        }

                        MouseArea {
                            id: backMouse
                            anchors.fill: parent
                            hoverEnabled: true
                            cursorShape: Qt.PointingHandCursor
                            onClicked: root.back()
                        }
                    }

                    Label {
                        text: "Paramètres"
                        font.pixelSize: 16
                        font.bold: true
                        color: root.textNormal
                    }

                    Item { Layout.fillWidth: true }
                }
            }

            // ── Scrollable content ───────────────────────────────────────────
            ScrollView {
                Layout.fillWidth: true
                Layout.fillHeight: true
                clip: true
                contentWidth: availableWidth
                ScrollBar.horizontal.policy: ScrollBar.AlwaysOff

                ColumnLayout {
                    width: Math.min(parent.width, 640)
                    anchors.horizontalCenter: parent.horizontalCenter
                    spacing: 16

                    Item { height: 8 }

                    // ── Identity ─────────────────────────────────────────────
                    Rectangle {
                        Layout.fillWidth: true
                        Layout.leftMargin: 24
                        Layout.rightMargin: 24
                        color: root.bgBase
                        radius: 8
                        border.color: root.borderColor
                        border.width: 1
                        implicitHeight: identityColumn.implicitHeight

                        ColumnLayout {
                            id: identityColumn
                            anchors { left: parent.left; right: parent.right; top: parent.top }
                            spacing: 0

                            // Section header
                            Rectangle {
                                Layout.fillWidth: true
                                height: 44
                                color: root.bgAlternate
                                radius: 8

                                // Square bottom corners only
                                Rectangle {
                                    anchors { bottom: parent.bottom; left: parent.left; right: parent.right }
                                    height: 8
                                    color: root.bgAlternate
                                }

                                RowLayout {
                                    anchors { left: parent.left; leftMargin: 16; verticalCenter: parent.verticalCenter }
                                    spacing: 10
                                    Image  { source: "../../../assets/icons/settings_account_box.svg"; width: 16; height: 16; fillMode: Image.PreserveAspectFit }
                                    Label  { text: "Identité"; font.pixelSize: 14; font.bold: true; color: root.textNormal }
                                }
                            }

                            // Content
                            ColumnLayout {
                                Layout.fillWidth: true
                                Layout.margins: 20
                                spacing: 10

                                Label { text: "Nom affiché"; color: root.textSubtle; font.pixelSize: 13 }
                                TextField {
                                    Layout.fillWidth: true
                                    text: cfg.displayName
                                    placeholderText: "Votre nom…"
                                    color: root.textNormal
                                    placeholderTextColor: root.textSubtle
                                    font.pixelSize: 14
                                    selectByMouse: true
                                    leftPadding: 12; height: 36
                                    background: Rectangle {
                                        color: parent.activeFocus ? root.bgNormal : root.bgAlternate
                                        radius: 6
                                        border.color: parent.activeFocus ? root.accent : root.borderColor
                                        border.width: 1
                                        Behavior on border.color { ColorAnimation { duration: 120 } }
                                    }
                                    onEditingFinished: cfg.displayName = text
                                }

                                Label { text: "Clé publique"; color: root.textSubtle; font.pixelSize: 13 }
                                Rectangle {
                                    Layout.fillWidth: true
                                    height: 56
                                    color: root.bgNormal
                                    radius: 6
                                    border.color: root.borderColor
                                    border.width: 1

                                    TextArea {
                                        anchors { fill: parent; margins: 8 }
                                        readOnly: true
                                        text: cfg.publicKey
                                        color: root.accent
                                        background: null
                                        wrapMode: Text.WrapAnywhere
                                        font.family: "monospace"
                                        font.pixelSize: 11
                                        selectByMouse: true
                                    }
                                }

                                Item { height: 4 }
                            }
                        }
                    }

                    // ── Network ──────────────────────────────────────────────
                    Rectangle {
                        Layout.fillWidth: true
                        Layout.leftMargin: 24
                        Layout.rightMargin: 24
                        color: root.bgBase
                        radius: 8
                        border.color: root.borderColor
                        border.width: 1
                        implicitHeight: networkColumn.implicitHeight

                        ColumnLayout {
                            id: networkColumn
                            anchors { left: parent.left; right: parent.right; top: parent.top }
                            spacing: 0

                            Rectangle {
                                Layout.fillWidth: true
                                height: 44
                                color: root.bgAlternate
                                radius: 8

                                Rectangle {
                                    anchors { bottom: parent.bottom; left: parent.left; right: parent.right }
                                    height: 8
                                    color: root.bgAlternate
                                }

                                RowLayout {
                                    anchors { left: parent.left; leftMargin: 16; verticalCenter: parent.verticalCenter }
                                    spacing: 10
                                    Image  { source: "../../../assets/icons/network_manage.svg"; width: 16; height: 16; fillMode: Image.PreserveAspectFit }
                                    Label  { text: "Réseau"; font.pixelSize: 14; font.bold: true; color: root.textNormal }
                                }
                            }

                            GridLayout {
                                Layout.fillWidth: true
                                Layout.margins: 20
                                columns: 2
                                columnSpacing: 20
                                rowSpacing: 12

                                Label { text: "Port TCP"; color: root.textSubtle; font.pixelSize: 13 }
                                SpinBox {
                                    from: 1024; to: 65535
                                    value: cfg.tcpPort || 7777
                                    onValueModified: cfg.tcpPort = value
                                    implicitHeight: 36
                                    implicitWidth: 140
                                    editable: true
                                    contentItem: TextInput {
                                        text: parent.textFromValue(parent.value, parent.locale)
                                        font.pixelSize: 13
                                        color: root.textNormal
                                        horizontalAlignment: Qt.AlignHCenter
                                        verticalAlignment: Qt.AlignVCenter
                                        readOnly: !parent.editable
                                        validator: parent.validator
                                        inputMethodHints: Qt.ImhFormattedNumbersOnly
                                    }
                                    background: Rectangle {
                                        color: root.bgAlternate; radius: 6
                                        border.color: parent.activeFocus ? root.accent : root.borderColor
                                        border.width: 1
                                    }
                                    up.indicator: Rectangle {
                                        x: parent.width - width - 1; height: parent.height / 2 - 1
                                        implicitWidth: 28; color: parent.up.hovered ? root.bgNormal : "transparent"; radius: 5
                                        Image { source: "../../../assets/icons/add.svg"; width: 14; height: 14; fillMode: Image.PreserveAspectFit; anchors.centerIn: parent }
                                    }
                                    down.indicator: Rectangle {
                                        x: parent.width - width - 1; y: parent.height / 2 + 1; height: parent.height / 2 - 1
                                        implicitWidth: 28; color: parent.down.hovered ? root.bgNormal : "transparent"; radius: 5
                                        Image { source: "../../../assets/icons/remove.svg"; width: 14; height: 14; fillMode: Image.PreserveAspectFit; anchors.centerIn: parent }
                                    }
                                }

                                Label { text: "Port RTP base"; color: root.textSubtle; font.pixelSize: 13 }
                                SpinBox {
                                    from: 1024; to: 65535
                                    value: cfg.rtpPortBase || 7778
                                    onValueModified: cfg.rtpPortBase = value
                                    implicitHeight: 36
                                    implicitWidth: 140
                                    editable: true
                                    contentItem: TextInput {
                                        text: parent.textFromValue(parent.value, parent.locale)
                                        font.pixelSize: 13
                                        color: root.textNormal
                                        horizontalAlignment: Qt.AlignHCenter
                                        verticalAlignment: Qt.AlignVCenter
                                        readOnly: !parent.editable
                                        validator: parent.validator
                                        inputMethodHints: Qt.ImhFormattedNumbersOnly
                                    }
                                    background: Rectangle {
                                        color: root.bgAlternate; radius: 6
                                        border.color: parent.activeFocus ? root.accent : root.borderColor
                                        border.width: 1
                                    }
                                    up.indicator: Rectangle {
                                        x: parent.width - width - 1; height: parent.height / 2 - 1
                                        implicitWidth: 28; color: parent.up.hovered ? root.bgNormal : "transparent"; radius: 5
                                        Image { source: "../../../assets/icons/add.svg"; width: 14; height: 14; fillMode: Image.PreserveAspectFit; anchors.centerIn: parent }
                                    }
                                    down.indicator: Rectangle {
                                        x: parent.width - width - 1; y: parent.height / 2 + 1; height: parent.height / 2 - 1
                                        implicitWidth: 28; color: parent.down.hovered ? root.bgNormal : "transparent"; radius: 5
                                        Image { source: "../../../assets/icons/remove.svg"; width: 14; height: 14; fillMode: Image.PreserveAspectFit; anchors.centerIn: parent }
                                    }
                                }
                            }

                            Item { height: 8 }
                        }
                    }

                    // ── Media ────────────────────────────────────────────────
                    Rectangle {
                        Layout.fillWidth: true
                        Layout.leftMargin: 24
                        Layout.rightMargin: 24
                        color: root.bgBase
                        radius: 8
                        border.color: root.borderColor
                        border.width: 1
                        implicitHeight: mediaColumn.implicitHeight

                        ColumnLayout {
                            id: mediaColumn
                            anchors { left: parent.left; right: parent.right; top: parent.top }
                            spacing: 0

                            Rectangle {
                                Layout.fillWidth: true
                                height: 44
                                color: root.bgAlternate
                                radius: 8

                                Rectangle {
                                    anchors { bottom: parent.bottom; left: parent.left; right: parent.right }
                                    height: 8
                                    color: root.bgAlternate
                                }

                                RowLayout {
                                    anchors { left: parent.left; leftMargin: 16; verticalCenter: parent.verticalCenter }
                                    spacing: 10
                                    Image  { source: "../../../assets/icons/video_settings.svg"; width: 16; height: 16; fillMode: Image.PreserveAspectFit }
                                    Label  { text: "Média"; font.pixelSize: 14; font.bold: true; color: root.textNormal }
                                }
                            }

                            GridLayout {
                                Layout.fillWidth: true
                                Layout.margins: 20
                                columns: 2
                                columnSpacing: 20
                                rowSpacing: 12

                                Label { text: "Codec vidéo"; color: root.textSubtle; font.pixelSize: 13 }
                                ComboBox {
                                    id: videoCodecCombo
                                    implicitHeight: 36; implicitWidth: 140
                                    model: ["h264", "av1"]
                                    currentIndex: Math.max(0, model.indexOf(cfg.videoCodec))
                                    onActivated: cfg.videoCodec = currentText
                                    contentItem: Text {
                                        leftPadding: 12; text: parent.displayText
                                        font.pixelSize: 13; color: root.textNormal
                                        verticalAlignment: Text.AlignVCenter
                                        function positionToRectangle(pos) { return Qt.rect(0, 0, width, height) }
                                    }
                                    background: Rectangle {
                                        color: parent.popup.visible ? root.bgNormal : root.bgAlternate; radius: 6
                                        border.color: parent.popup.visible ? root.accent : root.borderColor; border.width: 1
                                        Behavior on border.color { ColorAnimation { duration: 120 } }
                                        Image { source: "../../../assets/icons/keyboard_arrow_down.svg"; width: 14; height: 14; fillMode: Image.PreserveAspectFit
                                                anchors { right: parent.right; rightMargin: 10; verticalCenter: parent.verticalCenter } }
                                    }
                                    delegate: ItemDelegate {
                                        width: videoCodecCombo.width - 8; height: 32
                                        highlighted: videoCodecCombo.highlightedIndex === index
                                        contentItem: Text { text: modelData; font.pixelSize: 13; color: root.textNormal
                                                            verticalAlignment: Text.AlignVCenter; leftPadding: 8 }
                                        background: Rectangle { color: highlighted ? root.accent : "transparent"; radius: 4 }
                                    }
                                    popup: Popup {
                                        y: parent.height + 2; width: parent.width; padding: 4
                                        background: Rectangle { color: root.bgBase; radius: 6; border.color: root.borderColor; border.width: 1 }
                                        contentItem: ListView {
                                            clip: true; implicitHeight: contentHeight
                                            model: videoCodecCombo.delegateModel
                                            ScrollIndicator.vertical: ScrollIndicator {}
                                        }
                                    }
                                }

                                Label { text: "Résolution max"; color: root.textSubtle; font.pixelSize: 13 }
                                ComboBox {
                                    id: videoMaxResCombo
                                    implicitHeight: 36; implicitWidth: 140
                                    model: ["720p", "1080p", "2160p"]
                                    currentIndex: Math.max(0, model.indexOf(cfg.videoMaxRes))
                                    onActivated: {
                                        cfg.videoMaxRes = currentText
                                        var rec = ({ "720p": 3000, "1080p": 5000, "2160p": 15000 })[currentText] || 5000
                                        cfg.videoBitrate = rec
                                    }
                                    contentItem: Text {
                                        leftPadding: 12; text: parent.displayText
                                        font.pixelSize: 13; color: root.textNormal
                                        verticalAlignment: Text.AlignVCenter
                                        function positionToRectangle(pos) { return Qt.rect(0, 0, width, height) }
                                    }
                                    background: Rectangle {
                                        color: parent.popup.visible ? root.bgNormal : root.bgAlternate; radius: 6
                                        border.color: parent.popup.visible ? root.accent : root.borderColor; border.width: 1
                                        Image { source: "../../../assets/icons/keyboard_arrow_down.svg"; width: 14; height: 14; fillMode: Image.PreserveAspectFit
                                                anchors { right: parent.right; rightMargin: 10; verticalCenter: parent.verticalCenter } }
                                    }
                                    delegate: ItemDelegate {
                                        width: videoMaxResCombo.width - 8; height: 32; highlighted: videoMaxResCombo.highlightedIndex === index
                                        contentItem: Text { text: modelData; font.pixelSize: 13; color: root.textNormal
                                                            verticalAlignment: Text.AlignVCenter; leftPadding: 8 }
                                        background: Rectangle { color: highlighted ? root.accent : "transparent"; radius: 4 }
                                    }
                                    popup: Popup {
                                        y: parent.height + 2; width: parent.width; padding: 4
                                        background: Rectangle { color: root.bgBase; radius: 6; border.color: root.borderColor; border.width: 1 }
                                        contentItem: ListView {
                                            clip: true; implicitHeight: contentHeight
                                            model: videoMaxResCombo.delegateModel
                                            ScrollIndicator.vertical: ScrollIndicator {}
                                        }
                                    }
                                }

                                Label { text: "FPS max"; color: root.textSubtle; font.pixelSize: 13 }
                                ComboBox {
                                    id: videoMaxFPSCombo
                                    implicitHeight: 36; implicitWidth: 140
                                    model: [30, 60]
                                    currentIndex: Math.max(0, model.indexOf(cfg.videoMaxFPS))
                                    onActivated: cfg.videoMaxFPS = parseInt(currentText)
                                    contentItem: Text {
                                        leftPadding: 12; text: parent.displayText
                                        font.pixelSize: 13; color: root.textNormal
                                        verticalAlignment: Text.AlignVCenter
                                        function positionToRectangle(pos) { return Qt.rect(0, 0, width, height) }
                                    }
                                    background: Rectangle {
                                        color: parent.popup.visible ? root.bgNormal : root.bgAlternate; radius: 6
                                        border.color: parent.popup.visible ? root.accent : root.borderColor; border.width: 1
                                        Image { source: "../../../assets/icons/keyboard_arrow_down.svg"; width: 14; height: 14; fillMode: Image.PreserveAspectFit
                                                anchors { right: parent.right; rightMargin: 10; verticalCenter: parent.verticalCenter } }
                                    }
                                    delegate: ItemDelegate {
                                        width: videoMaxFPSCombo.width - 8; height: 32; highlighted: videoMaxFPSCombo.highlightedIndex === index
                                        contentItem: Text { text: modelData; font.pixelSize: 13; color: root.textNormal
                                                            verticalAlignment: Text.AlignVCenter; leftPadding: 8 }
                                        background: Rectangle { color: highlighted ? root.accent : "transparent"; radius: 4 }
                                    }
                                    popup: Popup {
                                        y: parent.height + 2; width: parent.width; padding: 4
                                        background: Rectangle { color: root.bgBase; radius: 6; border.color: root.borderColor; border.width: 1 }
                                        contentItem: ListView {
                                            clip: true; implicitHeight: contentHeight
                                            model: videoMaxFPSCombo.delegateModel
                                            ScrollIndicator.vertical: ScrollIndicator {}
                                        }
                                    }
                                }

                                // ── Video bitrate ──────────────────────────────
                                Label { text: "Bitrate vidéo"; color: root.textSubtle; font.pixelSize: 13 }
                                Label {
                                    text: root.formatBitrate(cfg.videoBitrate || root.bitrateRange.rec)
                                    color: root.textNormal; font.pixelSize: 13
                                    horizontalAlignment: Text.AlignRight
                                    Layout.fillWidth: true
                                }

                                ColumnLayout {
                                    Layout.columnSpan: 2
                                    Layout.fillWidth: true
                                    spacing: 4

                                    Slider {
                                        id: videoBitrateSlider
                                        Layout.fillWidth: true
                                        from: root.bitrateRange.min
                                        to: root.bitrateRange.max
                                        stepSize: root.bitrateRange.step
                                        value: cfg.videoBitrate || root.bitrateRange.rec
                                        onMoved: cfg.videoBitrate = Math.round(value)

                                        background: Rectangle {
                                            x: parent.leftPadding
                                            y: parent.topPadding + parent.availableHeight / 2 - height / 2
                                            implicitWidth: 200; implicitHeight: 4
                                            width: parent.availableWidth; height: implicitHeight
                                            radius: 2; color: root.borderColor

                                            Rectangle {
                                                width: parent.parent.visualPosition * parent.width
                                                height: parent.height; radius: parent.radius
                                                color: root.accent
                                            }
                                        }
                                        handle: Rectangle {
                                            x: parent.leftPadding + parent.visualPosition * (parent.availableWidth - width)
                                            y: parent.topPadding + parent.availableHeight / 2 - height / 2
                                            implicitWidth: 18; implicitHeight: 18; radius: 9
                                            color: parent.pressed ? Qt.darker(root.accent, 1.2) : root.accent
                                            border.color: root.borderColor; border.width: 1
                                            Behavior on color { ColorAnimation { duration: 100 } }
                                        }
                                    }

                                    RowLayout {
                                        Layout.fillWidth: true
                                        Label { text: root.formatBitrate(root.bitrateRange.min); color: root.textSubtle; font.pixelSize: 11 }
                                        Item { Layout.fillWidth: true }
                                        Label { text: "rec. " + root.formatBitrate(root.bitrateRange.rec); color: root.accent; font.pixelSize: 11 }
                                        Item { Layout.fillWidth: true }
                                        Label { text: root.formatBitrate(root.bitrateRange.max); color: root.textSubtle; font.pixelSize: 11 }
                                    }
                                }

                                Label { text: "Bitrate audio (kbps)"; color: root.textSubtle; font.pixelSize: 13 }
                                SpinBox {
                                    from: 32; to: 2000; stepSize: 64
                                    value: cfg.audioBitrate || 1440
                                    onValueModified: cfg.audioBitrate = value
                                    implicitHeight: 36; implicitWidth: 140
                                    editable: true
                                    contentItem: TextInput {
                                        text: parent.textFromValue(parent.value, parent.locale)
                                        font.pixelSize: 13; color: root.textNormal
                                        horizontalAlignment: Qt.AlignHCenter; verticalAlignment: Qt.AlignVCenter
                                        readOnly: !parent.editable; validator: parent.validator
                                        inputMethodHints: Qt.ImhFormattedNumbersOnly
                                    }
                                    background: Rectangle {
                                        color: root.bgAlternate; radius: 6
                                        border.color: parent.activeFocus ? root.accent : root.borderColor; border.width: 1
                                    }
                                    up.indicator: Rectangle {
                                        x: parent.width - width - 1; height: parent.height / 2 - 1
                                        implicitWidth: 28; color: parent.up.hovered ? root.bgNormal : "transparent"; radius: 5
                                        Image { source: "../../../assets/icons/add.svg"; width: 14; height: 14; fillMode: Image.PreserveAspectFit; anchors.centerIn: parent }
                                    }
                                    down.indicator: Rectangle {
                                        x: parent.width - width - 1; y: parent.height / 2 + 1; height: parent.height / 2 - 1
                                        implicitWidth: 28; color: parent.down.hovered ? root.bgNormal : "transparent"; radius: 5
                                        Image { source: "../../../assets/icons/remove.svg"; width: 14; height: 14; fillMode: Image.PreserveAspectFit; anchors.centerIn: parent }
                                    }
                                }
                            }

                            Item { height: 8 }
                        }
                    }

                    // ── Sounds ────────────────────────────────────────────────
                    Rectangle {
                        Layout.fillWidth: true
                        Layout.leftMargin: 24
                        Layout.rightMargin: 24
                        color: root.bgBase
                        radius: 8
                        border.color: root.borderColor
                        border.width: 1
                        implicitHeight: soundsColumn.implicitHeight

                        ColumnLayout {
                            id: soundsColumn
                            anchors { left: parent.left; right: parent.right; top: parent.top }
                            spacing: 0

                            Rectangle {
                                Layout.fillWidth: true
                                height: 44
                                color: root.bgAlternate
                                radius: 8

                                Rectangle {
                                    anchors { bottom: parent.bottom; left: parent.left; right: parent.right }
                                    height: 8
                                    color: root.bgAlternate
                                }

                                RowLayout {
                                    anchors { left: parent.left; leftMargin: 16; verticalCenter: parent.verticalCenter }
                                    spacing: 10
                                    Image  { source: "../../../assets/icons/speaker.svg"; width: 16; height: 16; fillMode: Image.PreserveAspectFit }
                                    Label  { text: "Sons"; font.pixelSize: 14; font.bold: true; color: root.textNormal }
                                }
                            }

                            ColumnLayout {
                                Layout.fillWidth: true
                                Layout.margins: 20
                                spacing: 10

                                Label { text: "Attributions"; color: root.textSubtle; font.pixelSize: 13 }

                                Repeater {
                                    model: root.audioAttrs

                                    delegate: RowLayout {
                                        Layout.fillWidth: true
                                        spacing: 10

                                        Rectangle {
                                            width: 28; height: 28; radius: 14
                                            color: playMouse.containsMouse ? Qt.rgba(61, 174, 233, 0.15) : "transparent"
                                            border.color: playMouse.containsMouse ? root.accent : root.borderColor
                                            border.width: 1
                                            Behavior on color { ColorAnimation { duration: 100 } }

                                            Image {
                                                anchors.centerIn: parent
                                                source: "../../../assets/icons/play_arrow.svg"
                                                width: 14; height: 14
                                                fillMode: Image.PreserveAspectFit
                                            }

                                            MouseArea {
                                                id: playMouse
                                                anchors.fill: parent
                                                hoverEnabled: true
                                                cursorShape: Qt.PointingHandCursor
                                                onClicked: {
                                                    previewSound.source = "../../../assets/audio/" + modelData.file
                                                    previewSound.play()
                                                }
                                            }

                                            ToolTip.text: "Écouter"
                                            ToolTip.visible: playMouse.containsMouse
                                            ToolTip.delay: 400
                                        }

                                        Label {
                                            text: modelData.sound
                                            color: root.textNormal
                                            font.pixelSize: 13
                                            Layout.preferredWidth: 120
                                        }

                                        Text {
                                            Layout.fillWidth: true
                                            text: "par <a href=\"" + modelData.authorUrl + "\">" + modelData.authorName + "</a>"
                                                + " · <a href=\"" + modelData.sourceUrl + "\">" + modelData.sourceName + "</a>"
                                            textFormat: Text.RichText
                                            color: root.textSubtle
                                            linkColor: root.accent
                                            font.pixelSize: 12
                                            wrapMode: Text.Wrap
                                            onLinkActivated: function(link) { Qt.openUrlExternally(link) }
                                        }
                                    }
                                }

                                Item { height: 4 }
                            }
                        }
                    }

                    Item { height: 24 }
                }
            }
        }
    }
}
