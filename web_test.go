package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1344"`) ||
		!strings.Contains(rec.Body.String(), `"porta":13440`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndProject(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo?lang=pt", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"genre":"noir"`) ||
		!strings.Contains(rec.Body.String(), `"lang":"pt"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"genre":"western","era":"technicolor","restrictions":["natural_light"],"budget":30000,"days":8,"lang":"es"}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/project", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"storyboard"`) ||
		!strings.Contains(rec.Body.String(), `"lang":"es"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/project", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/project", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET project should 405")
	}
}

func TestIndexServesStoryboard(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "board") ||
		!strings.Contains(rec.Body.String(), "ARA 1344") {
		t.Fatal("index")
	}
}
