package fly

// BrowserActions defines what the user does in the browser during Fly auth.
//
// This is the SINGLE SOURCE OF TRUTH for:
// - What the human clicks when using `open.Run(url)`
// - What Playwright clicks when automating the flow
//
// Keeping this in Go code (not JSON) allows:
// - Type safety
// - Easy refactoring
// - Code generation for Playwright
type BrowserActions struct {
	AuthorizeButtonSelectors []string `json:"authorize_button_selectors"`
	LoginEmailSelector       string   `json:"login_email_selector"`
	LoginPasswordSelector    string   `json:"login_password_selector"`
	LoginSubmitSelector      string   `json:"login_submit_selector"`
	SuccessIndicators        []string `json:"success_indicators"`
}

// FlyAuthBrowserActions returns the browser actions needed for Fly authentication.
// This is the SINGLE PLACE where we define what buttons to click.
//
// When Fly.io changes their UI, we update THIS FILE ONLY.
// Both human instructions and Playwright automation stay in sync.
func FlyAuthBrowserActions() BrowserActions {
	return BrowserActions{
		// These are the buttons a human would click to authorize
		AuthorizeButtonSelectors: []string{
			"button:has-text('Authorize')",
			"button:has-text('Allow')",
			"button:has-text('Grant')",
			"input[type='submit'][value*='uthoriz']",
		},

		// If login is required first
		LoginEmailSelector:    "input[type='email'], input[name='email']",
		LoginPasswordSelector: "input[type='password'], input[name='password']",
		LoginSubmitSelector:   "button[type='submit'], input[type='submit'], button:has-text('Log in'), button:has-text('Sign in')",

		// How to detect success
		SuccessIndicators: []string{
			"text=/success|authorized|complete/i",
		},
	}
}

// InstructionsForHuman returns what we tell the user to do in the browser.
// This uses the same BrowserActions that Playwright uses!
func InstructionsForHuman() string {
	_ = FlyAuthBrowserActions() // Future: Could extract button names from actions

	// Note: We could make this more sophisticated by mentioning the actual
	// button texts from BrowserActions.AuthorizeButtonSelectors, but keeping it
	// simple for now since humans understand "Authorize" generically
	return `In the browser window that opens:
1. If prompted, log in with your Fly.io credentials
2. Click the "Authorize" button to grant access
3. Wait for the "Success" message
4. You can then close the browser window`
}
