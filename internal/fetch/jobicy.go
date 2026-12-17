package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/0xataru/jobster/internal/job"
)

type Jobicy struct {
	Client  *Client
	Tag     string
	BaseURL string
}

func (j *Jobicy) Name() string { return "jobicy:" + j.Tag }

func (j *Jobicy) Fetch(ctx context.Context) ([]job.Job, error) {
	base := j.BaseURL
	if base == "" {
		base = "https://jobicy.com"
	}
	// shortcut: reads only the newest 100 jobs per tag, add nextCursor paging if a tag gets more than that between runs
	q := url.Values{"tag": {j.Tag}, "count": {"100"}}
	var resp jobicyResponse
	if err := j.Client.getJSON(ctx, base+"/api/jobs?"+q.Encode(), &resp); err != nil {
		return nil, err
	}
	return resp.jobs(j.Name()), nil
}

type jobicyResponse struct {
	Jobs []struct {
		ID             json.Number `json:"id"`
		URL            string      `json:"url"`
		JobTitle       string      `json:"jobTitle"`
		CompanyName    string      `json:"companyName"`
		JobGeo         string      `json:"jobGeo"`
		JobDescription string      `json:"jobDescription"`
		PubDate        string      `json:"pubDate"`
		SalaryMin      float64     `json:"salaryMin"`
		SalaryMax      float64     `json:"salaryMax"`
		SalaryCurrency string      `json:"salaryCurrency"`
		SalaryPeriod   string      `json:"salaryPeriod"`
	} `json:"jobs"`
}

func ParseJobicy(r io.Reader, source string) ([]job.Job, error) {
	var resp jobicyResponse
	if err := json.NewDecoder(r).Decode(&resp); err != nil {
		return nil, fmt.Errorf("jobicy: decode: %w", err)
	}
	return resp.jobs(source), nil
}

func (resp *jobicyResponse) jobs(source string) []job.Job {
	jobs := make([]job.Job, 0, len(resp.Jobs))
	for _, jj := range resp.Jobs {
		j := job.Job{
			Source:      source,
			ExternalID:  jj.ID.String(),
			Title:       strings.TrimSpace(jj.JobTitle),
			Company:     strings.TrimSpace(jj.CompanyName),
			Location:    strings.Join(strings.Fields(jj.JobGeo), " "),
			Description: htmlToText(jj.JobDescription),
			URL:         jj.URL,
		}
		if t, err := time.Parse(time.RFC3339, jj.PubDate); err == nil {
			j.PostedAt = t
		}
		if jj.SalaryPeriod == "yearly" && max(jj.SalaryMin, jj.SalaryMax) > 0 {
			j.SalaryMin, j.SalaryMax, j.Currency = int(jj.SalaryMin), int(jj.SalaryMax), jj.SalaryCurrency
		}
		jobs = append(jobs, j)
	}
	return jobs
}
