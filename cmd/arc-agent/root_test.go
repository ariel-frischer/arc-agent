package main

import "testing"

func TestRootCommandIncludesWorkflowAndAgentCommands(t *testing.T) {
	tests := map[string]struct {
		args []string
	}{
		"agent doctor": {args: []string{"agent", "doctor"}},
		"agent run":    {args: []string{"agent", "run"}},
		"init":         {args: []string{"init"}},
		"new":          {args: []string{"new"}},
		"validate":     {args: []string{"validate"}},
		"render":       {args: []string{"render"}},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			cmd, _, err := rootCmd.Find(tt.args)
			if err != nil {
				t.Fatalf("finding command: %v", err)
			}
			if cmd == nil {
				t.Fatalf("expected command for %v", tt.args)
			}
		})
	}
}

func TestRootCommandExcludesDevOnlyBenchmarkByDefault(t *testing.T) {
	if devBuild {
		t.Skip("benchmark is expected in dev builds")
	}
	cmd, _, err := rootCmd.Find([]string{"benchmark"})
	if err == nil && cmd != rootCmd {
		t.Fatal("benchmark command should require a dev build tag")
	}
}

func TestRootCommandRegistersConfigFlag(t *testing.T) {
	if flag := rootCmd.PersistentFlags().Lookup("config"); flag == nil {
		t.Fatal("missing --config flag")
	}
}
