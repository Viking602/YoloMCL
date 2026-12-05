package nativeui

import "github.com/egoist/mygo/ui"

type confirmationState struct {
	key, title, detail, action string
	confirm                    func()
	extra                      func(*ui.Context)
}

// confirmAction uses the existing modal surface for actions affecting a whole
// running game, several files, or an unsaved draft. Single-item confirmations
// use popconfirm instead, attached to their original button.
func (a *App) confirmAction(key, title, detail, action string, confirm func()) {
	if a.confirmation == nil {
		a.popconfirmKey = ""
		a.confirmation = &confirmationState{key: key, title: title, detail: detail, action: action, confirm: confirm}
		if a.win != nil {
			a.win.Update(func() {})
		}
	}
}

func (a *App) confirmationView(c *ui.Context) {
	host := c.Root()
	shown := ui.Local(host, "shown-confirmation", func() *confirmationState { return nil })
	req := a.confirmation
	closing := req == nil
	target, anim := float32(1), motionDialogEnter
	if closing {
		req = *shown
		if req == nil {
			return
		}
		target, anim = 0, motionDialogExit
	} else {
		if *shown == nil {
			host.Jump("confirmation-presence", 0)
		}
		*shown = req
	}
	var presence float32
	if a.reduceMotion(c) {
		presence = host.Jump("confirmation-presence", target)
	} else {
		presence = host.AnimateTo("confirmation-presence", target, anim)
	}
	if closing && presence <= .01 {
		*shown = nil
		return
	}
	s := uiScale(c)
	_, height := c.Size()
	paint := func(backdrop, box ui.Element) {
		p := activePalette
		backdrop.Material(modalScrimGlassMaterial(p, scaleColorAlpha(nebulaModalBackdropColor(p.Dark), presence), 7*presence))
		dialogSurface(box.Lang(a.lang()).Label(req.title).Width(520*s).MaxWidthPercent(94).MaxHeight(height-70).Padding(24*s), s)
		if !closing {
			// DialogBase focuses the first focusable child after recording the
			// opener. Calling AutoFocus here would overwrite the return target.
			box.Focusable().FocusRing(false)
		}
		if presence < 1 {
			box.Translate(0, 12*s*(1-presence))
		}
		ui.Column(c).FillWidth().Gap(16 * s).Children(func() {
			ui.Text(c, req.title).FontSize(typeTitle2 * s).Bold().TextColor(ink).FillWidth()
			scrollArea(c, "confirmation-detail").FillWidth().MaxHeight(max(100*s, height-220*s)).Children(func() { label(c, req.detail).FillWidth().MinWidth(0) })
			if req.extra != nil {
				req.extra(c)
			}
			ui.Row(c).FillWidth().Gap(12 * s).Justify(ui.End).Children(func() {
				if button(c, "confirmation-cancel", a.L("install_dialog.cancel"), "", false, false) && !closing {
					a.confirmation = nil
				}
				if button(c, "confirmation-accept", req.action, "", true, false) && !closing {
					a.confirmation = nil
					req.confirm()
				}
			})
		})
	}
	if closing {
		// Drop the modal focus scope immediately; the visual tail is inert
		// and never captures clicks, keys or assistive technology.
		ui.Overlay(c, func() {
			back := ui.Box(c.Key("confirmation-leaving")).Absolute().Fill().Center().IgnoreInput(true).AccessHidden(true)
			back.Children(func() {
				box := ui.Box(c)
				box.Children(func() { paint(back, box) })
			})
		})
		return
	}
	open := true
	ui.DialogBase(c.Key("confirmation-"+req.key), &open, paint)
	if !open {
		a.confirmation = nil
	}
}

// Popconfirm is deliberately built from PopoverBase: outside presses and Escape
// dismiss only this confirmation, and the toolkit restores its opener's focus.
func (a *App) popconfirm(c *ui.Context, anchor ui.Element, key string, clicked, disabled bool, title, detail, action string, confirm func()) {
	if clicked && !disabled {
		if a.popconfirmKey == key {
			a.popconfirmKey = ""
		} else {
			a.popconfirmKey = key
		}
	}
	if a.popconfirmKey != key {
		return
	}
	if disabled || a.confirmation != nil {
		a.popconfirmKey = ""
		return
	}
	s, open := uiScale(c), true
	close := func() { a.popconfirmKey = ""; anchor.Focus() }
	ui.PopoverBase(c.Key("popconfirm-"+key), anchor, &open, func(p ui.Element) {
		popover(p.Lang(a.lang()).Label(title).Width(336*s).MaxWidthPercent(94).Margin(8*s, 0, 0, 0).Padding(16*s).Focusable().AutoFocus().FocusRing(false), radiusPanel, s)
		if !a.reduceMotion(c) {
			p.Transition(ui.ElementTransition{Animation: &motionDialogEnter, Colors: true,
				Enter: &ui.Motion{Opacity: 0, Y: -6 * s}, Exit: &ui.Motion{Opacity: 0, Y: -4 * s}})
		}
		ui.Column(c).FillWidth().Gap(12 * s).Children(func() {
			ui.Text(c, title).FontSize(typeSubhead * s).Bold().TextColor(ink).FillWidth()
			label(c, detail).FontSize(typeFootnote * s).FillWidth()
			ui.Row(c).FillWidth().Gap(8 * s).Justify(ui.End).Children(func() {
				if button(c, "popconfirm-cancel-"+key, a.L("install_dialog.cancel"), "", false, false) {
					close()
				}
				if button(c, "popconfirm-accept-"+key, action, "", true, false) {
					close()
					confirm()
				}
			})
		})
	})
	if !open {
		close()
	}
}

func (a *App) confirmIcon(c *ui.Context, key, icon, action, title, detail string, height float32, disabled bool, confirm func()) {
	b := iconButtonElement(c, key, icon, action, height, disabled)
	a.popconfirm(c, b, key, b.Clicked(), disabled, title, detail, action, confirm)
}

func (a *App) confirmFixed(c *ui.Context, key, action, icon, title, detail string, width, height float32, disabled bool, confirm func(), confirmLabel ...string) {
	b, clicked := fixedButtonElement(c, key, action, icon, width, height, buttonSecondary, disabled)
	if len(confirmLabel) > 0 {
		action = confirmLabel[0]
	}
	a.popconfirm(c, b, key, clicked, disabled, title, detail, action, confirm)
}

func (a *App) requestStop(rootID, sessionID, name string) {
	if a.confirmation != nil {
		return
	}
	ids, labels := []string{}, map[string]string{}
	selected := sessionID
	if sessionID == "" && a.service != nil {
		sessions := a.service.Sessions("")
		for _, session := range sessions {
			if session.RootID != rootID || session.State != "running" {
				continue
			}
			ids = append(ids, session.ID)
			labels[session.ID] = a.sessionLabel(session, sessions)
			if selected == "" || a.root() != nil && session.Version == a.root().SelectedVersion {
				selected = session.ID
			}
		}
		if len(ids) == 1 {
			name += "\n" + labels[ids[0]]
		}
	}
	a.confirmAction("stop-game", a.tr().HomeStopBtn, name+"\n"+a.L("floating.stop_hint"), a.L("floating.stop_action"), func() {
		a.execute("stopSession", map[string]string{"id": selected}, nil)
	})
	if len(ids) > 1 {
		a.confirmation.extra = func(c *ui.Context) {
			selectBoxFull(c, "stop-session-choice", a.L("floating.stop_target"), &selected, ids, nil, func(id string) string { return labels[id] }).FillWidth()
		}
	}
}

func (a *App) requestPackRollback(rootID, backupID, name string) {
	a.confirmAction("rollback-pack", a.tr().PackRollbackPrefix+name, name+"\n"+a.L("floating.rollback_hint"), a.L("floating.rollback_action"), func() {
		a.execute("rollbackPack", map[string]string{"rootId": rootID, "id": backupID}, a.taskAdded)
	})
}
