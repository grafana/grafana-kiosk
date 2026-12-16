package browser

import (
	"context"

	"github.com/chromedp/chromedp"
)

// ChromeDP implements Browser by delegating to chromedp.
type ChromeDP struct{}

func (c *ChromeDP) Navigate(ctx context.Context, url string) error {
	return chromedp.Run(ctx, chromedp.Navigate(url))
}

func (c *ChromeDP) WaitVisible(ctx context.Context, sel string) error {
	return chromedp.Run(ctx, chromedp.WaitVisible(sel, chromedp.BySearch))
}

func (c *ChromeDP) WaitNotVisible(ctx context.Context, sel string) error {
	return chromedp.Run(ctx, chromedp.WaitNotVisible(sel, chromedp.BySearch))
}

// WaitForAnimations waits for finite page animations to finish.
func (c *ChromeDP) WaitForAnimations(ctx context.Context) error {
	return chromedp.Run(ctx, chromedp.Poll(`!document.getAnimations().some(animation =>
		(animation.playState === 'running' || animation.pending) &&
		animation.effect &&
		Number.isFinite(animation.effect.getComputedTiming().endTime)
	)`, nil))
}

func (c *ChromeDP) Click(ctx context.Context, sel string) error {
	return chromedp.Run(ctx, chromedp.Click(sel, chromedp.BySearch))
}

func (c *ChromeDP) SendKeys(ctx context.Context, sel string, value string) error {
	return chromedp.Run(ctx, chromedp.SendKeys(sel, value, chromedp.BySearch))
}
