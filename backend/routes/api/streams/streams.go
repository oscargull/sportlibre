package streams

import (
	"backend/extract"
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/gin-gonic/gin"

	cu "github.com/Davincible/chromedp-undetected"
)

type resolveRequest struct {
	URL string `json:"url"`
}

type resolveResponse struct {
	URL string `json:"url"`
}

const (
	chromeExecPath = "/usr/bin/ungoogled-chromium"
	resolveTimeout = 45 * time.Second
)

func Routes(api *gin.RouterGroup) {
	api.POST("/resolve/", func(c *gin.Context) {
		var request resolveRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, extract.FormatMessage("invalid request body", false))
			return
		}

		parsedURL, err := url.Parse(request.URL)
		if err != nil || parsedURL.Scheme != "https" || parsedURL.Host == "" {
			c.JSON(http.StatusBadRequest, extract.FormatMessage("a valid https URL is required", false))
			return
		}

		streamURL, err := resolve(c.Request.Context(), parsedURL.String())
		if err != nil {
			log.Printf("resolve failed: url=%s error=%v", parsedURL, err)
			c.JSON(http.StatusBadGateway, extract.FormatMessage(err.Error(), false))
			return
		}
		c.JSON(http.StatusOK, extract.FormatMessage(resolveResponse{URL: streamURL}, true))
	})
}

// attaches network listening to every page/iframe that appears during a session
type targetTracker struct {
	rootCtx context.Context
	onEvent func(event interface{})

	mu      sync.Mutex
	cancels []context.CancelFunc
}

func newTargetTracker(rootCtx context.Context, onEvent func(interface{})) *targetTracker {
	return &targetTracker{rootCtx: rootCtx, onEvent: onEvent}
}

func (t *targetTracker) attach(id target.ID) {
	targetCtx, cancel := chromedp.NewContext(t.rootCtx, chromedp.WithTargetID(id))

	t.mu.Lock()
	t.cancels = append(t.cancels, cancel)
	t.mu.Unlock()

	chromedp.ListenTarget(targetCtx, t.onEvent)
	_ = chromedp.Run(targetCtx, network.Enable())
}

func (t *targetTracker) close() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, cancel := range t.cancels {
		cancel()
	}
}

// loads playerPageURL in a headless browser and returns the first HLS (.m3u8) URL observed on the network, including from any cross-origin iframes the player embeds.
func resolve(parentCtx context.Context, playerPageURL string) (string, error) {
	browserCtx, cancelBrowser, err := cu.New(cu.NewConfig(
		cu.WithHeadless(),
		cu.WithTimeout(resolveTimeout),
		cu.WithChromeFlags(chromedp.ExecPath(chromeExecPath)),
	))
	if err != nil {
		return "", fmt.Errorf("start undetected chrome: %w", err)
	}
	defer cancelBrowser()

	ctx, cancel := context.WithTimeout(browserCtx, resolveTimeout)
	defer cancel()

	streamFound := make(chan string, 1)
	report := func(streamURL string) {
		if !strings.Contains(streamURL, ".m3u8") {
			return
		}
		select {
		case streamFound <- streamURL:
		default:
		}
	}

	onNetworkEvent := func(event interface{}) {
		switch e := event.(type) {
		case *network.EventRequestWillBeSent:
			report(e.Request.URL)
		case *network.EventResponseReceived:
			report(e.Response.URL)
		}
	}

	chromedp.ListenTarget(ctx, onNetworkEvent)

	// attach to every new page/iframe target as soon as it appears.
	tracker := newTargetTracker(ctx, onNetworkEvent)
	defer tracker.close()

	var attachedOnce sync.Map
	chromedp.ListenBrowser(ctx, func(event interface{}) {
		e, ok := event.(*target.EventTargetCreated)
		if !ok {
			return
		}
		info := e.TargetInfo
		if info.Type != "page" && info.Type != "iframe" {
			return
		}
		if _, already := attachedOnce.LoadOrStore(info.TargetID, struct{}{}); already {
			return
		}
		go tracker.attach(info.TargetID)
	})

	navigationDone := make(chan error, 1)
	go func() {
		navigationDone <- chromedp.Run(ctx, network.Enable(), chromedp.Navigate(playerPageURL))
	}()

	for {
		select {
		case streamURL := <-streamFound:
			return streamURL, nil

		case err := <-navigationDone:
			if err != nil {
				return "", fmt.Errorf("load player page: %w", err)
			}
			navigationDone = nil // already consumed; don't select on it again

		case <-ctx.Done():
			return "", fmt.Errorf("find HLS stream: %w", ctx.Err())
		}
	}
}
