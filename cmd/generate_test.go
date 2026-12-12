package cmd

import (
	"testing"

	"github.com/ollama/ollama/api"
)

func TestBuildToolURL(t *testing.T) {
	definedTools := map[string]bool{"wttr.in": true}
	call := func(name string, city any) api.ToolCall {
		var tc api.ToolCall
		tc.Function.Name = name
		tc.Function.Arguments = api.ToolCallFunctionArguments{"city": city}
		return tc
	}

	tests := []struct {
		name    string
		call    api.ToolCall
		want    string
		wantErr bool
	}{
		{name: "defined tool", call: call("wttr.in", "London"), want: "wttr.in/London"},
		{name: "city is path-escaped", call: call("wttr.in", "New York/../x?y=1"), want: "wttr.in/New%20York%2F..%2Fx%3Fy=1"},
		{name: "undefined tool", call: call("evil.example", "London"), wantErr: true},
		{name: "option-like tool name", call: call("-K/etc/passwd", "London"), wantErr: true},
		{name: "non-string city", call: call("wttr.in", 42), wantErr: true},
		{name: "empty city", call: call("wttr.in", " "), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := buildToolURL(definedTools, tt.call)
			if (err != nil) != tt.wantErr {
				t.Fatalf("buildToolURL() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("buildToolURL() = %q, want %q", got, tt.want)
			}
		})
	}
}
