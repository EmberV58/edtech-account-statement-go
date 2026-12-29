package statement

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type Learner struct {
	Name     string `json:"name"`
	Deadline string `json:"deadline"`
	Complete bool   `json:"complete"`
}

type Course struct {
	Name     string    `json:"name"`
	Learners []Learner `json:"learners"`
}

type AccountStatement struct {
	Account string   `json:"account"`
	Courses []Course `json:"courses"`
}

func (s AccountStatement) OverdueLearners(now time.Time) []string {
	var overdue []string
	for _, course := range s.Courses {
		for _, learner := range course.Learners {
			deadline, err := time.Parse("2006-01-02", learner.Deadline)
			if err == nil && !learner.Complete && deadline.Before(now) {
				overdue = append(overdue, learner.Name)
			}
		}
	}
	return overdue
}

func (s AccountStatement) Markdown(now time.Time, usage string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Account statement: %s\n\n", s.Account)
	fmt.Fprintf(&b, "Usage window: %s\n\n", usage)
	fmt.Fprintln(&b, "| Course | Learner | Deadline | Status |")
	fmt.Fprintln(&b, "|---|---|---|---|")
	for _, course := range s.Courses {
		for _, learner := range course.Learners {
			status := "on track"
			deadline, err := time.Parse("2006-01-02", learner.Deadline)
			if err == nil && !learner.Complete && deadline.Before(now) {
				status = "overdue"
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", course.Name, learner.Name, learner.Deadline, status)
		}
	}
	return b.String()
}

type Client struct {
	BaseURL, Key string
	HTTP         *http.Client
}

type envelope struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data"`
	Error json.RawMessage `json:"error"`
}

func NewClient() (*Client, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return nil, errors.New("INFRAI_API_KEY is required")
	}
	return &Client{BaseURL: "https://api.infrai.cc/v1", Key: key, HTTP: &http.Client{Timeout: 20 * time.Second}}, nil
}

func (c *Client) post(ctx context.Context, path string, body any) (json.RawMessage, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+path, strings.NewReader(string(payload)))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+c.Key)
		req.Header.Set("Content-Type", "application/json")
		res, err := c.HTTP.Do(req)
		if err != nil {
			return nil, err
		}
		var env envelope
		decodeErr := json.NewDecoder(res.Body).Decode(&env)
		res.Body.Close()
		if decodeErr != nil {
			if res.StatusCode >= 500 && attempt < 2 {
				time.Sleep(time.Duration(1<<attempt) * 100 * time.Millisecond)
				continue
			}
			return nil, decodeErr
		}
		if res.StatusCode == http.StatusTooManyRequests && attempt < 2 {
			time.Sleep(time.Duration(1<<attempt) * 100 * time.Millisecond)
			continue
		}
		if res.StatusCode >= 500 && attempt < 2 {
			time.Sleep(time.Duration(1<<attempt) * 100 * time.Millisecond)
			continue
		}
		if !env.OK {
			return nil, fmt.Errorf("infrai request rejected: %s", string(env.Error))
		}
		return env.Data, nil
	}
	return nil, errors.New("request retry budget exhausted")
}

func (c *Client) GeneratePDF(ctx context.Context, markdown string) ([]byte, error) {
	data, err := c.post(ctx, "/pdf/generate", map[string]any{"markdown": markdown, "page_size": "A4", "orientation": "portrait", "store": false})
	return data, err
}

func (c *Client) UsageTimeseries(ctx context.Context) (json.RawMessage, error) {
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/account/usage/timeseries", nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+c.Key)
		res, err := c.HTTP.Do(req)
		if err != nil {
			return nil, err
		}
		var env envelope
		decodeErr := json.NewDecoder(res.Body).Decode(&env)
		res.Body.Close()
		if decodeErr != nil {
			if res.StatusCode >= 500 && attempt < 2 {
				time.Sleep(time.Duration(1<<attempt) * 100 * time.Millisecond)
				continue
			}
			return nil, decodeErr
		}
		if res.StatusCode == http.StatusTooManyRequests && attempt < 2 {
			time.Sleep(time.Duration(1<<attempt) * 100 * time.Millisecond)
			continue
		}
		if res.StatusCode >= 500 && attempt < 2 {
			time.Sleep(time.Duration(1<<attempt) * 100 * time.Millisecond)
			continue
		}
		if !env.OK {
			return nil, fmt.Errorf("infrai request rejected: %s", string(env.Error))
		}
		return env.Data, nil
	}
	return nil, errors.New("request retry budget exhausted")
}
