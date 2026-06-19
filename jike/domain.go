package jike

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// init registers the Jike domain so ant can load it with a blank import.
func init() { kit.Register(Domain{}) }

// Domain is the Jike driver. No state; the per-run client is built by the factory.
type Domain struct{}

// Info describes the scheme and identity for this domain.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "jike",
		Hosts:  []string{WebHost, APIHost},
		Identity: kit.Identity{
			Binary: "jike",
			Short:  "Browse Jike (即刻) posts and trending topics from the command line",
			Long: `Browse Jike (即刻) posts and trending topics from the command line.

Jike is a Chinese social platform (web.okjike.com) popular in tech and startup
communities. All API calls require authentication.

Authentication:
  jike login               QR code login via the Jike mobile app
  JIKE_ACCESS_TOKEN=...    supply token from an existing session

Quick start:
  jike login               authenticate first
  jike trending            recommend feed
  jike user <id>           user profile
  jike post <id>           single post
  jike search "AI startup" search posts
  jike topic <id>          topic feed
  jike trending -o json    output as JSON`,
			Site: WebHost,
			Repo: "https://github.com/tamnd/jike-cli",
		},
	}
}

// Register installs the client factory and all operations onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{
		Name:    "trending",
		Group:   "feed",
		Summary: "List recommended posts from the Jike feed (requires login)",
	}, trending)

	kit.Handle(app, kit.OpMeta{
		Name:     "user",
		Group:    "profiles",
		Summary:  "Fetch a user profile (requires login)",
		Single:   true,
		URIType:  "user",
		Resolver: true,
		Args:     []kit.Arg{{Name: "id", Help: "user ID"}},
	}, getUser)

	kit.Handle(app, kit.OpMeta{
		Name:     "post",
		Group:    "posts",
		Summary:  "Fetch a single post by ID (requires login)",
		Single:   true,
		URIType:  "post",
		Resolver: true,
		Args:     []kit.Arg{{Name: "id", Help: "post ID"}},
	}, getPost)

	kit.Handle(app, kit.OpMeta{
		Name:    "search",
		Group:   "posts",
		Summary: "Search posts (requires login)",
		Args:    []kit.Arg{{Name: "query", Help: "search query"}},
	}, search)

	kit.Handle(app, kit.OpMeta{
		Name:     "topic",
		Group:    "topics",
		Summary:  "Fetch a topic by ID (requires login)",
		Single:   true,
		URIType:  "topic",
		Resolver: true,
		Args:     []kit.Arg{{Name: "id", Help: "topic ID"}},
	}, getTopic)
}

// newClient builds a Client from the resolved kit Config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	// Load token from env or stored file
	if tok := tokenFromEnv(); tok != "" {
		c.AccessToken = tok
	} else if td, ok := LoadToken(); ok {
		c.AccessToken = td.AccessToken
		c.RefreshToken = td.RefreshToken
	}
	return NewClient(c), nil
}

// tokenFromEnv reads the access token from the environment.
func tokenFromEnv() string {
	for _, key := range []string{"JIKE_ACCESS_TOKEN", "JIKE_TOKEN"} {
		if v := os.Getenv(key); v != "" {
			return v
		}
	}
	return ""
}

// --- input structs ---

type trendingInput struct {
	Limit  int     `kit:"flag,inherit" help:"max posts" default:"20"`
	Client *Client `kit:"inject"`
}

type userInput struct {
	ID     string  `kit:"arg" help:"user ID"`
	Client *Client `kit:"inject"`
}

type postInput struct {
	ID     string  `kit:"arg" help:"post ID"`
	Client *Client `kit:"inject"`
}

type searchInput struct {
	Query  string  `kit:"arg" help:"search query"`
	Type   string  `kit:"flag" help:"result type: post, user, topic (default: post)" default:"post"`
	Limit  int     `kit:"flag,inherit" help:"max results" default:"20"`
	Client *Client `kit:"inject"`
}

type topicInput struct {
	ID     string  `kit:"arg" help:"topic ID"`
	Tab    string  `kit:"flag" help:"feed tab" default:"HOMEFEED"`
	Limit  int     `kit:"flag,inherit" help:"max posts" default:"20"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func trending(ctx context.Context, in trendingInput, emit func(Post) error) error {
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	posts, err := in.Client.Trending(ctx, limit)
	if err != nil {
		return mapErr(err)
	}
	if len(posts) == 0 {
		return errs.NotFound("no posts in trending feed")
	}
	for _, p := range posts {
		if err := emit(p); err != nil {
			return err
		}
	}
	return nil
}

func getUser(ctx context.Context, in userInput, emit func(*User) error) error {
	u, err := in.Client.GetUser(ctx, in.ID)
	if err != nil {
		return mapErr(err)
	}
	return emit(u)
}

func getPost(ctx context.Context, in postInput, emit func(*Post) error) error {
	p, err := in.Client.GetPost(ctx, in.ID)
	if err != nil {
		return mapErr(err)
	}
	return emit(p)
}

func search(ctx context.Context, in searchInput, emit func(Post) error) error {
	if in.Query == "" {
		return errs.Usage("query is required (e.g. jike search \"AI startup\")")
	}
	limit := in.Limit
	if limit <= 0 {
		limit = 20
	}
	posts, err := in.Client.Search(ctx, in.Query, in.Type, limit)
	if err != nil {
		return mapErr(err)
	}
	if len(posts) == 0 {
		return errs.NotFound("no results for %q", in.Query)
	}
	for _, p := range posts {
		if err := emit(p); err != nil {
			return err
		}
	}
	return nil
}

func getTopic(ctx context.Context, in topicInput, emit func(*Topic) error) error {
	t, err := in.Client.GetTopic(ctx, in.ID)
	if err != nil {
		return mapErr(err)
	}
	return emit(t)
}

// --- Resolver ---

// Classify turns any accepted input into (uriType, id).
func (Domain) Classify(input string) (uriType, id string, err error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", "", errs.Usage("jike: empty input")
	}

	// Jike web URLs
	if strings.Contains(input, WebHost) {
		parts := strings.Split(strings.Trim(input, "/"), "/")
		for i, p := range parts {
			if p == "u" && i+1 < len(parts) {
				return "user", parts[i+1], nil
			}
			if (p == "originalPost" || p == "repost") && i+1 < len(parts) {
				return "post", parts[i+1], nil
			}
			if p == "topic" && i+1 < len(parts) {
				return "topic", parts[i+1], nil
			}
		}
	}

	// UUIDs (Jike uses UUID-style IDs)
	if isJikeID(input) {
		// Default to post for bare IDs; caller can use --type to clarify
		return "post", input, nil
	}

	return "", "", errs.Usage("jike: unrecognized reference %q", input)
}

// Locate returns the canonical URL for a (uriType, id).
func (Domain) Locate(uriType, id string) (string, error) {
	switch uriType {
	case "user":
		return fmt.Sprintf("https://%s/u/%s", WebHost, id), nil
	case "post":
		return fmt.Sprintf("https://%s/originalPost/%s", WebHost, id), nil
	case "topic":
		return fmt.Sprintf("https://%s/topic/%s", WebHost, id), nil
	default:
		return "", errs.Usage("jike has no resource type %q", uriType)
	}
}

// isJikeID reports whether s looks like a Jike resource ID.
// Jike uses alphanumeric IDs (UUID-like or numeric).
func isJikeID(s string) bool {
	if len(s) < 8 {
		return false
	}
	for _, r := range s {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// mapErr converts library errors to kit error kinds with appropriate exit codes.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrUnauthorized) {
		return errs.RateLimited("%s", err.Error())
	}
	if errors.Is(err, ErrNotFound) {
		return errs.NotFound("%s", err.Error())
	}
	return err
}
