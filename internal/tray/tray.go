package tray

import (
	"log"

	"github.com/getlantern/systray"
)

var (
	onOpen  func()
	onQuit  func()
	icon    []byte
)

func Init(iconData []byte, openFn, quitFn func()) {
	icon = iconData
	onOpen = openFn
	onQuit = quitFn
}

func Run() {
	systray.Run(onReady, onExit)
}

func onReady() {
	if len(icon) > 0 {
		systray.SetIcon(icon)
	}
	systray.SetTitle("p2p-chat")
	systray.SetTooltip("p2p-chat — LAN peer-to-peer")

	mOpen := systray.AddMenuItem("Ouvrir", "Afficher l'interface")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quitter", "Fermer p2p-chat")

	go func() {
		for {
			select {
			case <-mOpen.ClickedCh:
				if onOpen != nil {
					onOpen()
				}
			case <-mQuit.ClickedCh:
				if onQuit != nil {
					onQuit()
				}
				return
			}
		}
	}()
}

func onExit() {
	log.Println("systray exited")
}

func Quit() {
	systray.Quit()
}
