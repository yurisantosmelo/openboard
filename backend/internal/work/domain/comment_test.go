package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestCommentParsers(t *testing.T) {
	if id, err := ParseCommentID("99999999-9999-9999-9999-999999999991"); err != nil || id == "" {
		t.Fatalf("ParseCommentID valid = %q, %v", id, err)
	}
	if _, err := ParseCommentID("bad"); !errors.Is(err, ErrCommentNotFound) {
		t.Errorf("ParseCommentID invalid = %v; want ErrCommentNotFound", err)
	}
	if body, err := ParseCommentBody("  hello  "); err != nil || body != "hello" {
		t.Fatalf("ParseCommentBody valid = %q, %v", body, err)
	}
	if _, err := ParseCommentBody("   "); !errors.Is(err, ErrInvalidCommentBody) {
		t.Errorf("ParseCommentBody blank = %v", err)
	}
	if _, err := ParseCommentBody(strings.Repeat("x", 10001)); !errors.Is(err, ErrInvalidCommentBody) {
		t.Errorf("ParseCommentBody oversized = %v", err)
	}
}

func TestCanManageComment(t *testing.T) {
	c := Comment{AuthorID: "u1"}
	if !CanManageComment(c, Actor{UserID: "u1"}, RoleContributor) {
		t.Error("author contributor should manage own comment")
	}
	if CanManageComment(c, Actor{UserID: "u2"}, RoleContributor) {
		t.Error("other contributor must not manage comment")
	}
	if !CanManageComment(c, Actor{UserID: "u2"}, RoleOwner) {
		t.Error("workspace owner should moderate any comment")
	}
	if CanManageComment(c, Actor{UserID: "u1"}, RoleViewer) {
		t.Error("viewer must not manage comment")
	}
}
