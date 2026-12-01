package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSum(t *testing.T) {
	cases := []struct{ x, y, want int }{
		{1, 2, 3},
		{0, 0, 0},
		{-5, 5, 0},
		{100, 250, 350},
	}
	for _, c := range cases {
		if got := Sum(c.x, c.y); got != c.want {
			t.Errorf("Sum(%d,%d) = %d, want %d", c.x, c.y, got, c.want)
		}
	}
}

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	newMux().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
}

func TestCalculateOK(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/calculate?x=4&y=6", nil)
	rr := httptest.NewRecorder()
	newMux().ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	var resp sumResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp.Result != 10 {
		t.Errorf("result = %d, want 10", resp.Result)
	}
}

func TestCalculateInvalidInput(t *testing.T) {
	for _, path := range []string{"/calculate?x=abc&y=6", "/calculate?x=1&y=", "/calculate"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rr := httptest.NewRecorder()
		newMux().ServeHTTP(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", path, rr.Code)
		}
	}
}

func TestCalculateWrongMethod(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/calculate?x=1&y=2", nil)
	rr := httptest.NewRecorder()
	newMux().ServeHTTP(rr, req)
	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rr.Code)
	}
}
