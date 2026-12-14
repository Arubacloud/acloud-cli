package cmd

import (
	"errors"
	"testing"

	"github.com/spf13/cobra"
)

func newPasswordTestCmd(t *testing.T, args ...string) *cobra.Command {
	t.Helper()
	c := &cobra.Command{Use: "test"}
	c.Flags().String("password", "", "")
	if err := c.Flags().Parse(args); err != nil {
		t.Fatal(err)
	}
	return c
}

func stubTerminal(t *testing.T, terminal bool, inputs ...string) *int {
	t.Helper()
	origTerm, origRead := stdinIsTerminal, readSecretFunc
	t.Cleanup(func() { stdinIsTerminal, readSecretFunc = origTerm, origRead })
	calls := 0
	stdinIsTerminal = func() bool { return terminal }
	readSecretFunc = func(string) (string, error) {
		if calls >= len(inputs) {
			return "", errors.New("unexpected prompt")
		}
		calls++
		return inputs[calls-1], nil
	}
	return &calls
}

func TestPasswordFromFlagOrPrompt(t *testing.T) {
	t.Run("flag wins and no prompt", func(t *testing.T) {
		calls := stubTerminal(t, true)
		got, err := passwordFromFlagOrPrompt(newPasswordTestCmd(t, "--password", "s3cret"), "password", "Password")
		if err != nil || got != "s3cret" || *calls != 0 {
			t.Fatalf("got %q, %v, %d prompts", got, err, *calls)
		}
	})

	t.Run("non-interactive stdin leaves it to validation", func(t *testing.T) {
		calls := stubTerminal(t, false)
		got, err := passwordFromFlagOrPrompt(newPasswordTestCmd(t), "password", "Password")
		if err != nil || got != "" || *calls != 0 {
			t.Fatalf("got %q, %v, %d prompts", got, err, *calls)
		}
	})

	t.Run("terminal prompts twice", func(t *testing.T) {
		calls := stubTerminal(t, true, "typed", "typed")
		got, err := passwordFromFlagOrPrompt(newPasswordTestCmd(t), "password", "Password")
		if err != nil || got != "typed" || *calls != 2 {
			t.Fatalf("got %q, %v, %d prompts", got, err, *calls)
		}
	})

	t.Run("mismatch is an error", func(t *testing.T) {
		stubTerminal(t, true, "one", "two")
		_, err := passwordFromFlagOrPrompt(newPasswordTestCmd(t), "password", "Password")
		if !errors.Is(err, errPasswordMismatch) {
			t.Fatalf("err = %v, want errPasswordMismatch", err)
		}
	})

	t.Run("read error is returned", func(t *testing.T) {
		stubTerminal(t, true)
		if _, err := passwordFromFlagOrPrompt(newPasswordTestCmd(t), "password", "Password"); err == nil {
			t.Fatal("expected an error")
		}
	})
}
