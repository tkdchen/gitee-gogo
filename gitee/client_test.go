package gitee

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResponsePaginationAndRate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Link", `<https://gitee.com/api/v5/repos/o/r/pulls?page=2>; rel="next", <https://gitee.com/api/v5/repos/o/r/pulls?page=5>; rel="last"`)
		w.Header().Set("X-RateLimit-Limit", "5000")
		w.Header().Set("X-RateLimit-Remaining", "4999")
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()

	client := NewClient("token", srv.URL+APIVersionPrefix)
	_, resp, err := client.PullRequestsService.List(context.Background(), "o", "r", &PullRequestsListOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.NextPage != 2 || resp.PrevPage != 0 || resp.FirstPage != 0 || resp.LastPage != 5 {
		t.Errorf("got pages next=%d prev=%d first=%d last=%d, want 2/0/0/5",
			resp.NextPage, resp.PrevPage, resp.FirstPage, resp.LastPage)
	}
	wantRate := Rate{Limit: 5000, Remaining: 4999}
	if resp.Rate != wantRate {
		t.Errorf("got rate %+v, want %+v", resp.Rate, wantRate)
	}
}

func TestResponseError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"not found"}`))
	}))
	defer srv.Close()

	client := NewClient("token", srv.URL+APIVersionPrefix)
	_, resp, err := client.RepositoriesService.Get(context.Background(), "o", "r")
	if err == nil {
		t.Fatal("expected an error")
	}

	var errResp *ErrorResponse
	if !errors.As(err, &errResp) {
		t.Fatalf("got error type %T, want *ErrorResponse", err)
	}
	if errResp.Message != "not found" {
		t.Errorf("got message %q, want %q", errResp.Message, "not found")
	}
	if resp == nil || resp.StatusCode != http.StatusNotFound {
		t.Errorf("got response %v, want status 404", resp)
	}
}
