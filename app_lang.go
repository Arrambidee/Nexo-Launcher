package main

// tr picks the text for Windows' own dialogs, which are opened from Go and so can't use the
// frontend's strings (frontend/src/lib/i18n.ts).
func (a *App) tr(en, es string) string {
	if a.cfg.Get().Language == "es" {
		return es
	}
	return en
}
