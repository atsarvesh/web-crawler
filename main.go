package main

import (
	"fmt"
	"hash/fnv"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"

	"github.com/atsarvesh/web-crawler/queue"
)

type CrawledSet struct {
	set    map[uint64]bool
	length int
	mu     sync.RWMutex
}

func (cs *CrawledSet) Add(url string) bool {
	cs.mu.Lock()
	defer cs.mu.Unlock()

	hash := hashUrl(url)
	if cs.set[hash] {
		return false
	}
	cs.set[hash] = true
	cs.length++
	return true
}

func (cs *CrawledSet) Contains(url string) bool {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	_, exists := cs.set[hashUrl(url)]
	return exists
}

func (cs *CrawledSet) Size() int {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	return cs.length
}

func hashUrl(url string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(url))
	return h.Sum64()
}

type PageResult struct {
	URL  string
	HTML string
	Err  error
}

func fetchHTML(url string, results chan<- PageResult) {

	resp, err := http.Get(url)

	if err != nil {
		results <- PageResult{URL: url, HTML: "", Err: fmt.Errorf("fetch error: %w", err)}
		return
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		results <- PageResult{URL: url, HTML: "", Err: fmt.Errorf("non-200 status code: %d", resp.StatusCode)}
		return
	}

	body, err := io.ReadAll(resp.Body)

	if err != nil {
		results <- PageResult{URL: url, HTML: "", Err: fmt.Errorf("read body error: %w", err)}
		return
	}

	results <- PageResult{URL: url, HTML: string(body), Err: nil}
}

type ParsePage struct {
	Url   string
	Title string
	Body  string
	Err   error
}

func parseHTML(input <-chan PageResult, output chan<- ParsePage, crawledSet *CrawledSet, q *queue.Queue) {

	titleRegex := regexp.MustCompile(`(?i)<title>(.*?)</title>`)

	bodyRegex := regexp.MustCompile(`(?i)<body.*?>(.*?)</body>`)

	linkRegex := regexp.MustCompile(`(?i)<a\s+(?:[^>]*?\s+)?href="([^"]*)"`)

	for pageResult := range input {

		if pageResult.Err != nil {
			output <- ParsePage{Url: pageResult.URL, Title: "", Body: "", Err: pageResult.Err}
			continue
		}

		html := pageResult.HTML

		title := ""

		if matches := titleRegex.FindStringSubmatch(html); len(matches) > 1 {
			title = strings.TrimSpace(matches[1])
		}

		bodyText := ""

		if matches := bodyRegex.FindStringSubmatch(html); len(matches) > 1 {
			bodyText = stripTags(matches[1])
		}

		words := strings.Fields(bodyText)

		if len(words) > 500 {
			words = words[:500]
		}

		bodyText = strings.Join(words, " ")

		links := []string{}

		for _, match := range linkRegex.FindAllStringSubmatch(html, -1) {

			link := strings.TrimSpace(match[1])

			if link != "" {

				normalizedLink, err := normalizeURL(pageResult.URL, link)

				if err != nil {
					log.Printf("Error normalizing URL %s: %v", link, err)
					continue
				}

				if crawledSet.Add(normalizedLink) {
					links = append(links, normalizedLink)
					q.Enqueue(normalizedLink)
				}
			}
		}

		output <- ParsePage{
			Url:   pageResult.URL,
			Title: title,
			Body:  bodyText,
			Err:   nil,
		}
	}
}

func stripTags(input string) string {
	tagRegex := regexp.MustCompile(`(?i)<[^>]*>`)
	return tagRegex.ReplaceAllString(input, "")
}

func normalizeURL(base string, link string) (string, error) {
	parsedBase, err := url.Parse(base)

	if err != nil {
		return "", fmt.Errorf("error parsing link: %w", err)
	}

	parsedLink, err := url.Parse(link)

	if err != nil {
		return "", fmt.Errorf("error parsing link: %w", err)
	}

	return parsedBase.ResolveReference(parsedLink).String(), nil
}

func main() {
	fmt.Println("Web Crawler Starting.")
}
