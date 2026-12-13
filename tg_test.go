
package tg

import (
	"testing"
)

// https://pkg.go.dev/testing

func TestTg(t *testing.T) {

	msg := ""
	msg += Esc("special chars: \\*_[]()~`>#+-=|{}.!") + NL
	msg += Bold("bold") + NL
	msg += Italic("italic") + NL
	msg += Underline("underline") + NL
	msg += BoldUnderline("bold underline") + NL
	msg += ItalicUnderline("italic underline") + NL
	msg += Spoiler("spoiler") + NL
	msg += Code("code") + NL
	msg += Link("bots api link", "https://core.telegram.org/bots/api") + NL
	msg += Pre("  pre * "+NL+"  * - * "+NL+"  * formatted") + NL
	msg += Quote("normal"+NL+"quote"+NL+"block"+NL+"shows"+NL+"all"+NL+"lines") + NL
	msg += ExpandQuote("expandable"+NL+"quote"+NL+"block"+NL+"hides"+NL+"lines"+NL+"until"+NL+"expanded") +NL

	perr("INFO message [-" + NL + msg + NL + "-]")

	ApiToken = ""

	res, err := SendMessage(SendMessageRequest{
		ChatId: "",
		Text: msg,
		LinkPreviewOptions: LinkPreviewOptions{IsDisabled: true},
	})
	if err!=nil { t.Error(err) }
	if res!=nil {
		perr(F("INFO SendMessage result message id <%v>", res.Id))
	}

}
