package rojadirecta

import (
	"backend/extract/structs"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html/charset"
)

const userAgent = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

var agendaURLs = []string{
	"http://www.rojadirecta.eu/",
	"http://www.rojadirecta.me/",
	"http://www.rojadirecta.to/",
}

// fetch rojadirecta  page

func getDoc() (*goquery.Document, error) {
	client := &http.Client{
		Timeout: 15 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("rojadirecta: stopped after %d redirects", len(via))
			}
			return nil
		},
	}

	var lastError error
	var lastStatus int
	for _, agendaURL := range agendaURLs {
		doc, status, err := fetchDoc(client, agendaURL)
		if err == nil {
			return doc, nil
		}

		lastError = err
		lastStatus = status
		log.Printf("rojadirecta mirror failed: url=%s status=%d error=%v", agendaURL, status, err)
	}

	return nil, fmt.Errorf("rojadirecta: all mirrors failed (last status %d): %w", lastStatus, lastError)
}

func fetchDoc(client *http.Client, agendaURL string) (*goquery.Document, int, error) {
	req, err := http.NewRequest(http.MethodGet, agendaURL, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept-Language", "en")

	res, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, res.Body)
		return nil, res.StatusCode, fmt.Errorf("unexpected status %d", res.StatusCode)
	}

	// the page is latin-1, without this "Alavés" arrives broken
	body, err := charset.NewReader(res.Body, res.Header.Get("Content-Type"))
	if err != nil {
		return nil, res.StatusCode, err
	}
	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return nil, res.StatusCode, err
	}
	return doc, res.StatusCode, nil
}

// get events shown for the current day.
func GetEvents() ([]structs.SportsEvent, error) {
	doc, err := getDoc()
	if err != nil {
		return nil, err
	}
	return parseEvents(doc)
}

// produces a []SportsEvent.
// each event is a <span class="N" itemtype="http://schema.org/SportsEvent"> inside #agendadiv span.list.
func parseEvents(doc *goquery.Document) ([]structs.SportsEvent, error) {
	events := []structs.SportsEvent{} // not nil: the frontend expects [] in the JSON, not null

	doc.Find("#agendadiv span.list > span[itemtype=\"http://schema.org/SportsEvent\"]").Each(func(i int, s *goquery.Selection) {
		ev := structs.SportsEvent{
			StartISO:    s.Find("meta[itemprop=startDate]").AttrOr("content", ""),
			Sport:       strings.TrimSpace(s.Find(".menutitle .en").Text()),
			Competition: stripCompetition(s),
			Title:       strings.TrimSpace(s.Find("[itemprop=name]").Text()),
			Streams:     parseStreams(s),
		}
		if ev.Sport == "" {
			return // skip badly formatted entries
		}
		events = append(events, ev)
	})

	return events, nil
}

// strip competition name
// layout: "<span class=en>Football</span> (UEFA Champions League): <b>title</b> ..."
func stripCompetition(s *goquery.Selection) string {
	div := s.Find(".menutitle").Clone()
	div.Find(".es, .t").Remove()
	text := strings.TrimSpace(div.Text())
	if i := strings.Index(text, ":"); i >= 0 {
		text = text[:i]
	}
	sport := strings.TrimSpace(s.Find(".menutitle .en").Text())
	text = strings.TrimPrefix(text, sport)
	return strings.TrimSpace(strings.Trim(text, "() "))
}

func parseStreams(s *goquery.Selection) []structs.Stream {
	var streams []structs.Stream

	s.Find("table.taboastreams tr").Each(func(_ int, row *goquery.Selection) {
		cells := row.Find("td")
		url, exists := row.Find("td:last-child a").Attr("href")
		if cells.Length() != 6 || !exists || strings.TrimSpace(url) == "" {
			return
		}

		streams = append(streams, structs.Stream{
			P2P:  strings.EqualFold(strings.TrimSpace(cells.Eq(0).Text()), "yes"),
			Name: strings.TrimSpace(cells.Eq(1).Text()),
			Lang: strings.TrimSpace(cells.Eq(2).Text()),
			Type: strings.TrimSpace(cells.Eq(3).Text()),
			Kbps: strings.TrimSpace(cells.Eq(4).Text()),
			URL:  strings.TrimSpace(url),
		})
	})
	return streams
}
