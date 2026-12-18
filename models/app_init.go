package models

// InitCountries populates an empty country list and preserves later edits.
func InitCountries(ctx *Context) {
	if ctx.Countries().Exists() {
		return
	}

	for _, country := range countries {
		ctx.Countries().Add().
			SetCode(country.code).
			SetTitle(country.title).
			SetIcon(country.icon)
	}
}
