package handlers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestImportTemplatesToEventValidation(t *testing.T) {
	h := New(Dependencies{})

	cases := []struct {
		name string
		body string
	}{
		{name: "empty list", body: `{"templateIds":[]}`},
		{name: "missing list", body: `{}`},
		{name: "invalid json", body: `{bad`},
		{name: "too many ids", body: fmt.Sprintf(`{"templateIds":[%s]}`, strings.Repeat(`"t",`, maxTemplatesPerImport)+`"extra"`)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodPost, "/events/ev-1/modules/import-templates", strings.NewReader(tc.body))
			r.SetPathValue("eventID", "ev-1")
			h.ImportTemplatesToEvent(w, r)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body: %s)", w.Code, w.Body.String())
			}
		})
	}
}

func TestCreateEventRejectsExcessTemplateIDs(t *testing.T) {
	h := New(Dependencies{})
	body := fmt.Sprintf(`{"name":"Test","templateIds":[%s]}`, strings.Repeat(`"t",`, maxTemplatesPerImport)+`"extra"`)
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body))
	h.CreateEvent(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body: %s)", w.Code, w.Body.String())
	}
}
