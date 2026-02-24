package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

// BenchmarkCommandParse benchmarks command flag parsing.
// This measures the overhead of parsing flags for a simple command.
func BenchmarkCommandParse(b *testing.B) {
	// Create a simple test command
	testCmd := &cobra.Command{
		Use:   "test",
		Short: "Test command",
		Run:   func(cmd *cobra.Command, args []string) {},
	}
	testCmd.Flags().Bool("quiet", false, "Suppress output")
	testCmd.Flags().String("config", "", "Config path")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Reset args for each iteration
		testCmd.SetArgs([]string{"--quiet", "--config=/test"})
		if err := testCmd.Execute(); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkCommandHelp benchmarks help flag parsing.
func BenchmarkCommandHelp(b *testing.B) {
	testCmd := &cobra.Command{
		Use:   "test",
		Short: "Test command",
		Run:   func(cmd *cobra.Command, args []string) {},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		testCmd.SetArgs([]string{"--help"})
		if err := testCmd.Execute(); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkVersionCommand benchmarks version flag parsing.
func BenchmarkVersionCommand(b *testing.B) {
	testCmd := &cobra.Command{
		Use:     "test",
		Short:   "Test command",
		Version: "1.0.0",
		Run:     func(cmd *cobra.Command, args []string) {},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		testCmd.SetArgs([]string{"--version"})
		if err := testCmd.Execute(); err != nil {
			b.Fatal(err)
		}
	}
}
