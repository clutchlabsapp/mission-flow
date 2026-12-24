package email

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"regexp"
	"slices"
	"strings"
)

// A message that tracks replies carries a random token twice: in its
// Message-ID, which a reply quotes in its headers, and in a last line, in
// case a mail program drops those.

var (
	replyToken    = regexp.MustCompile(`\bmf-[a-z2-7]{32}\b`)
	tokenEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)
)

// maxReplyTokens is the most tokens looked up from one reply. A long thread
// quotes one a message.
const maxReplyTokens = 100

// TrackReplies gives a message a token, and the line that shows it.
func (m *Message) TrackReplies(pluginID string) {
	b := make([]byte, 20)
	rand.Read(b)
	m.ReplyToken, m.ReplyPlugin = "mf-"+strings.ToLower(tokenEncoding.EncodeToString(b)), pluginID
	m.Body = strings.TrimRight(m.Body, "\n") + "\n\n--\n[" + m.ReplyToken + "]\n"
}

// MatchReply is the message a reply answers, by the first token of the
// plugin's in the reply's text. Nil if none.
func (o Outbox) MatchReply(ctx context.Context, pluginID, text string) (*Message, error) {
	var tried []string
	for _, token := range replyToken.FindAllString(strings.ToLower(text), -1) {
		if slices.Contains(tried, token) {
			continue
		}
		if tried = append(tried, token); len(tried) > maxReplyTokens {
			break
		}
		found, err := o.list(ctx, `WHERE reply_token = $1 AND reply_plugin = $2`, token, pluginID)
		if err != nil || len(found) > 0 {
			return first(found), err
		}
	}
	return nil, nil
}

func first(list []Message) *Message {
	if len(list) == 0 {
		return nil
	}
	return &list[0]
}
