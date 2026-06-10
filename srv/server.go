package srv

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"net/url"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Server represents the HTTP server
type Server struct {
	mux       *http.ServeMux
	staticDir string
}

// NewServer creates a new server instance
func NewServer() *Server {
	_, thisFile, _, _ := runtime.Caller(0)
	baseDir := filepath.Dir(thisFile)
	s := &Server{
		mux:       http.NewServeMux(),
		staticDir: filepath.Join(baseDir, "static"),
	}
	s.routes()
	return s
}

// routes sets up all the HTTP routes
func (s *Server) routes() {
	// API endpoint
	s.mux.HandleFunc("/api/random-story", s.handleRandomStory)

	// Serve static files - SPA with fallback to index.html
	fs := http.FileServer(http.Dir(s.staticDir))
	s.mux.Handle("/", fs)
}

// Start starts the HTTP server
func (s *Server) Start(addr string) error {
	return http.ListenAndServe(addr, s.mux)
}

// AlgoliaResponse represents the response from Algolia API
type AlgoliaResponse struct {
	Hits    []AlgoliaHit `json:"hits"`
	NbPages int          `json:"nbPages"`
	Page    int          `json:"page"`
}

// AlgoliaHit represents a single story from Algolia
type AlgoliaHit struct {
	ObjectID    string `json:"objectID"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Author      string `json:"author"`
	Points      int    `json:"points"`
	NumComments int    `json:"num_comments"`
	CreatedAtI  int64  `json:"created_at_i"`
	StoryText   string `json:"story_text"`
}

// StoryResponse represents the API response for a random story
type StoryResponse struct {
	ObjectID    string `json:"objectID"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Author      string `json:"author"`
	Points      int    `json:"points"`
	NumComments int    `json:"numComments"`
	CreatedAt   string `json:"createdAt"`
	HNUrl       string `json:"hnUrl"`
}

// handleRandomStory handles the /api/random-story endpoint
func (s *Server) handleRandomStory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse query parameters with defaults
	minComments := getIntParam(r, "minComments", 30)
	minPoints := getIntParam(r, "minPoints", 50)
	timeRange := getIntParam(r, "timeRange", 90)
	query := r.URL.Query().Get("query")

	// Calculate timestamp for time range
	timestamp := time.Now().AddDate(0, 0, -timeRange).Unix()

	// First, fetch page 0 to get total pages
	initialResp, err := s.fetchAlgoliaPage(query, timestamp, minComments, minPoints, 0)
	if err != nil {
		log.Printf("Error fetching initial page: %v", err)
		http.Error(w, "Failed to fetch stories", http.StatusInternalServerError)
		return
	}

	if len(initialResp.Hits) == 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "No stories found matching criteria",
		})
		return
	}

	matchingHits := filterHitsByTopic(initialResp.Hits, query)

	// If the first page doesn't contain a direct title match, sample a few more
	// pages before giving up. This keeps topic search honest even if Algolia
	// returns broader matches for the same query.
	if query != "" && len(matchingHits) == 0 && initialResp.NbPages > 1 {
		maxAttempts := initialResp.NbPages - 1
		if maxAttempts > 4 {
			maxAttempts = 4
		}
		for attempts := 0; attempts < maxAttempts; attempts++ {
			randomPage := rand.IntN(initialResp.NbPages)
			if randomPage == 0 {
				continue
			}
			log.Printf("Fetching random page %d of %d", randomPage, initialResp.NbPages)

			pageResp, err := s.fetchAlgoliaPage(query, timestamp, minComments, minPoints, randomPage)
			if err != nil || len(pageResp.Hits) == 0 {
				continue
			}

			matchingHits = filterHitsByTopic(pageResp.Hits, query)
			if len(matchingHits) > 0 {
				break
			}
		}
	}

	if len(matchingHits) == 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "No stories found matching criteria",
		})
		return
	}

	selectedHit := matchingHits[rand.IntN(len(matchingHits))]

	// Build response
	storyURL := selectedHit.URL
	if storyURL == "" {
		// For Ask HN and Show HN posts without URL
		storyURL = fmt.Sprintf("https://news.ycombinator.com/item?id=%s", selectedHit.ObjectID)
	}

	response := StoryResponse{
		ObjectID:    selectedHit.ObjectID,
		Title:       selectedHit.Title,
		URL:         storyURL,
		Author:      selectedHit.Author,
		Points:      selectedHit.Points,
		NumComments: selectedHit.NumComments,
		CreatedAt:   time.Unix(selectedHit.CreatedAtI, 0).Format(time.RFC3339),
		HNUrl:       fmt.Sprintf("https://news.ycombinator.com/item?id=%s", selectedHit.ObjectID),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// fetchAlgoliaPage fetches a specific page from Algolia API
func (s *Server) fetchAlgoliaPage(query string, timestamp int64, minComments, minPoints, page int) (*AlgoliaResponse, error) {
	// Build Algolia API URL
	apiURL := "https://hn.algolia.com/api/v1/search"
	params := url.Values{}
	params.Add("tags", "story")
	params.Add("numericFilters", fmt.Sprintf("created_at_i>%d,num_comments>%d,points>%d", timestamp, minComments, minPoints))
	params.Add("hitsPerPage", "200")
	params.Add("page", strconv.Itoa(page))

	if query != "" {
		params.Add("query", query)
		// Restrict topic search to titles so results match the user's intent.
		params.Add("restrictSearchableAttributes", "title")
	}

	fullURL := apiURL + "?" + params.Encode()
	log.Printf("Fetching: %s", fullURL)

	// Make HTTP request
	resp, err := http.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("algolia API returned status %d", resp.StatusCode)
	}

	// Parse response
	var algoliaResp AlgoliaResponse
	if err := json.NewDecoder(resp.Body).Decode(&algoliaResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &algoliaResp, nil
}

// getIntParam extracts an integer query parameter with a default value
func getIntParam(r *http.Request, key string, defaultValue int) int {
	valStr := r.URL.Query().Get(key)
	if valStr == "" {
		return defaultValue
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return defaultValue
	}
	return val
}

func filterHitsByTopic(hits []AlgoliaHit, query string) []AlgoliaHit {
	if query == "" {
		return hits
	}

	terms := strings.Fields(strings.ToLower(query))
	if len(terms) == 0 {
		return hits
	}

	filtered := make([]AlgoliaHit, 0, len(hits))
	for _, hit := range hits {
		title := strings.ToLower(hit.Title)
		if titleMatchesAllTerms(title, terms) {
			filtered = append(filtered, hit)
		}
	}

	return filtered
}

func titleMatchesAllTerms(title string, terms []string) bool {
	for _, term := range terms {
		if !strings.Contains(title, term) {
			return false
		}
	}
	return true
}
