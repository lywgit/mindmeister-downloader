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
	// Navigate to login page
	err := chromedp.Run(ctx,
		chromedp.Navigate("https://www.mindmeister.com/login"),
		chromedp.WaitVisible(`input[name="email"]`, chromedp.ByQuery),
		chromedp.SendKeys(`input[name="email"]`, m.config.MindMeisterEmail),
		chromedp.SendKeys(`input[name="password"]`, m.config.MindMeisterPassword),
		chromedp.Click(`button[type="submit"]`, chromedp.ByQuery),
		chromedp.Sleep(3*time.Second),
	)

	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	return nil
}
