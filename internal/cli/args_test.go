package cli

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want Invocation
	}{
		{"no args opens the picker", nil,
			Invocation{Mode: ModePicker}},
		{"only jet flags open the picker", []string{"--all", "--plain"},
			Invocation{Mode: ModePicker, All: true, Plain: true}},
		{"task name runs task", []string{"build"},
			Invocation{Mode: ModeRun, Args: []string{"build"}}},
		{"unknown flags pass through in order", []string{"--dry", "build", "-f", "VAR=1"},
			Invocation{Mode: ModeRun, Args: []string{"--dry", "build", "-f", "VAR=1"}}},
		{"jet flags are taken out anywhere", []string{"build", "--plain", "--watch"},
			Invocation{Mode: ModeRun, Plain: true, Args: []string{"build", "--watch"}}},
		{"task flag without a task runs task", []string{"--dry"},
			Invocation{Mode: ModeRun, Args: []string{"--dry"}}},
		{"version", []string{"--version"},
			Invocation{Mode: ModeVersion}},
		{"version wins over a task", []string{"build", "--version"},
			Invocation{Mode: ModeVersion}},
		{"init", []string{"init"},
			Invocation{Mode: ModeInit, Args: []string{}}},
		{"add with a category", []string{"add", "k3d"},
			Invocation{Mode: ModeAdd, Args: []string{"k3d"}}},
		{"jet flags before a command", []string{"--plain", "add", "k3d"},
			Invocation{Mode: ModeAdd, Plain: true, Args: []string{"k3d"}}},
		{"init later is a task argument", []string{"build", "init"},
			Invocation{Mode: ModeRun, Args: []string{"build", "init"}}},
		{"flag value named init is not a command", []string{"--dir", "init"},
			Invocation{Mode: ModeRun, Args: []string{"--dir", "init"}}},
		{"leading -- runs a task named init", []string{"--", "init"},
			Invocation{Mode: ModeRun, Args: []string{"init"}}},
		{"leading -- after jet flags", []string{"--plain", "--", "add"},
			Invocation{Mode: ModeRun, Plain: true, Args: []string{"add"}}},
		{"-- after a task is task's CLI_ARGS", []string{"build", "--", "--plain", "x"},
			Invocation{Mode: ModeRun, Args: []string{"build", "--", "--plain", "x"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Parse(tt.args)
			if len(got.Args) == 0 && len(tt.want.Args) == 0 {
				got.Args, tt.want.Args = nil, nil
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse(%q)\n got %+v\nwant %+v", tt.args, got, tt.want)
			}
		})
	}
}
