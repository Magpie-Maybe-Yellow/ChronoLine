package main

import (
	"fmt"
	"image/color"
	"log"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

type Task struct {
	Name   string
	Color  string
	Start  time.Time
	Stop   time.Time
	Active bool
}

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("AuraRing")

	var newTask Task
	//名称和颜色控件
	var nameSet *widget.Entry
	nameSet = widget.NewEntry()
	nameSet.SetPlaceHolder("新名字")
	currentColor := color.NRGBA{R: 70, G: 130, B: 180, A: 255}
	colorRect := canvas.NewRectangle(currentColor)
	colorRect.SetMinSize(fyne.NewSize(20, 20))
	colorButton := widget.NewButton("", func() {
		//dialog.NewColorPicker是Fyne自带的颜色选择对话框
		colorPicker := dialog.NewColorPicker("选择颜色", "选择这个任务的代表色", func(c color.Color) {
			//在颜色选择后设定按钮上的颜色
			colorRect.FillColor = c
			colorRect.Refresh() //刷新方块颜色

			log.Println("当前名称：", nameSet.Text, "选中颜色", c) //日志
		}, myWindow)
		//把颜色选择框显示出来
		colorPicker.Show()
	})
	colorSet := container.NewMax(colorButton, colorRect)
	name_color := container.NewBorder(nil, nil, nil, colorSet, nameSet)

	//设定时间控件
	var (
		startBtn *widget.Button
		stopBtn  *widget.Button
		staChan  <-chan time.Time
		stpChan  <-chan time.Time
	)
	newTask.Start = time.Now()
	newTask.Stop = time.Now().Add(1 * time.Hour)
	startBtn, staChan = SetTime(myWindow, newTask.Start)

	go func(ch <-chan time.Time) {
		for newTime := range ch {
			newTask.Start = newTime

			fmt.Println("成功")
		}

	}(staChan)
	// newTask.Start <- staChan
	// go func(f float32) float32 {
	// 	for nweTime := range
	// }
	stopBtn, stpChan = SetTime(myWindow, newTask.Stop)
	go func(ch <-chan time.Time) {
		for newTime := range ch {
			newTask.Stop = newTime

			fmt.Println("成功")
		}

	}(stpChan)

	setTimeCon := container.NewGridWithColumns(2, startBtn, stopBtn)

	//提交控件
	referBtn := widget.NewButton("", func() {})
	setCon := container.NewVBox(name_color, setTimeCon, referBtn)

	// showCon := container.NewHBox()

	myWindow.SetContent(setCon)
	myWindow.Resize(fyne.NewSize(200, 300))
	fmt.Println(newTask)
	myWindow.ShowAndRun()
}
