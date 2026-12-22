package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/alecthomas/kong"
	"github.com/cedws/amnesia/pkg/amnesia"
	"github.com/cedws/amnesia/pkg/amnesia/interactive"
	"github.com/gofrs/flock"
)

type openCmd struct {
	File       string `help:"File to read sealed secret from." required:"true" short:"f"`
	SecretFile string `help:"File to write secret to and reseal later."  required:"true" short:"o"`
}

func (o *openCmd) Help() string {
	return `Open a sealed secret for editing, then reseal it.

This command unseals a secret to a temporary file, waits for you to edit it, then reseals the modified contents when you press Ctrl+C or the process is terminated. The sealed file is locked to prevent concurrent access. The secret file is deleted on exit, unless resealing fails.

Examples:
  amnesia open -f sealed.json -o secret.txt
  amnesia open -f ~/.secrets/master.json -o /tmp/master.txt`
}

func (o *openCmd) Run(ctx *kong.Context) error {
	if err := o.testSecretFileDeletable(); err != nil {
		return err
	}

	lock, err := o.lockSecret()
	if err != nil {
		return err
	}
	defer lock.Close()

	sealed, err := os.ReadFile(o.File)
	if err != nil {
		return err
	}

	key, err := interactive.DecryptKey(context.Background(), sealed)
	if err != nil {
		return err
	}

	secret, err := amnesia.UnsealWithKey(sealed, key)
	if err != nil {
		return err
	}

	// Registered before the secret file exists so a signal can't leave it behind
	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)

	if err := os.WriteFile(o.SecretFile, secret, 0600); err != nil {
		return err
	}

	fmt.Println("Awaiting ^C to reseal...")
	<-signalCh

	// Windows can't replace a file which is still open
	if runtime.GOOS == "windows" {
		if err := lock.Close(); err != nil {
			return err
		}
	}

	if err := o.reseal(sealed, key); err != nil {
		return fmt.Errorf("failed to reseal, your edits are unencrypted in %s: %w", o.SecretFile, err)
	}

	return os.Remove(o.SecretFile)
}

func (o *openCmd) testSecretFileDeletable() error {
	f, err := os.OpenFile(o.SecretFile, os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("cannot create secret file: %w", err)
	}
	f.Close()

	if err := os.Remove(o.SecretFile); err != nil {
		return fmt.Errorf("cannot delete secret file: %w", err)
	}

	return nil
}

func (o *openCmd) lockSecret() (io.Closer, error) {
	sealedLock := flock.New(o.File)
	locked, err := sealedLock.TryLock()
	if err != nil {
		return nil, err
	}
	if !locked {
		return nil, fmt.Errorf("file %s is locked by another process", o.File)
	}

	return sealedLock, nil
}

func (o *openCmd) reseal(sealed, key []byte) error {
	secret, err := os.ReadFile(o.SecretFile)
	if err != nil {
		return err
	}

	newSealed, err := amnesia.ResealWithKey(sealed, secret, key)
	if err != nil {
		return err
	}

	return writeFile(o.File, newSealed)
}
