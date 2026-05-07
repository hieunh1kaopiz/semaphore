package ltu_version_checker

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/semaphoreui/semaphore/db"
	log "github.com/sirupsen/logrus"
)

var githubRepoRE = regexp.MustCompile(`github\.com[/:]([^/]+/[^/]+?)(?:\.git)?$`)

// PollGitHubLatestTag fetches the latest tag for a GitHub repository URL.
// Tries /releases/latest first; falls back to /tags when the repo has no releases.
// Returns ("", nil) for non-GitHub URLs so callers can skip them silently.
// Supports GITHUB_TOKEN env var for authenticated requests (higher rate limit).
func PollGitHubLatestTag(repoURL string) (string, error) {
	m := githubRepoRE.FindStringSubmatch(repoURL)
	if m == nil {
		return "", nil // not a GitHub URL — skip silently
	}
	ownerRepo := m[1]

	// try releases first
	tag, err := githubDoGet("https://api.github.com/repos/" + ownerRepo + "/releases/latest")
	if err != nil {
		return "", err
	}
	if tag != "" {
		var release struct {
			TagName string `json:"tag_name"`
		}
		if err := json.Unmarshal([]byte(tag), &release); err != nil {
			return "", fmt.Errorf("parse release response: %w", err)
		}
		if release.TagName != "" {
			return release.TagName, nil
		}
	}

	// no releases — fall back to tags list
	body, err := githubDoGet("https://api.github.com/repos/" + ownerRepo + "/tags?per_page=1")
	if err != nil {
		return "", err
	}
	var tags []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte(body), &tags); err != nil {
		return "", fmt.Errorf("parse tags response: %w", err)
	}
	if len(tags) == 0 {
		return "", fmt.Errorf("no releases or tags found for %s", ownerRepo)
	}
	return tags[0].Name, nil
}

// githubDoGet performs an authenticated GET and returns the response body as a
// string on 200, empty string on 404, and an error for anything else.
func githubDoGet(url string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if token := os.Getenv("GITHUB_TOKEN"); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("github request: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	switch resp.StatusCode {
	case http.StatusOK:
		return string(body), nil
	case http.StatusNotFound:
		return "", nil
	case http.StatusForbidden, http.StatusTooManyRequests:
		reset := resp.Header.Get("X-RateLimit-Reset")
		return "", fmt.Errorf("github rate limit (reset at %s)", reset)
	default:
		return "", fmt.Errorf("github API %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
}

// RunPollerLoop runs in a goroutine, polling GitHub for latest tags every interval
// and upserting results into ltu_available_versions.
func RunPollerLoop(store db.Store, ltuStore db.LtuVersionStore, interval time.Duration) {
	log.Infof("[ltu-poller] starting, interval=%s", interval)

	poll := func() {
		projects, err := store.GetAllProjects()
		if err != nil {
			log.WithError(err).Error("[ltu-poller] failed to list projects")
			return
		}

		for _, project := range projects {
			repos, err := store.GetRepositories(project.ID, db.RetrieveQueryParams{})
			if err != nil {
				log.WithError(err).Errorf("[ltu-poller] failed to list repos for project %d", project.ID)
				continue
			}

			for _, repo := range repos {
				tag, err := PollGitHubLatestTag(repo.GitURL)
				if err != nil {
					log.WithError(err).Warnf("[ltu-poller] project=%d repo=%d url=%s", project.ID, repo.ID, repo.GitURL)
					continue
				}
				if tag == "" {
					// non-GitHub or no tags — skip silently
					log.Debugf("[ltu-poller] skipping non-GitHub repo project=%d repo=%d", project.ID, repo.ID)
					continue
				}

				if err := ltuStore.UpsertAvailableVersion(project.ID, repo.ID, tag); err != nil {
					log.WithError(err).Errorf("[ltu-poller] upsert failed project=%d repo=%d", project.ID, repo.ID)
					continue
				}

				log.Infof(
    "[ltu-poller] latest tag fetched successfully project=%d repo=%d url=%s latest_tag=%s",
    project.ID,
    repo.ID,
    repo.GitURL,
    tag,
)
			}
		}
	}

	// run once immediately on start, then on each tick
	poll()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		poll()
	}
}
