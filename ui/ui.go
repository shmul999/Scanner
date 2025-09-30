package ui

import (
	"fmt"
	"image/color"
	"sort"
	"time"
	"tracker/monitor"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func RunApp() {
	a := app.New()
	w := a.NewWindow("System Monitor")
	w.Resize(fyne.NewSize(800, 700))

	cpuLabel := widget.NewLabel("CPU ...")
	memLabel := widget.NewLabel("Memory ...")
	diskLabel := widget.NewLabel("Disk: ...")
	statsContainer := container.NewVBox(
		widget.NewLabelWithStyle("System Metrics", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		cpuLabel,
		memLabel,
		diskLabel,
	)

	folderTitle := widget.NewLabelWithStyle("Folder Sizes", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	folderDiagram := container.NewVBox(folderTitle)

	pathEntry := widget.NewEntry()
	pathEntry.SetText(".")
	pathButton := widget.NewButton("Scan", nil)

	pathContainer := container.NewHBox(
		widget.NewLabel("Path:"),
		pathEntry,
		pathButton,
	)

	content := container.NewVBox(
		statsContainer,
		widget.NewSeparator(),
		pathContainer,
		folderDiagram,
	)

	w.SetContent(content)

	updateFolderDiagram := func(path string) {
		folderSizes, err := monitor.GetFolderSizes(path)
		if err != nil {
			fyne.Do(func() {
				folderDiagram.Objects = []fyne.CanvasObject{
					folderTitle,
					widget.NewLabel("Error scanning folder: " + err.Error()),
				}
			})
			return
		}

		// Сортируем папки по размеру (по убыванию)
		sort.Slice(folderSizes, func(i, j int) bool {
			return folderSizes[i].Size > folderSizes[j].Size
		})

		// Ограничиваем количество отображаемых папок
		maxFolders := 10
		if len(folderSizes) > maxFolders {
			folderSizes = folderSizes[:maxFolders]
		}

		fyne.Do(func() {
			// Очищаем текущую диаграмму
			diagramObjects := []fyne.CanvasObject{folderTitle}

			// Находим максимальный размер для масштабирования
			var maxSize uint64
			for _, folder := range folderSizes {
				if folder.Size > maxSize {
					maxSize = folder.Size
				}
			}

			colors := []color.Color{
				color.RGBA{R: 255, G: 99, B: 132, A: 255},
				color.RGBA{R: 54, G: 162, B: 235, A: 255},
				color.RGBA{R: 255, G: 159, B: 64, A: 255},
				color.RGBA{R: 75, G: 192, B: 192, A: 255},
				color.RGBA{R: 153, G: 102, B: 255, A: 255},
				color.RGBA{R: 255, G: 205, B: 86, A: 255},
				color.RGBA{R: 201, G: 203, B: 207, A: 255},
				color.RGBA{R: 255, G: 99, B: 255, A: 255},
				color.RGBA{R: 50, G: 205, B: 50, A: 255},
				color.RGBA{R: 70, G: 130, B: 180, A: 255},
			}

			// Создаем элементы диаграммы для каждой папки
			for i, folder := range folderSizes {
				colorIndex := i % len(colors)

				// Форматируем размер
				sizeText := formatBytes(folder.Size)
				percentage := float64(folder.Size) / float64(maxSize) * 100

				// Создаем бар
				bar := canvas.NewRectangle(colors[colorIndex])
				barWidth := int(float64(500) * float64(folder.Size) / float64(maxSize))
				if barWidth < 5 {
					barWidth = 5
				}
				bar.SetMinSize(fyne.NewSize(float32(barWidth), 25))

				infoText := fmt.Sprintf("%s: %s (%.1f%%)",
					folder.Name, sizeText, percentage)
				infoLabel := widget.NewLabel(infoText)
				infoLabel.Alignment = fyne.TextAlignLeading

				row := container.NewHBox(
					infoLabel,
					layout.NewSpacer(),
					bar,
				)
				row = container.NewPadded(row)

				diagramObjects = append(diagramObjects, row)
			}

			if len(folderSizes) == 0 {
				diagramObjects = append(diagramObjects,
					widget.NewLabel("No folders found or folders are empty"))
			}

			folderDiagram.Objects = diagramObjects
			folderDiagram.Refresh()
		})
	}

	pathButton.OnTapped = func() {
		updateFolderDiagram(pathEntry.Text)
	}

	go func() {
		for {
			stats, err := monitor.GetStats()
			fyne.Do(func() {
				if err != nil {
					cpuLabel.SetText("Error")
					memLabel.SetText("Error")
					diskLabel.SetText("Error")
				} else {
					cpuLabel.SetText(fmt.Sprintf("CPU: %.2f%%", stats.CPUUsage))
					memLabel.SetText(fmt.Sprintf("Memory: %.2f%%", stats.MemoryUsage))
					diskLabel.SetText(fmt.Sprintf("Disk used: %.2f GB / free: %.2f GB",
						float64(stats.DiskUsed)/1e9, float64(stats.DiskFree)/1e9))
				}
			})
			time.Sleep(2 * time.Second)
		}
	}()

	updateFolderDiagram(".")

	w.ShowAndRun()
}

// Вспомогательная функция для форматирования байтов в читаемый вид
func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
