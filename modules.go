package main

import (
	"fmt"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func SetTime(window fyne.Window, initime time.Time) (*widget.Button, <-chan time.Time) {
	createdTime := initime

	timeChan := make(chan time.Time, 1)

	btn := widget.NewButton(createdTime.Format("15:04"), nil)

	btn.OnTapped = func() {
		hourEntry := widget.NewEntry()
		hourEntry.SetText(fmt.Sprintf("%02d", createdTime.Hour()))
		hourEntry.PlaceHolder = "时"

		minEntry := widget.NewEntry()
		minEntry.SetText(fmt.Sprintf("%02d", createdTime.Minute()))
		minEntry.PlaceHolder = "分"

		colon := widget.NewLabel(" : ")
		inputLayout := container.NewHBox(hourEntry, colon, minEntry)

		d := dialog.NewCustomConfirm(
			"设置时间",
			"确定",
			"取消",
			inputLayout,
			func(confirmed bool) {
				if !confirmed {
					return
				}
				h, errH := strconv.Atoi(hourEntry.Text)
				m, errM := strconv.Atoi(minEntry.Text)

				// if errH != nil|| errM != nil || h<0||h>23||m<0||m>59{
				// 	dialog.ShowError(fmt.Errorf("请输入有效的时间 (00:00 - 23:59)"),window),

				// 		return

				// }
				if errH != nil || errM != nil || h < 0 || h > 23 || m < 0 || m > 59 {
					dialog.ShowError(fmt.Errorf("请输入有效的时间 (00:00 - 23:59)"), window)
					return
				}
				now := time.Now()
				currentTime := time.Date(
					now.Year(), now.Month(), now.Day(),
					h, m, 0, 0, now.Location(),
				)
				btn.SetText(currentTime.Format("15:04"))

				select {
				case timeChan <- currentTime:
				default:

					select {
					case <-timeChan:
					default:
					}
					timeChan <- currentTime
				}
			},
			window,
		)
		d.Resize(fyne.NewSize(220, 120))
		d.Show()

	}
	return btn, timeChan
}
