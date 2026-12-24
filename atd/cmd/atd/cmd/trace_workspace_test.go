package cmd

import "testing"

// TestTraceCmd_HasWorkspaceFlag pins that traceCmd registers a --workspace
// bool flag, as the other commands that read a workspace do.
func TestTraceCmd_HasWorkspaceFlag(t *testing.T) {
	flag := traceCmd.Flags().Lookup("workspace")
	if flag == nil {
		t.Fatal("expected traceCmd to register a --workspace bool flag, got none")
	}
	if flag.Value.Type() != "bool" {
		t.Errorf("expected --workspace flag to be a bool flag, got type %q", flag.Value.Type())
	}
}
