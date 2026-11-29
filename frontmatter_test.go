package main

import "testing"

func TestSplitFrontmatter(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantMeta string
		wantBody string
		wantErr  bool
	}{
		{
			name:     "normal file",
			input:    "---\ntitle: \"Hi\"\n---\nHello\n",
			wantMeta: "title: \"Hi\"",
			wantBody: "Hello\n",
		},
		{
			name:    "no opening ---",
			input:   "title: \"Hi\"\n---\nHello\n",
			wantErr: true,
		},
		{
			name:    "no closing ---",
			input:   "---\ntitle: \"Hi\"\nHello\n",
			wantErr: true,
		},
		{
			name:     "empty body, trailing newline",
			input:    "---\ntitle: \"Hi\"\n---\n",
			wantMeta: "title: \"Hi\"",
			wantBody: "",
		},
		{
			name:     "empty body, no trailing newline",
			input:    "---\ntitle: \"Hi\"\n---",
			wantMeta: "title: \"Hi\"",
			wantBody: "",
		},
		{
			name:     "windows line endings",
			input:    "---\r\ntitle: \"Hi\"\r\n---\r\nHello\r\n",
			wantMeta: "title: \"Hi\"",
			wantBody: "Hello\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			meta, body, err := splitFrontmatter([]byte(tc.input))
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if string(meta) != tc.wantMeta {
				t.Errorf("meta = %q, want %q", meta, tc.wantMeta)
			}
			if string(body) != tc.wantBody {
				t.Errorf("body = %q, want %q", body, tc.wantBody)
			}
		})
	}
}
