import QtQuick 6.4
import QtQuick.Controls 6.4
import QtQuick.Layouts 6.4
import QtQuick.Window 6.4
import QtMultimedia 6.4
import "screens"
import "components"

ApplicationWindow {
    id: root
    visible: true
    width: 960
    height: 660
    minimumWidth: 640
    minimumHeight: 440
    title: "p2p-chat"

    onClosing: function(close) {
        close.accepted = false
        root.hide()
    }

    onActiveChanged: {
        bridgeCmds.windowActive = JSON.stringify({active: active})
    }

    // Breeze Dark palette
    readonly property color bgBase:       "#232629"
    readonly property color bgNormal:     "#31363b"
    readonly property color bgAlternate:  "#3d4248"
    readonly property color bgButton:     "#3d4248"
    readonly property color textNormal:   "#eff0f1"
    readonly property color textSubtle:   "#9fa4aa"
    readonly property color accent:       "#3daee9"
    readonly property color accentHover:  "#5bc4f5"
    readonly property color borderColor:  "#54585d"
    readonly property color successColor: "#27ae60"
    readonly property color warningColor: "#f67400"
    readonly property color errorColor:   "#da4453"

    property string currentScreen: "home"
    property int activePeerID: -1
    property string activePeerName: ""
    property bool activePeerApproved: true
    property string activePeerPublicKey: ""
    property bool activePeerAwaitingTheirApproval: false
    property string activeCallID: ""
    property string activeCallType: ""

    background: Rectangle { color: root.bgBase }

    // ── Sound effects ───────────────────────────────────────────────────────
    SoundEffect { id: sndClick;           source: "../../assets/audio/click.wav"            }
    SoundEffect { id: sndMessageReceived; source: "../../assets/audio/message_received.wav" }
    SoundEffect { id: sndMessageSent;     source: "../../assets/audio/message_sent.wav"     }
    SoundEffect { id: sndCallEnd;         source: "../../assets/audio/call_end.wav"         }
    SoundEffect { id: sndCallReceived; source: "../../assets/audio/call_received.wav"; loops: SoundEffect.Infinite }

    property int _soundMsgRecv: typeof soundMsgReceived !== "undefined" ? soundMsgReceived : 0
    on_SoundMsgRecvChanged: { if (_soundMsgRecv > 0) sndMessageReceived.play() }

    property string trackedCallID: incomingCallID
    onTrackedCallIDChanged: {
        if (trackedCallID !== "") {
            sndCallReceived.play()
            incomingCallDialog.callID = trackedCallID
            incomingCallDialog.callType = incomingCallType
            incomingCallDialog.peerName = incomingCallerName
            incomingCallDialog.open()
        }
    }

    property string trackedCallEndedReason: typeof callEndedReason !== "undefined" ? callEndedReason : ""
    onTrackedCallEndedReasonChanged: {
        if (trackedCallEndedReason !== "" && root.currentScreen === "call") {
            if (trackedCallEndedReason === "remote_hangup") sndCallEnd.play()
            root.currentScreen = "home"
            root.activeCallID = ""
        }
    }

    property string trackedApprovalKey: pendingApprovalKey
    onTrackedApprovalKeyChanged: {
        if (trackedApprovalKey !== "") {
            approvalDialog.peerName = pendingApprovalName
            approvalDialog.peerKey = trackedApprovalKey
            approvalDialog.peerID = pendingApprovalPeerID
            approvalDialog.open()
        }
    }

    Shortcut {
        sequence: "Ctrl+Q"
        onActivated: Qt.quit()
    }

    Shortcut {
        sequence: "Ctrl+H"
        onActivated: root.hide()
    }

    Shortcut {
        sequence: "Escape"
        enabled: currentScreen !== "home" && currentScreen !== "call"
        onActivated: currentScreen = "home"
    }

    Shortcut {
        sequence: "Ctrl+W"
        enabled: currentScreen === "home" && activePeerID >= 0
        onActivated: {
            root.activePeerID = -1
            root.activePeerName = ""
        }
    }

    StackLayout {
        id: stack
        anchors.fill: parent
        currentIndex: {
            switch (currentScreen) {
                case "home":     return 0
                case "call":     return 1
                case "settings": return 2
                default:         return 0
            }
        }

        HomeScreen {
            id: homeScreen
            onPeerSelected: function(peerID, peerName, approved, publicKey, awaitingTheirApproval) {
                root.activePeerID = peerID
                root.activePeerName = peerName
                root.activePeerApproved = approved
                root.activePeerPublicKey = publicKey
                root.activePeerAwaitingTheirApproval = awaitingTheirApproval
                bridge.LoadHistory(peerID)
            }
            onApprovePeerRequested: function(peerID, peerName, peerKey) {
                approvalDialog.peerID = peerID
                approvalDialog.peerName = peerName
                approvalDialog.peerKey = peerKey
                approvalDialog.open()
            }
            onCallRequested: function(peerID, peerName, inputDevice, outputDevice) {
                sndClick.play()
                root.activePeerID = peerID
                root.activePeerName = peerName
                root.activeCallType = "audio"
                bridge.StartCall(peerID, "audio", inputDevice, outputDevice)
                root.currentScreen = "call"
            }
            onPeerRemoved: function(peerID) {
                bridge.RemovePeer(peerID)
                root.activePeerID = -1
                root.activePeerName = ""
            }
            onSettingsRequested: {
                sndClick.play()
                root.currentScreen = "settings"
            }
            onMessageSent: sndMessageSent.play()
        }

        CallScreen {
            id: callScreen
            peerName: root.activePeerName
            callID: root.activeCallID
            onHangUp: {
                sndCallEnd.play()
                bridge.HangUp(root.activeCallID)
                root.currentScreen = "home"
                root.activeCallID = ""
            }
            onScreenshareToggled: function(enabled) {
                sndClick.play()
                if (enabled) bridge.StartScreenshare(root.activeCallID)
                else         bridge.StopScreenshare(root.activeCallID)
            }
        }

        SettingsScreen {
            id: settingsScreen
            onBack: { root.currentScreen = "home" }
        }
    }

    IncomingCallDialog {
        id: incomingCallDialog
        onAccepted: function() {
            sndCallReceived.stop()
            sndClick.play()
            bridge.AcceptCall(callID, incomingCallDialog.selectedInputDevice, incomingCallDialog.selectedOutputDevice)
            root.activeCallID = callID
            root.currentScreen = "call"
        }
        onRejected: function() {
            sndCallReceived.stop()
            sndClick.play()
            bridge.RejectCall(callID)
        }
    }

    ApprovalDialog {
        id: approvalDialog
        onApproved: function(peerID) {
            sndClick.play()
            bridge.ApprovePeer(peerID)
            if (peerID === root.activePeerID) {
                root.activePeerApproved = true
            }
        }
        onRejected: {
            sndClick.play()
            bridge.RejectPeer(approvalDialog.peerID)
        }
        onBlocked: function(peerID) {
            sndClick.play()
            bridge.BlockPeer(peerID)
        }
    }

    footer: Rectangle {
        height: 28
        color: root.bgBase

        Rectangle {
            width: parent.width
            height: 1
            color: root.borderColor
        }

        RowLayout {
            anchors {
                fill: parent
                leftMargin: 16
                rightMargin: 16
            }
            spacing: 8

            Rectangle {
                width: 8
                height: 8
                radius: 4
                color: {
                    var s = typeof daemonStatus !== "undefined" ? daemonStatus : "idle"
                    switch(s) {
                        case "connected": return root.successColor
                        case "in_call":   return root.warningColor
                        default:          return root.textSubtle
                    }
                }
            }

            Label {
                text: {
                    var s = typeof daemonStatus !== "undefined" ? daemonStatus : "idle"
                    switch(s) {
                        case "idle":      return "En attente"
                        case "connected": return "Connecté"
                        case "in_call":   return "En appel"
                        default:          return s
                    }
                }
                color: root.textSubtle
                font.pixelSize: 12
            }

            Item { Layout.fillWidth: true }
        }
    }
}
