package cli

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/jike-cli/jike"
)

type loginCmd struct{}

func newLoginCmd() kit.Command {
	l := &loginCmd{}
	return kit.Command{
		Use:   "login",
		Short: "Authenticate with Jike via QR code",
		Long: `Authenticate with Jike using the QR code login flow.

This command creates a login session and polls for confirmation. Open
the Jike mobile app and scan the QR code URL printed below.

The access token is stored in ~/.config/jike/token.json and used
automatically by all subsequent commands.

Alternatively, set JIKE_ACCESS_TOKEN to supply a token directly.`,
		Args:  kit.NoArgs,
		Flags: l.flags,
		Run:   l.run,
	}
}

func (l *loginCmd) flags(_ *kit.FlagSet) {}

func (l *loginCmd) run(ctx context.Context, _ []string) error {
	baseURL := jike.APIBaseURL
	ua := jike.DefaultUserAgent

	fmt.Println("Creating Jike login session...")
	uuid, err := jike.CreateSession(ctx, baseURL, ua)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}

	fmt.Printf("\nScan this URL with the Jike mobile app:\n\n")
	fmt.Printf("  jike://u/session/%s\n\n", uuid)
	fmt.Println("Waiting for confirmation (up to 2 minutes)...")

	// 2-minute timeout for scanning
	scanCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	td, err := jike.WaitForConfirmation(scanCtx, baseURL, ua, uuid)
	if err != nil {
		if scanCtx.Err() != nil {
			_, _ = fmt.Fprintln(os.Stderr, "Login timed out. Run `jike login` again.")
			return err
		}
		return fmt.Errorf("confirmation failed: %w", err)
	}

	if err := jike.SaveToken(td); err != nil {
		return fmt.Errorf("save token: %w", err)
	}

	fmt.Println("Logged in successfully. Token saved to ~/.config/jike/token.json")
	return nil
}
