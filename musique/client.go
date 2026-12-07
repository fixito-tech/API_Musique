package musique

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

// ─── Configu

// MusicBrainz demande un contact dans le User-Agent : l'URL du projet suffit.
const defaultUserAgent = "Fludyfax/1.0 (+https://github.com/fixito-tech/API_Musique)"

type Config struct {
	LastFMKey    string
	LastFMSecret string
	UserAgent    string //
}

func NewConfig() Config {
	return Config{
		LastFMKey:    os.Getenv("LASTFM_API_KEY"),
		LastFMSecret: os.Getenv("LASTFM_SECRET"),
		UserAgent:    defaultUserAgent,
	}
}

// ─── HTTP Client partage

type Client struct {
	cfg    Config
	http   *http.Client
}

func New(cfg Config) *Client {
	if cfg.UserAgent == "" {
		cfg.UserAgent = defaultUserAgent
	}
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: 10 * time.Second},
	}
}

// ─── MusicBrainz 

type MBArtist struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

func (c *Client) MBSearchArtist(query string) ([]MBArtist, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("fmt", "json")

	req, _ := http.NewRequest("GET", "https://musicbrainz.org/ws/2/artist?"+params.Encode(), nil)
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result struct {
		Artists []MBArtist `json:"artists"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return result.Artists, nil
}

func (c *Client) MBGetArtist(mbid string) (*MBArtist, error) {
	req, _ := http.NewRequest("GET", "https://musicbrainz.org/ws/2/artist/"+mbid+"?fmt=json", nil)
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var artist MBArtist
	if err := json.Unmarshal(body, &artist); err != nil {
		return nil, err
	}
	return &artist, nil
}

// ─── Last.fm 

type LFArtist struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LFTrack struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func (c *Client) LFSearchArtist(query string) ([]LFArtist, error) {
	params := url.Values{}
	params.Set("method", "artist.search")
	params.Set("artist", query)
	params.Set("api_key", c.cfg.LastFMKey)
	params.Set("format", "json")

	resp, err := c.http.Get("https://ws.audioscrobbler.com/2.0/?" + params.Encode())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result struct {
		Results struct {
			Artist []LFArtist `json:"artist"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return result.Results.Artist, nil
}

func (c *Client) LFTopTracks(artist string) ([]LFTrack, error) {
	params := url.Values{}
	params.Set("method", "artist.getTopTracks")
	params.Set("artist", artist)
	params.Set("api_key", c.cfg.LastFMKey)
	params.Set("format", "json")

	resp, err := c.http.Get("https://ws.audioscrobbler.com/2.0/?" + params.Encode())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var result struct {
		TopTracks struct {
			Track []LFTrack `json:"track"`
		} `json:"toptracks"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}
	return result.TopTracks.Track, nil
}

// ─── Deezer 

type DZTrack struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Duration int    `json:"duration"`
	Artist   struct {
		Name string `json:"name"`
	} `json:"artist"`
	Album struct {
		Title string `json:"title"`
	} `json:"album"`
}

func (c *Client) DZSearch(query string, limit int) ([]DZTrack, int, error) {
	if limit <= 0 {
		limit = 10
	}
	u := fmt.Sprintf("https://api.deezer.com/search?q=%s&limit=%d",
		url.QueryEscape(query), limit)

	resp, err := c.http.Get(u)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	// Vérifier erreur Deezer (HTTP 200 + JSON d'erreur)
	var errResp struct {
		Error struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &errResp) == nil && errResp.Error.Code != 0 {
		return nil, 0, fmt.Errorf("deezer: %s", errResp.Error.Message)
	}

	var result struct {
		Data  []DZTrack `json:"data"`
		Total int       `json:"total"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, 0, err
	}
	return result.Data, result.Total, nil
}

func (c *Client) DZGetTrack(trackID int) (*DZTrack, error) {
	resp, err := c.http.Get(fmt.Sprintf("https://api.deezer.com/track/%d", trackID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var track DZTrack
	if err := json.Unmarshal(body, &track); err != nil {
		return nil, err
	}
	return &track, nil
}   