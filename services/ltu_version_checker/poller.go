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

// PollGitHubLatestTag fetches the latest release tag from a GitHub repository URL.
// Supports GITHUB_TOKEN env var for authenticated requests (higher rate limit).
func PollGitHubLatestTag(repoURL string) (string, error) {
	m := githubRepoRE.FindStringSubmatch(repoURL)
	if m == nil {
		return "", fmt.Errorf("not a GitHub URL: %s", repoURL)
	}
	ownerRepo := m[1]

	apiURL := "https://api.github.com/repos/" + ownerRepo + "/releases/latest"

	req, err := http.NewRequest(http.MethodGet, apiURL, nil)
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
		// ok
	case http.StatusNotFound:
		return "", fmt.Errorf("no releases for %s", ownerRepo)
	case http.StatusForbidden, http.StatusTooManyRequests:
		reset := resp.Header.Get("X-RateLimit-Reset")
		return "", fmt.Errorf("github rate limit hit for %s (reset at %s)", ownerRepo, reset)
	default:
		return "", fmt.Errorf("github API %d for %s: %s", resp.StatusCode, ownerRepo, strings.TrimSpace(string(body)))
	}

	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.Unmarshal(body, &release); err != nil {
		return "", fmt.Errorf("parse github response: %w", err)
	}
	if release.TagName == "" {
		return "", fmt.Errorf("empty tag_name in github response for %s", ownerRepo)
	}
	return release.TagName, nil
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

				if err := ltuStore.UpsertAvailableVersion(project.ID, repo.ID, tag); err != nil {
					log.WithError(err).Errorf("[ltu-poller] upsert failed project=%d repo=%d", project.ID, repo.ID)
					continue
				}

				log.Debugf("[ltu-poller] project=%d repo=%d tag=%s", project.ID, repo.ID, tag)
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
