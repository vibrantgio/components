package inventory

import (
	"gioui.org/layout"
	"gioui.org/unit"

	"github.com/vibrantgio/components/scrollbar"
	"github.com/vibrantgio/markdown"
	"github.com/vibrantgio/markdown/highlight"
	"github.com/vibrantgio/theme/tokens"
)

// The fence is the last block. It is a real excerpt rather than a list of token
// types: a highlighter style has to survive code as it is shaped. The comments
// in it are short and few: a comment is the widest run on its line, and long
// comments put the comment colour over most of the block.
const readingSample = "" +
	"# Reading sample\n" +
	"\n" +
	"## What a document surface has to carry\n" +
	"\n" +
	"A theme is not finished until running prose reads on it. This paragraph\n" +
	"carries a [link to gioui.org](https://gioui.org), a second one to the\n" +
	"[design system](https://github.com/vibrantgio), an inline `code chip`,\n" +
	"and some **bold** and *italic* and ~~struck~~ runs to set the weight\n" +
	"against the body.\n" +
	"\n" +
	"### Heading three, where the steps start to flatten\n" +
	"\n" +
	"- A bullet list item\n" +
	"- A second one, with `code` inside it\n" +
	"- A third\n" +
	"\n" +
	"1. An ordered item\n" +
	"2. The one after it\n" +
	"\n" +
	"#### Heading four\n" +
	"\n" +
	"- [x] A task that is done\n" +
	"- [ ] A task that is not\n" +
	"- [x] Another finished one\n" +
	"\n" +
	"| Family   | Kind      | Sections |\n" +
	"| -------- | --------- | -------: |\n" +
	"| Button   | Component |        1 |\n" +
	"| Card     | Pattern   |        1 |\n" +
	"| Markdown | Document  |        1 |\n" +
	"\n" +
	"> A blockquote stands off the page on its own bar, and is where a\n" +
	"> surface's muted text colour gets tested.\n" +
	"\n" +
	"---\n" +
	"\n" +
	"```go\n" +
	"// Package berth assigns vessels to the quay they fit on.\n" +
	"package berth\n" +
	"\n" +
	"import (\n" +
	"\t\"fmt\"\n" +
	"\t\"time\"\n" +
	")\n" +
	"\n" +
	"const clearance = 1.05 // room beyond a vessel's own length\n" +
	"\n" +
	"// A Berth is one place along the quay.\n" +
	"type Berth struct {\n" +
	"\tName   string\n" +
	"\tLength float64\n" +
	"\tFree   bool\n" +
	"\tUntil  time.Time\n" +
	"}\n" +
	"\n" +
	"// Assign puts v in the first berth long enough to hold it.\n" +
	"func (q *Quay) Assign(v Vessel) (*Berth, error) {\n" +
	"\tfor i := range q.berths {\n" +
	"\t\tb := &q.berths[i]\n" +
	"\t\tif !b.Free || b.Length < v.Length*clearance {\n" +
	"\t\t\tcontinue\n" +
	"\t\t}\n" +
	"\t\tb.Free, b.Until = false, time.Now().Add(72*time.Hour)\n" +
	"\t\tq.log.Printf(\"berth %s taken (%.1f m)\", b.Name, v.Length)\n" +
	"\t\treturn b, nil\n" +
	"\t}\n" +
	"\treturn nil, fmt.Errorf(\"no berth for %q at %.1f m\", v.Name, v.Length)\n" +
	"}\n" +
	"```\n"

// A plate of syntax at the top of the column takes the attention the colours,
// the components and the compositions are there to get, so the section is last.
// A caller that has to show the code first scrolls there with
// [Inventory.ItemIndex] and [CodeSectionName].
func (inv *Inventory) Reading(c tokens.PlatformColors) []Section {
	return []Section{{
		Name:   readingSectionName,
		Title:  "Markdown — headings, links, chips, lists, tasks, a table, a quote and a code fence in the chosen syntax highlighter style",
		Height: 1235,
		Body:   inv.readingBody(c),
	}}
}

const readingSectionName = "markdown-reading"

func CodeSectionName() string { return readingSectionName }

// The empty string, which is the value an [Inventory] starts with, means the
// highlighting package's own default; so does a name it does not recognise. It
// is a setting on the inventory rather than an argument to a section because
// which member of a style's pair reaches the fence is the appearance's to say.
func (inv *Inventory) SetCodeStyle(name string) {
	inv.SetCodeStyles(highlight.StylePair{Light: name, Dark: name})
}

// An unset member means the highlighting package's own default for that
// appearance, as does one it does not recognise.
func (inv *Inventory) SetCodeStyles(p highlight.StylePair) { inv.codeStyles = p }

// A name that no longer resolves falls back to the default for its appearance
// rather than failing the page.
func (inv *Inventory) applyStyle(st *markdown.Style, c tokens.PlatformColors) {
	highlight.ApplyPair(st, highlight.StylePair{
		Light: highlight.StyleOrDefault(inv.codeStyles.Light),
		Dark:  highlight.StyleOrDefault(inv.codeStyles.Dark),
	}, c)
}

// Everything around the fence stays the theme's, which is what makes the theme
// and the chosen style judgeable side by side on one screen.
func (inv *Inventory) markdownStyle(c tokens.PlatformColors) markdown.Style {
	style := markdown.FromTokens(c, inv.typography(), SectionSurface(c))
	inv.applyStyle(&style, c)
	if inv.windowBar != nil {
		style.CodeScrollbar = followBar(style.CodeScrollbar, *inv.windowBar)
		style.TableScrollbar = followBar(style.TableScrollbar, *inv.windowBar)
	}
	return style
}

// The window builds that bar from the platform's Show scroll bars setting,
// which it reads once where it is composed. Without a call, the bar in an
// overflowing fence and the bar under a wide table both fade. It is a setting on the inventory because the inventory is in
// a module with no composition root of its own: the setting belongs to
// whichever window shows the inventory.
func (inv *Inventory) SetScrollbar(bar scrollbar.Style) { inv.windowBar = &bar }

// The colours stay own's: each bar is built from the fill it is drawn on, and
// the window's bar is built from the window's column.
func followBar(own, window scrollbar.Style) scrollbar.Style {
	if window.FadeDelay == 0 {
		return own.Always()
	}
	own.FadeDelay = window.FadeDelay
	own.FadeDuration = window.FadeDuration
	return own
}

const readingMeasure unit.Dp = 560

func (inv *Inventory) readingBody(c tokens.PlatformColors) layout.Widget {
	style := inv.markdownStyle(c)
	return func(gtx layout.Context) layout.Dimensions {
		// LayoutColumn rather than Layout: the document is embedded in a
		// column that scrolls already, and its own viewport would fight the
		// outer one. LayoutColumn spends no Style.Measure, so the width is
		// set here.
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, gtx.Dp(readingMeasure))
		return inv.doc.LayoutColumn(gtx, inv.shaper, style)
	}
}
