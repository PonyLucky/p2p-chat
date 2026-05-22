package tray

import (
	"github.com/getlantern/systray"
)

var (
	onOpen func()
	onQuit func()
	icon   []byte
)

func Init(iconData []byte, openFn, quitFn func()) {
	icon = iconData
	onOpen = openFn
	onQuit = quitFn
}

// Run registers the systray without starting a separate GTK event loop.
// Qt's GLib event dispatcher (QEventDispatcherGlib) already iterates
// g_main_context_default(), so GTK/appindicator events are handled by Qt.
// Running gtk_main() in a goroutine alongside Qt would cause both to compete
// for the same GLib default context, leading to GLib assertion failures.
func Run() {
	systray.Register(onReady, nil)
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

func Quit() {
	systray.Quit()
}
