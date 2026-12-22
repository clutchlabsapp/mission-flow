package records

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/clutchlabsapp/mission-flow/server/internal/api"
	"github.com/clutchlabsapp/mission-flow/server/internal/db"
	"github.com/clutchlabsapp/mission-flow/server/internal/meta"
	"github.com/clutchlabsapp/mission-flow/server/internal/sqlq"
	"github.com/google/uuid"
)

// MaxCommentLength is in characters.
const MaxCommentLength = 5000

// FeedLimit is how many comments a record's feed shows, newest first.
const FeedLimit = 100

// Comment is one comment in a record's feed: posted on it, or posted on
// another record and mentioning it.
type Comment struct {
	ID         string    `json:"id"`
	Body       string    `json:"body"`
	AuthorID   *string   `json:"authorId,omitempty"`
	AuthorName *string   `json:"authorName,omitempty"`
	CreatedAt  *api.Time `json:"createdAt,omitempty"`
	// Object and RecordID are where it was posted.
	Object   string `json:"objectApiName"`
	RecordID string `json:"recordId"`
	// RecordLabel names where it was posted, when that is somewhere else.
	RecordLabel  *string `json:"recordLabel,omitempty"`
	MentionsThis bool    `json:"mentionsThis"`
	CanDelete    bool    `json:"canDelete"`
	// at is the full-precision time, for merging the two halves of a feed.
	at time.Time
}

// Mention is a record a comment links to, written @[Label](object/id).
type Mention struct {
	Object   string
	RecordID string
}

var mentionPattern = regexp.MustCompile(`@\[([^\]\n]{1,200})\]\(([A-Za-z][A-Za-z0-9_]*)/([0-9A-Fa-f-]{36})\)`)

// Mentions finds each record a body mentions, once, in order.
func Mentions(body string) []Mention {
	seen := map[Mention]bool{}
	var found []Mention
	for _, match := range mentionPattern.FindAllStringSubmatch(body, -1) {
		id, err := uuid.Parse(match[3])
		if err != nil {
			continue
		}
		mention := Mention{Object: match[2], RecordID: strings.ToUpper(id.String())}
		if !seen[mention] {
			seen[mention] = true
			found = append(found, mention)
		}
	}
	return found
}

// relabel rewrites every mention of one record to carry its current name,
// so a mention cannot pose as a different record.
func relabel(body string, mention Mention, label string) string {
	label = strings.NewReplacer("]", ")", "\n", " ").Replace(label)
	if runes := []rune(label); len(runes) > 200 {
		label = string(runes[:200])
	}
	pattern := regexp.MustCompile(`(?i)@\[[^\]\n]{1,200}\]\(` + regexp.QuoteMeta(mention.Object+"/"+mention.RecordID) + `\)`)
	return pattern.ReplaceAllLiteralString(body, "@["+label+"]("+mention.Object+"/"+mention.RecordID+")")
}

// Comments is a record's feed: what was posted on it, and what was posted
// on other records the caller can see that mentions it, newest first.
func (s *Service) Comments(ctx context.Context, schema meta.ObjectSchema, recordID string) ([]Comment, error) {
	record, err := s.Get(ctx, schema, recordID)
	if err != nil {
		return nil, err
	}
	posted, err := s.queryComments(ctx, sqlq.Q(`WHERE c.object_api_name = `, sqlq.Arg(schema.APIName),
		` AND c.record_id = `, sqlq.Arg(s.DB.Flavor.ID(record.ID))))
	if err != nil {
		return nil, err
	}
	mentioning, err := s.queryComments(ctx, sqlq.Q(`JOIN comment_mentions m ON m.comment_id = c.id
		WHERE m.object_api_name = `, sqlq.Arg(schema.APIName), ` AND m.record_id = `, sqlq.Arg(s.DB.Flavor.ID(record.ID)),
		` AND NOT (c.object_api_name = `, sqlq.Arg(schema.APIName), ` AND c.record_id = `, sqlq.Arg(s.DB.Flavor.ID(record.ID)), `)`))
	if err != nil {
		return nil, err
	}
	feed := posted
	labels := map[Mention]*string{}
	for _, comment := range mentioning {
		host := Mention{Object: comment.Object, RecordID: comment.RecordID}
		if _, known := labels[host]; !known {
			label, err := s.readableLabel(ctx, host)
			if err != nil {
				return nil, err
			}
			labels[host] = label
		}
		if labels[host] == nil {
			continue
		}
		comment.RecordLabel, comment.MentionsThis = labels[host], true
		feed = append(feed, comment)
	}
	sort.SliceStable(feed, func(i, j int) bool { return feed[i].at.After(feed[j].at) })
	if len(feed) > FeedLimit {
		feed = feed[:FeedLimit]
	}
	return feed, s.nameAuthors(ctx, feed)
}

// PostComment adds a comment to a record the caller can read. Every
// mention must name a record the caller can read too.
func (s *Service) PostComment(ctx context.Context, schema meta.ObjectSchema, recordID, body string) (Comment, error) {
	return together(ctx, s, func(s *Service) (Comment, error) { return s.postComment(ctx, schema, recordID, body) })
}

func (s *Service) postComment(ctx context.Context, schema meta.ObjectSchema, recordID, body string) (Comment, error) {
	record, err := s.Get(ctx, schema, recordID)
	if err != nil {
		return Comment{}, err
	}
	body = strings.TrimSpace(body)
	if body == "" {
		return Comment{}, api.Fail(http.StatusBadRequest, "A comment needs some text")
	}
	if utf8.RuneCountInString(body) > MaxCommentLength {
		return Comment{}, api.Fail(http.StatusBadRequest, fmt.Sprintf("Comments are limited to %d characters", MaxCommentLength))
	}
	mentions := Mentions(body)
	for _, mention := range mentions {
		label, err := s.readableLabel(ctx, mention)
		if err != nil {
			return Comment{}, err
		}
		if label == nil {
			return Comment{}, api.Fail(http.StatusBadRequest, "A mentioned record doesn't exist or you can't see it")
		}
		body = relabel(body, mention, *label)
	}
	id := db.NewID()
	err = s.Write(ctx, "comment", func(tx *db.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO record_comments (id, object_api_name, record_id, body, author_id, created_at)
			VALUES ($1, $2, $3, $4, $5, $6)`, s.DB.Flavor.ID(id), schema.APIName, s.DB.Flavor.ID(record.ID), body,
			s.DB.Flavor.ID(s.Caller.UserID), s.DB.Flavor.Time(time.Now())); err != nil {
			return err
		}
		for _, mention := range mentions {
			if _, err := tx.ExecContext(ctx, `INSERT INTO comment_mentions (id, comment_id, object_api_name, record_id)
				VALUES ($1, $2, $3, $4)`, s.DB.Flavor.ID(db.NewID()), s.DB.Flavor.ID(id), mention.Object,
				s.DB.Flavor.ID(mention.RecordID)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Comment{}, err
	}
	created, err := s.queryComments(ctx, sqlq.Q(`WHERE c.id = `, sqlq.Arg(s.DB.Flavor.ID(id))))
	if err != nil {
		return Comment{}, err
	}
	return created[0], s.nameAuthors(ctx, created)
}

// DeleteComment removes a comment; only its author or an administrator may.
func (s *Service) DeleteComment(ctx context.Context, schema meta.ObjectSchema, recordID, commentID string) error {
	if !validID(recordID) || !validID(commentID) {
		return errCommentNotFound
	}
	found, err := s.queryComments(ctx, sqlq.Q(`WHERE c.id = `, sqlq.Arg(s.DB.Flavor.ID(commentID)),
		` AND c.object_api_name = `, sqlq.Arg(schema.APIName), ` AND c.record_id = `, sqlq.Arg(s.DB.Flavor.ID(recordID))))
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return errCommentNotFound
	}
	if !found[0].CanDelete {
		return api.Fail(http.StatusForbidden, "Only the author or an administrator can delete a comment")
	}
	return s.Write(ctx, "comment deletion", func(tx *db.Tx) error {
		return removeComments(ctx, tx, sqlq.Q(`id = `, sqlq.Arg(s.DB.Flavor.ID(commentID))))
	})
}

var errCommentNotFound = api.Fail(http.StatusNotFound, "Comment not found")

// removeComments deletes the comments the condition picks, and their
// mentions.
func removeComments(ctx context.Context, q sqlq.Querier, where sqlq.Frag) error {
	if _, err := sqlq.Q(`DELETE FROM comment_mentions WHERE comment_id IN (SELECT id FROM record_comments WHERE `, where, `)`).Exec(ctx, q); err != nil {
		return err
	}
	_, err := sqlq.Q(`DELETE FROM record_comments WHERE `, where).Exec(ctx, q)
	return err
}

// queryComments reads comments, newest first, up to the feed's length.
func (s *Service) queryComments(ctx context.Context, rest sqlq.Frag) ([]Comment, error) {
	rows, err := sqlq.Q(`SELECT c.id, c.body, c.author_id, c.created_at, c.object_api_name, c.record_id
		FROM record_comments c `, rest, ` ORDER BY c.created_at DESC, c.id LIMIT `, sqlq.Arg(FeedLimit)).Query(ctx, s.DB.Read)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Comment{}
	for rows.Next() {
		var (
			c                Comment
			id, author, host db.NullID
			at               db.NullTime
		)
		if err := rows.Scan(&id, &c.Body, &author, &at, &c.Object, &host); err != nil {
			return nil, err
		}
		c.ID, c.AuthorID, c.CreatedAt, c.RecordID = id.ID, author.Ptr(), api.TimeOf(at.Ptr()), host.ID
		if t := at.Ptr(); t != nil {
			c.at = *t
		}
		c.CanDelete = s.Caller.IsAdmin || (c.AuthorID != nil && *c.AuthorID == s.Caller.UserID)
		list = append(list, c)
	}
	return list, rows.Err()
}

func (s *Service) nameAuthors(ctx context.Context, comments []Comment) error {
	ids := map[string]bool{}
	for _, c := range comments {
		if c.AuthorID != nil {
			ids[*c.AuthorID] = true
		}
	}
	names, err := s.userNames(ctx, ids)
	if err != nil {
		return err
	}
	for i, c := range comments {
		if c.AuthorID != nil {
			if name, ok := names[*c.AuthorID]; ok {
				comments[i].AuthorName = &name
			}
		}
	}
	return nil
}

// readableLabel is a record's name, when it is live and the caller may read
// it; nil otherwise. A hidden or blank name reads as the object's label.
func (s *Service) readableLabel(ctx context.Context, mention Mention) (*string, error) {
	schemas, err := s.Schemas(ctx)
	if err != nil {
		return nil, err
	}
	schema, ok := schemas[mention.Object]
	if !ok {
		return nil, nil
	}
	record, err := s.Get(ctx, schema, mention.RecordID)
	var abort api.Abort
	if errors.As(err, &abort) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	label := meta.DisplayString(record.Data[schema.NameField])
	if label == "" {
		label = schema.Label
	}
	return &label, nil
}
