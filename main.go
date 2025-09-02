package main

import (
	"embed"
	"io/fs"
	"log"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

//go:embed logo.png
var embeddedLogo embed.FS

func getLogoResource() fyne.Resource {
	data, err := fs.ReadFile(embeddedLogo, "logo.png")
	if err != nil {
		log.Fatal(err)
	}

	return fyne.NewStaticResource("logo", data)
}

func main() {
	a := app.New()
	w := a.NewWindow("DRG Sincronizador de partidas")
	w.Resize(fyne.NewSize(400, 200))
	w.SetFixedSize(true)

	w.SetIcon(getLogoResource())

	// Cargar la configuración guardada al inicio
	cfg := loadConfig()

	xboxEntry := widget.NewEntry()
	xboxEntry.SetText(cfg.XboxPath)

	steamEntry := widget.NewEntry()
	steamEntry.SetText(cfg.SteamPath)

	logWidget := widget.NewLabel("")
	logWidget.Wrapping = fyne.TextWrap(fyne.TextTruncateClip)

	btnSincronizar := widget.NewButton("Sincronizar", func() {
		var wg sync.WaitGroup
		var firstAge, secondAge time.Duration
		wg.Go(func() { firstAge, _ = AgeData(xboxEntry.Text) })
		wg.Go(func() { secondAge, _ = AgeData(steamEntry.Text) })
		wg.Wait()

		if firstAge > secondAge {
			_, err := CopyFile(steamEntry.Text, xboxEntry.Text)
			if err != nil {
				log.Println(err.Error())
				logWidget.SetText(logWidget.Text + err.Error())
				return
			}
		} else {
			_, err := CopyFile(xboxEntry.Text, steamEntry.Text)
			if err != nil {
				log.Println(err.Error())
				logWidget.SetText(logWidget.Text + err.Error())
				return
			}
		}

		logWidget.SetText("Sincronizacion exitosa")
		sendNotification("Sincronizacion exitosa")

		newConfig := Config{
			XboxPath:  xboxEntry.Text,
			SteamPath: steamEntry.Text,
		}
		saveConfig(newConfig)
	})

	contenidoCentral := container.NewVBox(
		widget.NewLabel("Ruta Xbox"),
		xboxEntry,
		widget.NewLabel("Ruta Steam"),
		steamEntry,
		btnSincronizar,
		logWidget,
	)

	contenidoPrincipal := container.New(layout.NewVBoxLayout(),
		layout.NewSpacer(),
		contenidoCentral,
		layout.NewSpacer(),
	)

	w.SetContent(contenidoPrincipal)

	w.ShowAndRun()
}
