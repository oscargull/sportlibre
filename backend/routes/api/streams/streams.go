package streams

import (
	"backend/extract"
	"context"
	"fmt"
	"io"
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

// a stream URL together with the request context the player used for it
type streamHit struct {
	url       string
	referer   string
	userAgent string
}

const (
	chromeExecPath = "/usr/bin/ungoogled-chromium"
	resolveTimeout = 45 * time.Second
	proxyUserAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/156.0.0.0 Safari/537.36"
)

var proxyClient = &http.Client{Timeout: 60 * time.Second}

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

		// polocruz17 serves stale channel data; the same paths live on polocruz18.
		if parsedURL.Host == "polocruz17.pages.dev" {
			parsedURL.Host = "polocruz18.pages.dev"
		}

		hit, err := resolve(c.Request.Context(), parsedURL.String())
		if err != nil {
			log.Printf("resolve failed: url=%s error=%v", parsedURL, err)
			c.JSON(http.StatusBadGateway, extract.FormatMessage(err.Error(), false))
			return
		}

		streamURL := hit.url
		if hit.referer != "" || hit.userAgent != "" {
			// some CDNs hotlink-protect segments by referer and/or bind the
			// stream token to the resolving browser's user agent; the client
			// browser can set neither for cross-origin hls.js requests, so
			// serve through the proxy replaying the captured context
			streamURL = proxyURL(c, hit.url, hit.referer, hit.userAgent)
		}
		c.JSON(http.StatusOK, extract.FormatMessage(resolveResponse{URL: streamURL}, true))
	})

	api.GET("/proxy/", proxyHandler)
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
func resolve(parentCtx context.Context, playerPageURL string) (streamHit, error) {
	browserCtx, cancelBrowser, err := cu.New(cu.NewConfig(
		cu.WithHeadless(),
		cu.WithTimeout(resolveTimeout),
		cu.WithChromeFlags(chromedp.ExecPath(chromeExecPath)),
	))
	if err != nil {
		return streamHit{}, fmt.Errorf("start undetected chrome: %w", err)
	}
	defer cancelBrowser()

	ctx, cancel := context.WithTimeout(browserCtx, resolveTimeout)
	defer cancel()

	streamFound := make(chan streamHit, 1)
	report := func(streamURL, referer, userAgent string) {
		if !strings.Contains(streamURL, ".m3u8") {
			return
		}
		select {
		case streamFound <- streamHit{url: streamURL, referer: referer, userAgent: userAgent}:
		default:
		}
	}

	onNetworkEvent := func(event interface{}) {
		switch e := event.(type) {
		case *network.EventRequestWillBeSent:
			report(e.Request.URL, headerValue(e.Request.Headers, "Referer"), headerValue(e.Request.Headers, "User-Agent"))
		case *network.EventResponseReceived:
			report(e.Response.URL, "", "")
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
		case hit := <-streamFound:
			return hit, nil

		case err := <-navigationDone:
			if err != nil {
				return streamHit{}, fmt.Errorf("load player page: %w", err)
			}
			navigationDone = nil // already consumed; don't select on it again

		case <-ctx.Done():
			return streamHit{}, fmt.Errorf("find HLS stream: %w", ctx.Err())
		}
	}
}

func headerValue(headers network.Headers, name string) string {
	for k, v := range headers {
		if strings.EqualFold(k, name) {
			if s, ok := v.(string); ok {
				return s
			}
		}
	}
	return ""
}

// absolute URL of this backend's proxy endpoint carrying target and referer
func proxyURL(c *gin.Context, target, referer, userAgent string) string {
	q := url.Values{}
	q.Set("u", target)
	if referer != "" {
		q.Set("r", referer)
	}
	if userAgent != "" {
		q.Set("a", userAgent)
	}
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + c.Request.Host + "/api/proxy/?" + q.Encode()
}

// fetches an upstream HLS resource with the player iframe's referer and user
// agent and streams it to the client; playlist entries are rewritten to route
// through this proxy
func proxyHandler(c *gin.Context) {
	targetURL := c.Query("u")
	referer := c.Query("r")
	userAgent := c.Query("a")
	if userAgent == "" {
		userAgent = proxyUserAgent // fallback for proxy links produced before UA capture
	}
	if len(userAgent) > 512 {
		c.JSON(http.StatusBadRequest, extract.FormatMessage("an invalid a parameter is required", false))
		return
	}

	target, err := url.Parse(targetURL)
	if err != nil || target.Scheme != "https" || target.Host == "" {
		c.JSON(http.StatusBadRequest, extract.FormatMessage("a valid https u parameter is required", false))
		return
	}
	var origin string
	if referer != "" {
		ref, err := url.Parse(referer)
		if err != nil || ref.Scheme != "https" || ref.Host == "" {
			c.JSON(http.StatusBadRequest, extract.FormatMessage("a valid https r parameter is required", false))
			return
		}
		origin = ref.Scheme + "://" + ref.Host
	}

	req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, targetURL, nil)
	if err != nil {
		c.JSON(http.StatusBadGateway, extract.FormatMessage(err.Error(), false))
		return
	}
	req.Header.Set("User-Agent", userAgent)
	if referer != "" {
		req.Header.Set("Referer", referer)
		req.Header.Set("Origin", origin)
	}
	if rng := c.Request.Header.Get("Range"); rng != "" {
		req.Header.Set("Range", rng)
	}

	resp, err := proxyClient.Do(req)
	if err != nil {
		log.Printf("proxy failed: url=%s error=%v", targetURL, err)
		c.JSON(http.StatusBadGateway, extract.FormatMessage("fetch upstream: "+err.Error(), false))
		return
	}
	defer resp.Body.Close()

	isPlaylist := strings.Contains(resp.Header.Get("Content-Type"), "mpegurl") || strings.Contains(targetURL, ".m3u8")
	if isPlaylist && resp.StatusCode/100 == 2 {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			c.JSON(http.StatusBadGateway, extract.FormatMessage("read playlist: "+err.Error(), false))
			return
		}
		base := target
		if resp.Request != nil && resp.Request.URL != nil {
			base = resp.Request.URL // final URL after redirects
		}
		var out strings.Builder
		for _, line := range strings.Split(string(body), "\n") {
			line = strings.TrimRight(line, "\r")
			switch {
			case line == "" || strings.HasPrefix(line, "#"):
				out.WriteString(line)
			default:
				if abs, err := base.Parse(line); err == nil {
					line = proxyURL(c, abs.String(), referer, userAgent)
				}
				out.WriteString(line)
			}
			out.WriteString("\n")
		}
		c.Data(http.StatusOK, "application/vnd.apple.mpegurl", []byte(out.String()))
		return
	}

	// media segment or error: pass the response through untouched
	c.Status(resp.StatusCode)
	for _, h := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges"} {
		if v := resp.Header.Get(h); v != "" {
			c.Header(h, v)
		}
	}
	c.Header("Cache-Control", "no-cache")
	if _, err := io.Copy(c.Writer, resp.Body); err != nil {
		log.Printf("proxy copy failed: url=%s error=%v", targetURL, err)
	}
}
