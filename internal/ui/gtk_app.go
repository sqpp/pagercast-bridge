//go:build gtk

package ui

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"pagerbridge/internal/core"
	"pagerbridge/internal/socket"

	"github.com/diamondburned/gotk4-adwaita/pkg/adw"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

type GTKApp struct{}

func (g *GTKApp) Run(ctx context.Context, statusCh <-chan socket.Status, messageCh <-chan core.Message) {
	adw.Init()

	app := adw.NewApplication("com.pagerbridge.client", gio.ApplicationFlagsNone)
	app.ConnectActivate(func() {
		win := adw.NewApplicationWindow(&app.Application)
		win.SetTitle("PagerBridge")
		win.SetDefaultSize(920, 560)

		toolbar := adw.NewToolbarView()
		header := adw.NewHeaderBar()
		toolbar.AddTopBar(&header.Widget)

		page := adw.NewPreferencesPage()
		page.SetTitle("Socket Monitor")

		connectionGroup := adw.NewPreferencesGroup()
		connectionGroup.SetTitle("Connection")

		stateRow := adw.NewActionRow()
		stateRow.SetTitle("State")
		stateRow.SetSubtitle("offline")
		edgeRow := adw.NewActionRow()
		edgeRow.SetTitle("Active Edge")
		edgeRow.SetSubtitle("-")
		errRow := adw.NewActionRow()
		errRow.SetTitle("Error")
		errRow.SetSubtitle("-")

		connectionGroup.Add(&stateRow.PreferencesRow.Widget)
		connectionGroup.Add(&edgeRow.PreferencesRow.Widget)
		connectionGroup.Add(&errRow.PreferencesRow.Widget)
		page.Add(connectionGroup)

		scroll := gtk.NewScrolledWindow()
		scroll.SetVExpand(true)
		list := gtk.NewListBox()
		scroll.SetChild(list)
		messagesGroup := adw.NewPreferencesGroup()
		messagesGroup.SetTitle("Incoming Messages")
		messagesGroup.Add(scroll)
		page.Add(messagesGroup)

		toolbar.SetContent(&page.Widget)
		win.SetContent(&toolbar.Widget)
		win.Show()

		var mu sync.Mutex
		appendMessage := func(msg core.Message) {
			row := gtk.NewListBoxRow()
			body := fmt.Sprintf("[%s] edge=%s from=%s text=%s",
				msg.ReceivedAt.Format("15:04:05"), msg.EdgeName, msg.From, msg.Text)
			if msg.CliPocsagTag != "" && msg.CliPocsagBaud > 0 {
				ts := msg.ReceivedAt.Format("2006. 01. 02. 15:04:05")
				if msg.ReceivedAt.IsZero() {
					ts = "—"
				}
				body = fmt.Sprintf("%d %s  IN: %s  %s\n%s", msg.CliPocsagBaud, msg.CliPocsagTag, msg.From, ts, body)
			}
			if msg.CliExtra != "" {
				body += "\n" + strings.TrimRight(msg.CliExtra, "\n")
			}
			lbl := gtk.NewLabel(body)
			lbl.SetXAlign(0)
			row.SetChild(lbl)
			list.Prepend(row)
			for list.ObserveChildren().NItems() > 120 {
				if child := list.LastChild(); child != nil {
					list.Remove(child)
				} else {
					break
				}
			}
		}

		go func() {
			for {
				select {
				case <-ctx.Done():
					glib.IdleAdd(func() {
						app.Quit()
					})
					return
				case st := <-statusCh:
					st := st
					glib.IdleAdd(func() {
						mu.Lock()
						defer mu.Unlock()
						stateRow.SetSubtitle(string(st.State))
						if st.ActiveEdge == "" {
							edgeRow.SetSubtitle("-")
						} else {
							edgeRow.SetSubtitle(st.ActiveEdge)
						}
						if st.Error == "" {
							errRow.SetSubtitle("-")
						} else {
							errRow.SetSubtitle(st.Error)
						}
					})
				case msg := <-messageCh:
					msg := msg
					glib.IdleAdd(func() {
						mu.Lock()
						defer mu.Unlock()
						appendMessage(msg)
					})
				}
			}
		}()
	})

	_ = app.Run(nil)
}
