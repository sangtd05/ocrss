//go:build (darwin || windows) && gui

package platform

import (
	"fyne.io/systray"
	"github.com/sangtd05/ocrss/src/server"
)

func Start(s *server.Server) {
	systrayOnReady := func() {
		systray.SetTemplateIcon(Icon, Icon)
		systray.SetTooltip("yarrss")

		menuOpen := systray.AddMenuItem("Open", "")
		systray.AddSeparator()
		menuQuit := systray.AddMenuItem("Quit", "")

		go func() {
			for {
				select {
				case <-menuOpen.ClickedCh:
					Open(s.GetAddr())
				case <-menuQuit.ClickedCh:
					systray.Quit()
				}
			}
		}()

		s.Start()
	}
	systray.Run(systrayOnReady, nil)
}
