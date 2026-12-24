package main

import (
	"strings"
	"testing"
)

func TestUpdateTaskXML(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
		notIn []string
	}{
		{
			name: "replaces default Windows settings",
			input: `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>true</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>true</StopIfGoingOnBatteries>
    <Enabled>true</Enabled>
    <Hidden>false</Hidden>
    <ExecutionTimeLimit>PT72H</ExecutionTimeLimit>
    <Priority>7</Priority>
  </Settings>
</Task>`,
			want: []string{
				"<Hidden>true</Hidden>",
				"<ExecutionTimeLimit>PT0S</ExecutionTimeLimit>",
				"<DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>",
				"<StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>",
				"<MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>",
				"<Priority>7</Priority>",
			},
			notIn: []string{
				"<Hidden>false</Hidden>",
				"<ExecutionTimeLimit>PT72H</ExecutionTimeLimit>",
				"<DisallowStartIfOnBatteries>true</DisallowStartIfOnBatteries>",
				"<StopIfGoingOnBatteries>true</StopIfGoingOnBatteries>",
			},
		},
		{
			name: "replaces P3D execution time limit",
			input: `<Task>
  <Settings>
    <ExecutionTimeLimit>P3D</ExecutionTimeLimit>
  </Settings>
</Task>`,
			want: []string{
				"<Hidden>true</Hidden>",
				"<ExecutionTimeLimit>PT0S</ExecutionTimeLimit>",
				"<DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>",
				"<StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>",
			},
			notIn: []string{
				"<ExecutionTimeLimit>P3D</ExecutionTimeLimit>",
			},
		},
		{
			name: "inserts missing settings inside Settings element",
			input: `<Task>
<Settings>
  <Enabled>true</Enabled>
</Settings>
</Task>`,
			want: []string{
				"<Hidden>true</Hidden>",
				"<ExecutionTimeLimit>PT0S</ExecutionTimeLimit>",
				"<DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>",
				"<StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>",
				"<Enabled>true</Enabled>",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := updateTaskXML(tt.input)
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("expected output to contain %q, got:\n%s", w, got)
				}
			}
			for _, n := range tt.notIn {
				if strings.Contains(got, n) {
					t.Errorf("expected output NOT to contain %q, got:\n%s", n, got)
				}
			}
			// Idempotency check
			if got2 := updateTaskXML(got); got2 != got {
				t.Errorf("updateTaskXML is not idempotent:\nfirst:\n%s\nsecond:\n%s", got, got2)
			}
		})
	}
}
