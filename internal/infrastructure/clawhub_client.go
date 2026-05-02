package infrastructure

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	defaultClawHubURL = "https://clawhub.ai"
	defaultTimeout    = 30 * time.Second
)

type ClawHubSkillSearchResult struct {
	Score       float64 `json:"score"`
	Slug        string  `json:"slug"`
	DisplayName string  `json:"displayName"`
	Summary     string  `json:"summary"`
	Version     string  `json:"version"`
	UpdatedAt   int64   `json:"updatedAt"`
}

type ClawHubSkillDetail struct {
	Skill struct {
		Slug        string            `json:"slug"`
		DisplayName string            `json:"displayName"`
		Summary     string            `json:"summary"`
		Tags        map[string]string `json:"tags"`
		CreatedAt   int64             `json:"createdAt"`
		UpdatedAt   int64             `json:"updatedAt"`
	} `json:"skill"`
	LatestVersion struct {
		Version    string `json:"version"`
		CreatedAt  int64  `json:"createdAt"`
		Changelog  string `json:"changelog"`
	} `json:"latestVersion"`
	Metadata struct {
		OS      []string `json:"os"`
		Systems []string `json:"systems"`
	} `json:"metadata"`
	Owner struct {
		Handle      string `json:"handle"`
		DisplayName string `json:"displayName"`
		Image       string `json:"image"`
	} `json:"owner"`
}

type ClawHubClient struct {
	baseURL    string
	token      string
	httpClient *http.Client
	logger     *Logger
}

func NewClawHubClient(baseURL, token string, logger *Logger) *ClawHubClient {
	if baseURL == "" {
		baseURL = defaultClawHubURL
	}
	return &ClawHubClient{
		baseURL: baseURL,
		token:   token,
		httpClient: &http.Client{
			Timeout: defaultTimeout,
		},
		logger: logger,
	}
}

func (c *ClawHubClient) SearchSkills(query string, limit int) ([]ClawHubSkillSearchResult, error) {
	if c.logger != nil {
		c.logger.Info("Searching ClawHub skills: %s", query)
	}

	params := url.Values{}
	params.Add("q", query)
	if limit > 0 {
		params.Add("limit", fmt.Sprintf("%d", limit))
	}

	reqURL := fmt.Sprintf("%s/api/v1/search?%s", c.baseURL, params.Encode())
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, err
	}

	if c.token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ClawHub API error: %d - %s", resp.StatusCode, string(body))
	}

	var result struct {
		Results []ClawHubSkillSearchResult `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Results, nil
}

func (c *ClawHubClient) GetSkillDetail(slug string) (*ClawHubSkillDetail, error) {
	if c.logger != nil {
		c.logger.Info("Getting skill detail: %s", slug)
	}

	reqURL := fmt.Sprintf("%s/api/v1/skills/%s", c.baseURL, url.PathEscape(slug))
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, err
	}

	if c.token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ClawHub API error: %d - %s", resp.StatusCode, string(body))
	}

	var detail ClawHubSkillDetail
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return nil, err
	}

	return &detail, nil
}

func (c *ClawHubClient) ListSkills(limit int) ([]ClawHubSkillSearchResult, error) {
	if c.logger != nil {
		c.logger.Info("Listing ClawHub skills")
	}

	params := url.Values{}
	if limit > 0 {
		params.Add("limit", fmt.Sprintf("%d", limit))
	}

	reqURL := fmt.Sprintf("%s/api/v1/skills?%s", c.baseURL, params.Encode())
	req, err := http.NewRequest("GET", reqURL, nil)
	if err != nil {
		return nil, err
	}

	if c.token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ClawHub API error: %d - %s", resp.StatusCode, string(body))
	}

	var result struct {
		Items []struct {
			Slug        string `json:"slug"`
			DisplayName string `json:"displayName"`
			Summary     string `json:"summary"`
			LatestVersion struct {
				Version   string `json:"version"`
				CreatedAt int64  `json:"createdAt"`
			} `json:"latestVersion"`
			UpdatedAt int64 `json:"updatedAt"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	skills := make([]ClawHubSkillSearchResult, 0, len(result.Items))
	for _, item := range result.Items {
		skills = append(skills, ClawHubSkillSearchResult{
			Slug:        item.Slug,
			DisplayName: item.DisplayName,
			Summary:     item.Summary,
			Version:     item.LatestVersion.Version,
			UpdatedAt:   item.UpdatedAt,
		})
	}

	return skills, nil
}
