package auth

import (
	"context"
	"fmt"
	"time"

	"mindmeister-downloader/internal/config"

	"github.com/chromedp/chromedp"
)

type MindMeisterAuth struct {
	config *config.Config
	ctx    context.Context
}

func NewMindMeisterAuth(cfg *config.Config) *MindMeisterAuth {
	return &MindMeisterAuth{
		config: cfg,
	}
}

func (m *MindMeisterAuth) Login(ctx context.Context) error {
	if m.config.GoogleSignIn {
		return m.loginWithGoogle(ctx)
	}
	return m.loginWithPassword(ctx)
}

func (m *MindMeisterAuth) loginWithGoogle(ctx context.Context) error {
	// Navigate to login page and click Google sign-in
	err := chromedp.Run(ctx,
		chromedp.Navigate("https://www.mindmeister.com/login"),
		chromedp.WaitVisible(`a[href*="google"]`, chromedp.ByQuery),
		chromedp.Click(`a[href*="google"]`, chromedp.ByQuery),
		chromedp.Sleep(2*time.Second),
	)

	if err != nil {
		return fmt.Errorf("failed to click Google sign-in: %w", err)
	}

	// Handle Google OAuth flow
	err = chromedp.Run(ctx,
		chromedp.WaitVisible(`input[type="email"]`, chromedp.ByQuery),
		chromedp.SendKeys(`input[type="email"]`, m.config.MindMeisterEmail),
		chromedp.Click(`#identifierNext`, chromedp.ByID),
		chromedp.Sleep(2*time.Second),
	)

	if err != nil {
		return fmt.Errorf("Google email entry failed: %w", err)
	}

	// Note: Password entry for Google accounts with 2FA may require manual intervention
	// or additional handling for app passwords
	fmt.Println("Please complete the Google sign-in process manually if prompted for 2FA or additional verification")
	
	// Wait for successful login (look for MindMeister dashboard)
	err = chromedp.Run(ctx,
		chromedp.WaitVisible(`[data-testid="dashboard"]`, chromedp.ByQuery),
		chromedp.Sleep(3*time.Second),
	)

	if err != nil {
		return fmt.Errorf("Google sign-in completion failed: %w", err)
	}

	return nil
}

func (m *MindMeisterAuth) loginWithPassword(ctx context.Context) error {
	// Original password-based login
	err := chromedp.Run(ctx,
		chromedp.Navigate("https://www.mindmeister.com/login"),
		chromedp.WaitVisible(`input[name="email"]`, chromedp.ByQuery),
		chromedp.SendKeys(`input[name="email"]`, m.config.MindMeisterEmail),
		chromedp.SendKeys(`input[name="password"]`, m.config.MindMeisterPassword),
		chromedp.Click(`button[type="submit"]`, chromedp.ByQuery),
		chromedp.Sleep(3*time.Second),
	)

	if err != nil {
		return fmt.Errorf("password login failed: %w", err)
	}

	return nil
}
