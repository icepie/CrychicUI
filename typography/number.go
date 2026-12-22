package typography

import (
	"math"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"github.com/icepie/CrychicUI/kit"
)

// formatLocale returns the viewer's regional format.
func formatLocale() string { c := ui.Current(); return c.Region().Get().FormatLocale(c.Locale()) }

// finiteNumber rejects NaN and infinities.
func finiteNumber(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// Number is localized text with rolling digits.
func Number(value float64) ui.Element {
	if !finiteNumber(value) {
		panic("typography: Number value must be finite")
	}
	return kit.Numeric(i18n.FormatNumber(formatLocale(), value, i18n.NumberOptions{}))
}
