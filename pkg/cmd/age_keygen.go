package cmd

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/alecthomas/kong"
	"github.com/cedws/amnesia/pkg/amnesia/ageplugin"
	"github.com/cedws/amnesia/pkg/amnesia/interactive"
)

type ageKeygenCmd struct {
	OutputFile string `help:"File to write the identity to." short:"o" name:"output"`
	NoTest     bool   `help:"Don't prompt for test questions." short:"t"`
}

func (s *ageKeygenCmd) Help() string {
	return `Generate an amnesia-compatible age identity (experimental)

This command generates an amnesia-sealed post-quantum (ML-KEM-768 + X25519) age identity which can be used with age when amnesia is installed as a plugin.

Examples:
  amnesia age-keygen
  amnesia age-keygen -o identity.txt`
}

func (s *ageKeygenCmd) interactiveOpts() []interactive.Option {
	var opts []interactive.Option

	if !s.NoTest {
		opts = append(opts, interactive.WithTestQuestions())
	}

	return opts
}

func (s *ageKeygenCmd) Run(ctx *kong.Context) error {
	// Checked before prompting so that answers aren't entered for nothing
	if s.OutputFile != "" {
		if _, err := os.Lstat(s.OutputFile); !errors.Is(err, fs.ErrNotExist) {
			if err != nil {
				return err
			}
			return fmt.Errorf("output file %s already exists", s.OutputFile)
		}
	}

	identity, err := ageplugin.GenerateIdentity(context.Background(), s.interactiveOpts()...)
	if err != nil {
		return err
	}

	contents := fmt.Sprintf("# created: %s\n# public key: %s\n%s\n",
		time.Now().Format(time.RFC3339), identity.Recipient(), identity.Identity())

	if s.OutputFile != "" {
		if err := createFile(s.OutputFile, []byte(contents)); err != nil {
			return err
		}

		fmt.Printf("Public key: %s\n", identity.Recipient())

		return nil
	}

	fmt.Print(contents)

	return nil
}
