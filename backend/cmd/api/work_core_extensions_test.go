package main

import (
	"fmt"
	"net/http"
	"testing"
)

func TestWorkItemOrderingSearchAndDatesE2E(t *testing.T) {
	admin := newAPIClient(t)
	fx := setupWorkProjectFixture(t, admin, "open")

	first := decodeBody[workItemBody](t, admin.expect(http.MethodPost, "/api/v1/projects/"+fx.project.ID+"/work-items",
		fmt.Sprintf(`{"work_item_type_id":%q,"title":"First card","start_date":"2026-11-01","due_date":"2026-11-10"}`, fx.types["User Story"]),
		http.StatusCreated))
	second := decodeBody[workItemBody](t, admin.expect(http.MethodPost, "/api/v1/projects/"+fx.project.ID+"/work-items",
		fmt.Sprintf(`{"work_item_type_id":%q,"title":"Second searchable card","due_date":"2026-11-20"}`, fx.types["User Story"]),
		http.StatusCreated))

	// Move second before first via PATCH relative placement.
	admin.expect(http.MethodPatch, "/api/v1/work-items/"+second.ID,
		fmt.Sprintf(`{"before_work_item_id":%q}`, first.ID), http.StatusOK)

	ordered := decodeBody[struct {
		Items []workItemBody `json:"items"`
	}](t, admin.expect(http.MethodGet, "/api/v1/projects/"+fx.project.ID+"/work-items", "", http.StatusOK))
	if len(ordered.Items) != 2 || ordered.Items[0].ID != second.ID {
		t.Fatalf("expected second before first, got %+v", ordered.Items)
	}

	// Search query filters by title.
	searched := decodeBody[struct {
		Items []workItemBody `json:"items"`
	}](t, admin.expect(http.MethodGet, "/api/v1/projects/"+fx.project.ID+"/work-items?search=searchable&sort_by=due_date&sort_order=asc", "", http.StatusOK))
	if len(searched.Items) != 1 || searched.Items[0].ID != second.ID {
		t.Fatalf("search result = %+v", searched.Items)
	}
}

func TestLabelsCommentsAndModulesE2E(t *testing.T) {
	admin := newAPIClient(t)
	fx := setupWorkProjectFixture(t, admin, "open")

	mod := decodeBody[struct {
		ID string `json:"id"`
	}](t, admin.expect(http.MethodPost, "/api/v1/projects/"+fx.project.ID+"/modules",
		`{"name":"Checkout","status":"in_progress"}`, http.StatusCreated))
	lbl := decodeBody[struct {
		ID string `json:"id"`
	}](t, admin.expect(http.MethodPost, "/api/v1/projects/"+fx.project.ID+"/labels",
		`{"name":"Backend","color":"#2563eb"}`, http.StatusCreated))

	wi := decodeBody[workItemBody](t, admin.expect(http.MethodPost, "/api/v1/projects/"+fx.project.ID+"/work-items",
		fmt.Sprintf(`{"work_item_type_id":%q,"module_id":%q,"title":"Process payment"}`, fx.types["User Story"], mod.ID),
		http.StatusCreated))
	admin.expect(http.MethodPost, "/api/v1/work-items/"+wi.ID+"/labels",
		fmt.Sprintf(`{"label_id":%q}`, lbl.ID), http.StatusCreated)

	filtered := decodeBody[struct {
		Items []workItemBody `json:"items"`
	}](t, admin.expect(http.MethodGet, "/api/v1/projects/"+fx.project.ID+"/work-items?module_id="+mod.ID+"&label_id="+lbl.ID, "", http.StatusOK))
	if len(filtered.Items) != 1 || filtered.Items[0].ID != wi.ID {
		t.Fatalf("module+label filter = %+v", filtered.Items)
	}

	comment := decodeBody[struct {
		ID string `json:"id"`
	}](t, admin.expect(http.MethodPost, "/api/v1/work-items/"+wi.ID+"/comments", `{"body":"Looks good"}`, http.StatusCreated))
	admin.expect(http.MethodPatch, "/api/v1/work-items/"+wi.ID+"/comments/"+comment.ID, `{"body":"Shipped"}`, http.StatusOK)
	admin.expect(http.MethodDelete, "/api/v1/work-items/"+wi.ID+"/comments/"+comment.ID, "", http.StatusNoContent)
}
