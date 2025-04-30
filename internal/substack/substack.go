package substack

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"
)

func buildUrl(pubName string, path string) string {
	return "https://" + pubName + ".substack.com/api/v1/" + path
}

// There are more fields than this, but these are the ones we care about
// /api/v1/posts/:slug
type postApiResponse struct {
	Id            int64     `json:"id"`
	PublicationId int       `json:"publication_id"`
	Type          string    `json:"type"`
	Title         string    `json:"title"`
	Subtitle      string    `json:"subtitle"`
	Slug          string    `json:"slug"`
	PostDate      time.Time `json:"post_date"`
	CanonicalUrl  string    `json:"canonical_url"`
	Description   string    `json:"description"`
	Body          string    `json:"body_html"`
}

// /api/v1/archive?offset=0&limit=10
type archiveApiResponse []archiveApiInnerResponse

type archiveApiInnerResponse struct {
	Slug     string    `json:"slug"`
	PostDate time.Time `json:"post_date"`
	// audience is 'everyone' or 'only_paid'
	Audience    string `json:"audience"`
	SectionSlug string `json:"section_slug"`
	SectionName string `json:"section_name"`
}

func CLI(args []string) int {
	var app appEnv
	err := app.fromArgs(args)
	if err != nil {
		return 2
	}

	if err = app.run(); err != nil {
		fmt.Fprintf(os.Stderr, "Runtime error: %v\n", err)
		return 1
	}
	return 0
}

type appEnv struct {
	hc      http.Client
	pubName string
	// substack API cookie
	cookie string
	// folder to write output to. defaults to current directory
	destFolder string
	// fetch posts since this date (YYYY-MM-DD)
	since time.Time
}

func (app *appEnv) fromArgs(args []string) error {
	// Shallow copy of default client
	app.hc = *http.DefaultClient
	fl := flag.NewFlagSet("substackscraper", flag.ContinueOnError)

	fl.StringVar(&app.pubName, "pub", "", "Name of the Substack publication to scrape (required)")
	fl.StringVar(&app.cookie, "cookie", "", "Substack API cookie (remove the `substack.sid` prefix)")
	fl.StringVar(&app.destFolder, "dest", ".", "Destination folder to write output to")
	var sinceStr string
	fl.StringVar(&sinceStr, "since", "1970-01-01", "Fetch posts since this date (YYYY-MM-DD)")
	if err := fl.Parse(args); err != nil {
		return err
	}

	if app.pubName == "" {
		fmt.Fprintln(os.Stderr, "missing required flag: -pub")
		fl.Usage()
		return flag.ErrHelp
	}

	since, err := time.Parse("2006-01-02", sinceStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error parsing since date: %v\n", err)
		fl.Usage()
		return flag.ErrHelp
	}
	app.since = since

	return nil
}

func (app *appEnv) run() error {
	archive, err := app.fetchArchive()
	if err != nil {
		return err
	}
	fmt.Printf("fetching %d posts\n", len(archive))

	for _, p := range archive {
		slug := p.Slug
		post, err := app.fetchPost(slug)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error fetching post %s: %v\n", slug, err)
			continue
		}

		err = app.writePost(post, p.SectionSlug)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error writing post %s: %v\n", slug, err)
			continue
		}

		fmt.Print(".")
		// wait on rate limiter
		time.Sleep(1 * time.Second)
	}
	return nil
}

func (app *appEnv) fetchJSON(url string, data interface{}) error {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Cookie", "substack.sid="+app.cookie)
	resp, err := app.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(data)
}

// fetch all archived posts after app.since
func (app *appEnv) fetchArchive() (archiveApiResponse, error) {
	offset := 0
	var results archiveApiResponse
	for {
		var ar archiveApiResponse
		err := app.fetchJSON(buildUrl(app.pubName, fmt.Sprintf("archive?offset=%d&limit=%d", offset, 50)), &ar)
		if err != nil {
			return nil, err
		}
		for _, a := range ar {
			if a.PostDate.After(app.since) {
				results = append(results, a)
			}
		}
		if len(ar) < 50 || ar[49].PostDate.Before(app.since) {
			// we're done, there's nothing left
			break
		}
		offset += 50

		// wait on rate limiter
		time.Sleep(1 * time.Second)
	}
	return results, nil
}

func (app *appEnv) fetchPost(slug string) (postApiResponse, error) {
	var pr postApiResponse
	err := app.fetchJSON(buildUrl(app.pubName, fmt.Sprintf("posts/%s", slug)), &pr)
	if err != nil {
		return postApiResponse{}, err
	}
	return pr, nil
}

func (app *appEnv) writePost(post postApiResponse, sectionSlug string) error {
	f, err := os.Create(fmt.Sprintf("%s/%s.html", app.destFolder, post.Slug))
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(fmt.Sprintf("<h1>%s</h1><h2>%s</h2>%s", post.Title, post.Subtitle, post.Body))
	return err
}
