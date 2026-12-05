package nativeui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Viking602/YoloMCL/internal/i18n"
	"github.com/Viking602/YoloMCL/internal/launcher"
)

// jobTitle is a task's display name in the current language.
func (a *App) jobTitle(j launcher.Job) string {
	key, arg := j.TitleKey, j.TitleArg
	if key == "" {
		key, arg, _ = launcher.JobTitleKey(j.Title)
	}
	if format, ok := i18n.Lookup(a.isEN(), "job.title."+key); ok {
		return fmt.Sprintf(format, arg)
	}
	return j.Title
}

// jobPill is the fixed-width title-bar progress pill: name, thin bar,
// smoothed speed (or the step name) and percent; several tasks aggregate.
func (a *App) jobPill(c *ui.Context) {
	s := uiScale(c)
	var run []launcher.Job
	for _, j := range a.snapshot.Jobs {
		if j.State == "running" || j.State == "queued" {
			run = append(run, j)
		}
	}
	if len(run) == 0 {
		return
	}
	var done, total, speed, bDone, bTotal int64
	for _, j := range run {
		speed += j.Speed
		bDone += j.BytesDone
		bTotal += j.BytesTotal
		done += int64(j.Done)
		total += int64(j.Total)
	}
	frac := 0.0
	switch {
	case bTotal > 0:
		frac = float64(bDone) / float64(bTotal)
	case total > 0:
		frac = float64(done) / float64(total)
	}
	frac = min(1, max(0, frac))
	name := a.jobTitle(run[0])
	message := strings.TrimSpace(a.jobMsg(run[0].Message))
	tip := name
	if run[0].Total > 0 {
		tip += fmt.Sprintf("  (%d/%d)", run[0].Done, run[0].Total)
	}
	if len(run) > 1 {
		name = fmt.Sprintf(a.L("task_indicator.tasks"), len(run))
		tip = ""
		for _, j := range run {
			tip += a.jobTitle(j) + "\n"
		}
	} else if message != "" {
		tip += "\n" + message
	}
	right := fmt.Sprintf("%d%%", int(frac*100))
	mid := ""
	if speed >= 1024 {
		mid = fmtSize(speed) + "/s"
	} else if len(run) == 1 {
		mid = jobStep(message)
	}
	p := activePalette
	b := tooltip(c, ui.ButtonBase(c.Key("title-job")).Label(a.L("task_indicator.view_downloads")), strings.TrimSpace(tip)).Width(300*s).Height(28).Shrink(0).Radius(radiusButton).Clip().Background(settingsGlassControlBg(p, false)).Border(1, settingsGlassCardBorder(p)).Cursor(ui.CursorPointer)
	if b.Hovered() {
		b.Background(settingsGlassControlBg(p, true))
	}
	if b.Children(func() {
		ui.Column(c).Fill().Gap(0).Children(func() {
			ui.Row(c).FillWidth().Grow(1).PaddingX(10 * s).Gap(8 * s).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, icons["download"]).Size(13*s, 13*s).TextColor(p.Accent).Shrink(0)
				ui.Text(c, name).FontSize(typeFootnote * s).FontWeight(600).TextColor(p.Text).SingleLine().Grow(1).Basis(0).MinWidth(0)
				ui.Box(c).Width(70 * s).Shrink(0).Clip().Children(func() {
					// Constrain the text itself so long filenames ellipsize instead
					// of extending left over the task name from an end-aligned box.
					ui.Text(c, mid).Font(uiSansFamily()).FontFeatures("tnum").FontSize(typeCaption * s).TextColor(p.TextMuted).FillWidth().MinWidth(0).TextAlign(ui.End).SingleLine()
				})
				ui.Box(c).Width(32 * s).Shrink(0).AlignItems(ui.End).Children(func() {
					numText(c, right, typeCaption*s, p.Text).FontWeight(650)
				})
			})
			trackBg, _ := glassChoiceTrackColors(p)
			ui.Row(c).FillWidth().Height(2.5 * s).Shrink(0).Background(trackBg).Children(func() {
				ui.Box(c).FillHeight().Width(0).Grow(float32(frac)).Background(p.Accent)
				ui.Box(c).FillHeight().Width(0).Grow(float32(1 - frac))
			})
		})
	}).Clicked() {
		a.goPage("tasks")
	}
}

// jobStep is the step part of a progress message ("正在校验" from
// "正在校验 (3/10): x.jar"), shown instead of a speed.
func jobStep(msg string) string {
	if i := strings.IndexAny(msg, "(（:："); i > 0 {
		msg = msg[:i]
	}
	return strings.TrimSpace(msg)
}
