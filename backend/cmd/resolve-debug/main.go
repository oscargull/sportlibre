// resolve-debug replays the /api/resolve flow against a player page and
// prints a live timeline of every network event, so you can see exactly
// where resolution hangs (redirect chains, popup ad scripts, blocked
// requests, a load event that never fires...).
//
// Usage:
//
//	go run ./cmd/resolve-debug https://futbolandres.icu/espn4
//	go run ./cmd/resolve-debug -timeout 20s -visible -ua 'Mozilla/5.0 ...' <url>
//
// Exit code 0: an .m3u8 request was captured. Exit code 1: timeout, with the
// still-pending requests (the likely hang point) and a screenshot of the tab.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

const chromeExecPath = "/usr/bin/ungoogled-chromium"

type pendingRequest struct {
	url string
	at  time.Time
}

func main() {
	timeout := flag.Duration("timeout", 45*time.Second, "per-page timeout")
	visible := flag.Bool("visible", false, "run with a visible browser window instead of headless")
	ua := flag.String("ua", "", "override the browser user agent (chromedp's default announces HeadlessChrome)")
	shotPath := flag.String("shot", "/tmp/sportlibre-debug.png", "screenshot path written shortly before timeout")
	flag.Parse()

	if flag.NArg() != 1 || *timeout < 5*time.Second {
		fmt.Fprintln(os.Stderr, "usage: resolve-debug [-timeout 45s] [-visible] [-ua '...'] [-shot path] <player-page-url>")
		os.Exit(2)
	}
	playerURL := flag.Arg(0)

	profileDir, err := os.MkdirTemp("", "sportlibre-debug-*")
	if err != nil {
		fatal("create profile: %v", err)
	}
	defer os.RemoveAll(profileDir)

	allocatorOptions := append([]chromedp.ExecAllocatorOption{}, chromedp.DefaultExecAllocatorOptions[:]...)
	allocatorOptions = append(allocatorOptions,
		chromedp.ExecPath(chromeExecPath),
		chromedp.NoSandbox,
		chromedp.UserDataDir(profileDir),
	)
	if *visible {
		allocatorOptions = append(allocatorOptions, chromedp.Flag("headless", false))
	}
	if *ua != "" {
		allocatorOptions = append(allocatorOptions, chromedp.Flag("user-agent", *ua))
	}

	allocatorContext, cancelAllocator := chromedp.NewExecAllocator(context.Background(), allocatorOptions...)
	defer cancelAllocator()
	browserContext, cancelBrowser := chromedp.NewContext(allocatorContext)
	defer cancelBrowser()

	ctx, cancelTimeout := context.WithTimeout(browserContext, *timeout)
	defer cancelTimeout()

	start := time.Now()
	var mutex sync.Mutex
	pending := make(map[network.RequestID]pendingRequest)
	loadFired := false
	m3u8Found := make(chan string, 1)

	logf := func(format string, args ...any) {
		fmt.Printf("[%6dms] %s\n", time.Since(start).Milliseconds(), fmt.Sprintf(format, args...))
	}

	chromedp.ListenTarget(ctx, func(event any) {
		switch e := event.(type) {
		case *network.EventRequestWillBeSent:
			mutex.Lock()
			pending[e.RequestID] = pendingRequest{url: e.Request.URL, at: time.Now()}
			mutex.Unlock()
			if e.RedirectResponse != nil {
				logf("REDIRECT  %d %s", e.RedirectResponse.Status, e.RedirectResponse.URL)
				logf("          -> %s", e.Request.URL)
			} else {
				logf("REQUEST   %s %s", e.Request.Method, e.Request.URL)
			}
			if strings.Contains(e.Request.URL, ".m3u8") {
				select {
				case m3u8Found <- e.Request.URL:
				default:
				}
			}
		case *network.EventResponseReceived:
			mutex.Lock()
			delete(pending, e.RequestID)
			mutex.Unlock()
			logf("RESPONSE  %d %s", e.Response.Status, e.Response.URL)
		case *network.EventLoadingFailed:
			mutex.Lock()
			req := pending[e.RequestID]
			delete(pending, e.RequestID)
			mutex.Unlock()
			logf("FAILED    %s %s (%s)", e.ErrorText, e.Type, req.url)
		case *page.EventLoadEventFired:
			mutex.Lock()
			loadFired = true
			mutex.Unlock()
			logf("EVENT     page load event fired")
		case *page.EventFrameNavigated:
			if e.Frame.ParentID == "" && e.Frame.URL != "" && e.Frame.URL != "about:blank" {
				logf("EVENT     top frame navigated to %s", e.Frame.URL)
			}
		}
	})

	logf("booting chromium (profile %s)", profileDir)
	if err := chromedp.Run(ctx); err != nil {
		fatal("boot chromium: %v", err)
	}
	logf("chromium booted")
	logf("NAVIGATE  %s", playerURL)

	done := make(chan struct{})
	defer close(done)
	go func() {
		// Screenshot the tab while the context is still alive, so a timeout
		// still leaves evidence of what the page looked like.
		select {
		case <-time.After(*timeout - 3*time.Second):
		case <-done:
			return
		}
		var screenshot []byte
		if err := chromedp.Run(ctx, chromedp.CaptureScreenshot(&screenshot)); err == nil {
			if err := os.WriteFile(*shotPath, screenshot, 0o644); err == nil {
				logf("SHOT      saved %s", *shotPath)
			}
		}
	}()

	navigateError := make(chan error, 1)
	go func() {
		navigateError <- chromedp.Run(ctx, chromedp.Navigate(playerURL))
	}()

	exitCode := 1
	select {
	case url := <-m3u8Found:
		logf("M3U8      captured %s", url)
		fmt.Println("RESULT: m3u8 found")
		exitCode = 0
	case err := <-navigateError:
		logf("NAVIGATE  returned (err=%v) — page fully loaded", err)
		select {
		case url := <-m3u8Found:
			logf("M3U8      captured %s", url)
			fmt.Println("RESULT: m3u8 found")
			exitCode = 0
		case <-ctx.Done():
			fmt.Println("RESULT: page loaded but no .m3u8 request was ever made")
		}
	case <-ctx.Done():
		fmt.Printf("RESULT: timeout after %s with no .m3u8 request\n", *timeout)
	}

	mutex.Lock()
	if loadFired {
		logf("STATE     page load event fired")
	} else {
		logf("STATE     page load event NEVER fired")
	}
	if len(pending) > 0 {
		logf("STATE     requests still pending (no response) — likely hang point:")
		for _, req := range pending {
			logf("          %s (waiting %s)", req.url, time.Since(req.at).Round(time.Millisecond))
		}
	}
	mutex.Unlock()

	os.Exit(exitCode)
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "resolve-debug: "+format+"\n", args...)
	os.Exit(1)
}
