package main

import (
	"maps"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"tinyasr-desktop/internal/i18n"
	"tinyasr-desktop/internal/models"
)

func languageCodes() []string {
	codes := slices.Collect(maps.Keys(models.Languages))
	slices.SortFunc(codes, func(a, b string) int { return strings.Compare(models.Languages[a], models.Languages[b]) })
	return codes
}

type languageManager struct {
	open                    *ui.Signal[bool]
	query, confirm, message *ui.Signal[string]
	revision                *ui.Signal[int]
}

func newLanguageManager() languageManager {
	return languageManager{open: ui.NewSignal(false), query: ui.NewSignal(""), confirm: ui.NewSignal(""), message: ui.NewSignal(""), revision: ui.NewSignal(0)}
}

func packCodes(code string) string {
	var codes []string
	for _, c := range langCodes {
		if models.SamePack(c, code) {
			codes = append(codes, c)
		}
	}
	return strings.Join(codes, ", ")
}

func (m *languageManager) close() {
	m.confirm.Set("")
	m.open.Set(false)
}

func (a *app) languageView() {
	p := a.panel
	m := &p.languages
	ui.Row().Style(row).Children(func() {
		ui.Text(i18n.T("Языки речи", "Speech languages")).Style(heading, grow)
		ui.Button(i18n.T("Готово", "Done")).OnClick(m.close)
	})
	ui.TextInput(m.query).Placeholder(i18n.T("Название или код", "Search by name or code"))
	ui.Show(func() bool { return m.message.Get() != "" }, func() {
		ui.Text(m.message).Style(label)
	})
	ui.Show(func() bool { return m.confirm.Get() != "" }, func() {
		ui.Column().Style(card, s.Gap(4)).Children(func() {
			ui.Text(func() string {
				return i18n.T("Удалить пакет? ", "Remove pack? ") + packCodes(m.confirm.Get())
			}).Style(s.FontSize(12))
			ui.Row().Style(row).Children(func() {
				ui.Button(i18n.T("Отмена", "Cancel")).OnClick(func() { m.confirm.Set("") })
				ui.Button(i18n.T("Удалить пакет", "Remove pack")).OnClick(func() {
					code := m.confirm.Peek()
					m.confirm.Set("")
					if err := models.Remove(a.dir, code, p.lang.Peek()); err != nil {
						m.message.Set(i18n.T("Не удалось удалить пакет", "Could not remove pack"))
						return
					}
					m.message.Set(i18n.T("Пакет удалён", "Pack removed"))
					m.revision.Set(m.revision.Peek() + 1)
				})
			})
		})
	})
	ui.ScrollView().Style(s.Grow(1), s.Basis(0), s.MinHeight(0)).Children(func() {
		ui.Column().Style(card).Children(func() {
			ui.For(func() []string {
				m.revision.Get()
				q := strings.ToLower(strings.TrimSpace(m.query.Get()))
				var installed []string
				for _, code := range langCodes {
					if !strings.Contains(strings.ToLower(langNames[code]+" "+code), q) {
						continue
					}
					if models.Installed(a.dir, code) {
						installed = append(installed, code)
					}
				}
				return installed
			}, func(code string) string { return code }, a.languageRow)
		})
	})
}

// languageRow — одна строка на язык: щелчок по названию выбирает установленный.
func (a *app) languageRow(code string) {
	p := a.panel
	m := &p.languages
	installed := func() bool {
		m.revision.Get()
		return models.Installed(a.dir, code)
	}
	title := func() {
		ui.Text(langNames[code]).Style(s.FontSize(13))
		ui.Text(code).Style(langMeta)
	}
	ui.Row().Style(langRow).Children(func() {
		ui.Show(installed, func() {
			use := i18n.T("Выбрать", "Use")
			ui.ButtonBase().Label(use+" "+langNames[code]).Style(langTitle, hoverRow).OnClick(func() {
				p.lang.Set(code)
				m.close()
			}).Children(title)
			ui.Show(func() bool { return p.lang.Get() == code }, func() {
				ui.Text("✓").Style(s.FontSize(13), s.TextColor(s.Palette.Accent), s.Padding(3))
			}, func() {
				ui.Show(func() bool { return !models.Bundled(code) && !models.SamePack(code, p.lang.Get()) }, func() {
					ui.ButtonBase().Style(actionLink).OnClick(func() { m.confirm.Set(code) }).Children(func() {
						ui.Text(i18n.T("Удалить", "Remove"))
					})
				})
			})
		})
	})
}

var (
	langRow   = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Height(24))
	langTitle = s.Of(s.Direction(s.Horizontal), s.Grow(1), s.Justify(s.Start), s.Align(s.Center), s.Gap(6), s.Padding(3), s.Radius(6))
	langMeta  = s.Of(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
	hoverRow  = s.Of(s.Hover(s.Background(s.RGBA(127, 127, 127, 0.2))))
)
