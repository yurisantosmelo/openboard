package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

const maxCommentBodyLength = 10000

var (
	// ErrCommentNotFound reports a Comment that does not exist on the Work Item.
	ErrCommentNotFound = errors.New("comment not found")
	// ErrInvalidCommentBody reports a blank or oversized Comment body.
	ErrInvalidCommentBody = errors.New("comment body must be 1-10000 characters and not blank")
)

// CommentID identifies a Comment on a Work Item.
type CommentID string

// Comment is a discussion entry posted on a Work Item.
type Comment struct {
	ID             CommentID
	WorkItemID     WorkItemID
	ProjectID      ProjectID
	AuthorID       UserID
	AuthorUsername string
	AuthorName     string
	Body           string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// ParseCommentID normalizes a Comment path ID; non-UUID values name no Comment.
func ParseCommentID(raw string) (CommentID, error) {
	id, ok := parseUUID(raw)
	if !ok {
		return "", ErrCommentNotFound
	}
	return CommentID(id), nil
}

// ParseCommentBody trims a Comment body and ensures it is 1-10000 non-blank characters.
func ParseCommentBody(raw string) (string, error) {
	body := strings.TrimSpace(raw)
	if body == "" || utf8.RuneCountInString(body) > maxCommentBodyLength {
		return "", ErrInvalidCommentBody
	}
	return body, nil
}

// CanManageComment reports whether actor with role may edit or delete comment c.
// Authors can manage their own Comments, and Workspace Owners can moderate any Comment.
func CanManageComment(c Comment, actor Actor, role Role) bool {
	if !role.CanWriteWorkItems() {
		return false
	}
	return c.AuthorID == actor.UserID || role.CanManageProject()
}
