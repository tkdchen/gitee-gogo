package gitee

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFileNameFromContentDisposition(t *testing.T) {
	tests := []struct {
		name               string
		contentDisposition string
		filePath           string
		want               string
	}{
		{
			name:               "plain filename",
			contentDisposition: "attachment; filename=pipeline.yaml",
			filePath:           ".tekton/pipeline.yaml",
			want:               "pipeline.yaml",
		},
		{
			name:               "quoted filename with spaces",
			contentDisposition: `attachment; filename="my pipeline.yaml"`,
			filePath:           ".tekton/pipeline.yaml",
			want:               "my pipeline.yaml",
		},
		{
			name:               "RFC 2231 encoded filename",
			contentDisposition: `attachment; filename*=UTF-8''%E2%82%AC%20rates.yaml`,
			filePath:           ".tekton/pipeline.yaml",
			want:               "€ rates.yaml",
		},
		{
			name:               "header filename takes precedence over file path",
			contentDisposition: "attachment; filename=from-header.yaml",
			filePath:           ".tekton/from-path.yaml",
			want:               "from-header.yaml",
		},
		{
			name:               "missing header falls back to file path",
			contentDisposition: "",
			filePath:           ".tekton/pipeline.yaml",
			want:               "pipeline.yaml",
		},
		{
			name:               "invalid header falls back to file path",
			contentDisposition: "attachment; filename=",
			filePath:           ".tekton/pipeline.yaml",
			want:               "pipeline.yaml",
		},
		{
			name:               "header without filename falls back to file path",
			contentDisposition: "attachment",
			filePath:           ".tekton/pipeline.yaml",
			want:               "pipeline.yaml",
		},
		{
			name:               "path traversal is sanitized",
			contentDisposition: `attachment; filename="../../etc/passwd"`,
			filePath:           ".tekton/pipeline.yaml",
			want:               "passwd",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fileNameFromContentDisposition(tt.contentDisposition, tt.filePath); got != tt.want {
				t.Errorf("fileNameFromContentDisposition() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetRawFileFileNameFromContentDisposition(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="from-header.yaml"`)
		_, _ = w.Write([]byte("content"))
	}))
	defer srv.Close()

	client := NewClient("token", srv.URL+APIVersionPrefix)
	file, _, err := client.RepositoryFilesService.GetRawFile(context.Background(), "owner", "repo", ".tekton/from-path.yaml", "main")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if file.FileName != "from-header.yaml" {
		t.Errorf("got file name %q, want %q", file.FileName, "from-header.yaml")
	}
	if file.Content != "content" {
		t.Errorf("got content %q, want %q", file.Content, "content")
	}
}

func TestListDirectory(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.Path, "/api/v5/repos/owner/repo/contents/"; got != want {
			t.Errorf("request path = %q, want %q", got, want)
		}
		if got, want := r.URL.Query().Get("ref"), "main"; got != want {
			t.Errorf("ref = %q, want %q", got, want)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"type":"file","size":12,"name":"README.md","path":"README.md","sha":"abc","url":"u","html_url":"h","download_url":"d"},
			{"type":"file","size":34,"name":"main.py","path":"main.py","sha":"def","url":"u2","html_url":"h2","download_url":"d2"}
		]`))
	}))
	defer srv.Close()

	client := NewClient("token", srv.URL+APIVersionPrefix)
	entities, resp, err := client.RepositoryFilesService.ListDirectory(context.Background(), "owner", "repo", "", "main")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp == nil {
		t.Fatal("expected non-nil response")
	}
	if len(entities) != 2 {
		t.Fatalf("got %d entities, want 2", len(entities))
	}
	for i, want := range []struct {
		name string
		size int64
	}{
		{name: "README.md", size: 12},
		{name: "main.py", size: 34},
	} {
		if entities[i].Name == nil || *entities[i].Name != want.name {
			t.Errorf("entities[%d].Name = %v, want %q", i, entities[i].Name, want.name)
		}
		if entities[i].Size == nil || *entities[i].Size != want.size {
			t.Errorf("entities[%d].Size = %v, want %d", i, entities[i].Size, want.size)
		}
	}
}
