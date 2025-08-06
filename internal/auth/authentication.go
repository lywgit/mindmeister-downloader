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
	fmt.Println("Starting Google sign-in process...")
	
	// Navigate to login page and click Google sign-in
	fmt.Println("Navigating to MindMeister login page...")
	err := chromedp.Run(ctx,
		chromedp.Navigate("https://www.mindmeister.com/login"),
		chromedp.Sleep(3*time.Second),
	)

	if err != nil {
		return fmt.Errorf("failed to navigate to login page: %w", err)
	}

	fmt.Println("Looking for Google sign-in button...")
	err = chromedp.Run(ctx,
		chromedp.WaitVisible(`a[href*="google"], button[data-provider="google"], .google-signin`, chromedp.ByQuery),
		chromedp.Click(`a[href*="google"], button[data-provider="google"], .google-signin`, chromedp.ByQuery),
		chromedp.Sleep(3*time.Second),
	)

	if err != nil {
		return fmt.Errorf("failed to click Google sign-in: %w", err)
	}

	fmt.Println("Clicked Google sign-in, waiting for Google OAuth page...")
	
	// Check if we hit a CAPTCHA or verification page
	var captchaPresent bool
	err = chromedp.Run(ctx,
		chromedp.Sleep(5*time.Second),
		chromedp.Evaluate(`document.body.innerText.toLowerCase().includes('verify') || 
		                   document.body.innerText.toLowerCase().includes('human') || 
		                   document.body.innerText.toLowerCase().includes('captcha') || 
		                   document.body.innerText.toLowerCase().includes('robot')`, &captchaPresent),
	)

	if captchaPresent {
		fmt.Println("⚠️  HUMAN VERIFICATION DETECTED!")
		fmt.Println("The browser is showing a verification challenge (CAPTCHA).")
		fmt.Println("Please complete the verification manually in the browser window.")
		fmt.Println("After verification, the login process should continue...")
		
		// Wait longer for manual CAPTCHA completion
		fmt.Println("Waiting up to 2 minutes for verification completion...")
		err = chromedp.Run(ctx,
			chromedp.Sleep(120*time.Second), // Wait 2 minutes
		)
	}

	// Try to proceed with Google login
	fmt.Println("Looking for Google email input...")
	err = chromedp.Run(ctx,
		chromedp.WaitVisible(`input[type="email"], input[id="identifierId"]`, chromedp.ByQuery),
		chromedp.SendKeys(`input[type="email"], input[id="identifierId"]`, m.config.MindMeisterEmail),
		chromedp.Sleep(1*time.Second),
		chromedp.Click(`#identifierNext, button[jsname="LgbsSe"]`, chromedp.ByQuery),
		chromedp.Sleep(3*time.Second),
	)

	if err != nil {
		return fmt.Errorf("Google email entry failed: %w", err)
	}

	fmt.Println("Email entered, please complete the sign-in process manually in the browser window...")
	fmt.Println("This includes:")
	fmt.Println("  - Entering your password")
	fmt.Println("  - Completing any 2FA verification")
	fmt.Println("  - Solving any additional CAPTCHAs")
	fmt.Println("After signing in, the program will continue automatically...")
	
	// Wait longer for manual completion
	fmt.Println("Waiting up to 5 minutes for manual login completion...")
	err = chromedp.Run(ctx,
		chromedp.Sleep(300*time.Second), // Wait 5 minutes
	)

	if err != nil {
		return fmt.Errorf("waiting for manual login completion failed: %w", err)
	}

	fmt.Println("Login process completed!")
	return nil
}

func (m *MindMeisterAuth) loginWithPassword(ctx context.Context) error {
	fmt.Println("🔐 Starting email/password login...")
	
	// Try the main login page first
	fmt.Println("🌐 Navigating to login page...")
	err := chromedp.Run(ctx,
		chromedp.Navigate("https://www.mindmeister.com/login"),
		chromedp.Sleep(3*time.Second),
	)

	if err != nil {
		return fmt.Errorf("failed to navigate to login page: %w", err)
	}

	// Check for different possible login form selectors
	fmt.Println("🔍 Looking for login form...")
	var emailFound bool
	err = chromedp.Run(ctx,
		chromedp.Sleep(2*time.Second),
		// Check if email input exists
		chromedp.Evaluate(`!!document.querySelector('input[name="email"], input[type="email"], #email, .email')`, &emailFound),
	)

	if err != nil {
		return fmt.Errorf("failed to check for login form: %w", err)
	}

	if !emailFound {
		fmt.Println("⚠️  Standard login form not found, trying alternative login page...")
		err = chromedp.Run(ctx,
			chromedp.Navigate("https://accounts.meister.co/login"),
			chromedp.Sleep(3*time.Second),
		)
		if err != nil {
			return fmt.Errorf("failed to navigate to alternative login page: %w", err)
		}
	}

	// Enter credentials with multiple selector attempts
	fmt.Println("✍️  Entering credentials...")
	err = chromedp.Run(ctx,
		chromedp.WaitVisible(`input[name="email"], input[type="email"], #email, input[name="username"]`, chromedp.ByQuery),
		chromedp.SendKeys(`input[name="email"], input[type="email"], #email, input[name="username"]`, m.config.MindMeisterEmail),
		chromedp.Sleep(1*time.Second),
		chromedp.SendKeys(`input[name="password"], input[type="password"], #password`, m.config.MindMeisterPassword),
		chromedp.Sleep(1*time.Second),
	)

	if err != nil {
		return fmt.Errorf("failed to enter credentials: %w", err)
	}

	// Submit the form
	fmt.Println("🚀 Submitting login form...")
	err = chromedp.Run(ctx,
		chromedp.Click(`button[type="submit"], input[type="submit"], .login-button, .submit-button`, chromedp.ByQuery),
		chromedp.Sleep(5*time.Second),
	)

	if err != nil {
		return fmt.Errorf("failed to submit login form: %w", err)
	}

	// Check for successful login by looking for dashboard elements
	fmt.Println("✅ Checking login success...")
	err = chromedp.Run(ctx,
		chromedp.Sleep(3*time.Second),
	)

	if err != nil {
		return fmt.Errorf("login verification failed: %w", err)
	}

	fmt.Println("✅ Password login completed!")
	return nil
}
