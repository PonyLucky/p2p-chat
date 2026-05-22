import QtQuick 6.4
import QtQuick.Controls 6.4
import QtQuick.Layouts 6.4
import QtQuick.Window 6.4
import "screens"
import "components"

ApplicationWindow {
    id: root
    visible: true
    width: 900
    height: 640
    minimumWidth: 600
    minimumHeight: 400
    title: "p2p-chat"

    property string currentScreen: "home"
    property int activePeerID: -1
    property string activePeerName: ""
    property string activeCallID: ""
    property string activeCallType: ""

    // Track context properties — bindings re-evaluate when ctx.SetContextProperty2 is called
    property string trackedCallID: incomingCallID
    onTrackedCallIDChanged: {
        if (trackedCallID !== "") {
            incomingCallDialog.callID = trackedCallID
            incomingCallDialog.callType = incomingCallType
            incomingCallDialog.open()
        }
    }

    property string trackedApprovalKey: pendingApprovalKey
    onTrackedApprovalKeyChanged: {
        if (trackedApprovalKey !== "") {
            approvalDialog.peerName = pendingApprovalName
            approvalDialog.peerKey = trackedApprovalKey
            approvalDialog.open()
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
            onPeerSelected: function(peerID, peerName) {
                root.activePeerID = peerID
                root.activePeerName = peerName
                bridge.loadHistory(peerID)
            }
            onCallRequested: function(peerID, peerName) {
                root.activePeerID = peerID
                root.activePeerName = peerName
                root.activeCallType = "audio"
                bridge.startCall(peerID, "audio")
                root.currentScreen = "call"
            }
            onSettingsRequested: {
                root.currentScreen = "settings"
            }
        }

        CallScreen {
            id: callScreen
            peerName: root.activePeerName
            callID: root.activeCallID
            onHangUp: {
                bridge.hangUp(root.activeCallID)
                root.currentScreen = "home"
                root.activeCallID = ""
            }
            onScreenshareToggled: function(enabled) {
                if (enabled) {
                    bridge.startScreenshare(root.activeCallID)
                } else {
                    bridge.stopScreenshare(root.activeCallID)
                }
            }
        }

        SettingsScreen {
            id: settingsScreen
            onBack: {
                root.currentScreen = "home"
            }
        }
    }

    // Incoming call dialog
    IncomingCallDialog {
        id: incomingCallDialog
        onAccepted: function() {
            bridge.acceptCall(callID)
            root.activeCallID = callID
            root.currentScreen = "call"
        }
        onRejected: function() {
            bridge.rejectCall(callID)
        }
    }

    // Approval dialog
    ApprovalDialog {
        id: approvalDialog
        onApproved: function(peerID) {
            bridge.approvePeer(peerID)
        }
        onRejected: {
            bridge.rejectPeer(approvalDialog.peerID)
        }
    }

    // Status bar
    footer: Rectangle {
        height: 24
        color: "#1a1a2e"
        Label {
            anchors.centerIn: parent
            text: {
                var s = typeof daemonStatus !== "undefined" ? daemonStatus : "idle"
                switch(s) {
                    case "idle":      return "● En attente"
                    case "connected": return "● Connecté"
                    case "in_call":   return "● En appel"
                    default:          return "● " + s
                }
            }
            color: {
                var s = typeof daemonStatus !== "undefined" ? daemonStatus : "idle"
                switch(s) {
                    case "idle":      return "#888888"
                    case "connected": return "#4caf50"
                    case "in_call":   return "#ff9800"
                    default:          return "#888888"
                }
            }
            font.pixelSize: 12
        }
    }
}
