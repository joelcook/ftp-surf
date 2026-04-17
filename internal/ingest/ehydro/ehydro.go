// Package ehydro ingests USACE Jacksonville District hydrographic survey
// metadata from the public ArcGIS FeatureServer at
// services7.arcgis.com/n1YM8pTrFmm7L4hs/…/eHydro_Survey_Data/FeatureServer/0.
//
// We only care about survey *timing*, not bathymetric point clouds. Dates
// arrive as Unix milliseconds in the ArcGIS JSON envelope and are converted to
// time.Time here. District code for Jacksonville is "CESAJ" (not "SAJ"). The
// Fort Pierce project surface under sdsfeaturename is "FORT PIERCE HARBOR".
package ehydro

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var BaseURL = "https://services7.arcgis.com/n1YM8pTrFmm7L4hs/arcgis/rest/services/eHydro_Survey_Data/FeatureServer/0/query"

const userAgent = "ftp-surf/0.1 (joeltcook93@gmail.com)"

// SurveyRecord is the projection of a SurveyJob row that the classifier cares
// about. Geometry is intentionally dropped (returnGeometry=false on the query).
type SurveyRecord struct {
	JobID        string
	FeatureName  string
	SurveyType   string
	DateStart    time.Time
	DateEnd      time.Time
	District     string
	SourceAgency string
}

// Client fetches Fort Pierce (or any feature matched by FeatureNameLike) surveys
// from eHydro. DistrictCode is the USACE code (e.g. "CESAJ"); empty means no
// district filter.
type Client struct {
	HTTPClient       *http.Client
	BaseURL          string
	DistrictCode     string
	FeatureNameLike  string // SQL LIKE pattern, e.g. "%FORT PIERCE%"
	ResultRecordMax  int    // 0 → 100
}

func (c *Client) Fetch(ctx context.Context) ([]SurveyRecord, error) {
	base := c.BaseURL
	if base == "" {
		base = BaseURL
	}
	max := c.ResultRecordMax
	if max <= 0 {
		max = 100
	}
	var preds []string
	if c.DistrictCode != "" {
		preds = append(preds, fmt.Sprintf("usacedistrictcode='%s'", c.DistrictCode))
	}
	if c.FeatureNameLike != "" {
		preds = append(preds, fmt.Sprintf("sdsfeaturename LIKE '%s'", c.FeatureNameLike))
	}
	where := "1=1"
	if len(preds) > 0 {
		where = strings.Join(preds, " AND ")
	}
	q := url.Values{
		"where":             {where},
		"outFields":         {"surveyjobidpk,sdsfeaturename,surveytype,surveydatestart,surveydateend,sourceagency,usacedistrictcode"},
		"returnGeometry":    {"false"},
		"orderByFields":     {"surveydateend DESC"},
		"resultRecordCount": {fmt.Sprintf("%d", max)},
		"f":                 {"json"},
	}
	body, err := httpGet(ctx, c.HTTPClient, base+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	return Parse(strings.NewReader(body))
}

// Parse decodes the ArcGIS `{"features":[{"attributes":{...}}, ...]}` envelope.
// Errors surfaced by ArcGIS arrive as `{"error":{"code":N,"message":"..."}}`
// and are returned as Go errors. Rows with unparseable dates are skipped
// silently (matches NDBC parser behavior).
func Parse(r io.Reader) ([]SurveyRecord, error) {
	var env struct {
		Error *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
		Features []struct {
			Attributes struct {
				JobID        string      `json:"surveyjobidpk"`
				FeatureName  string      `json:"sdsfeaturename"`
				SurveyType   string      `json:"surveytype"`
				DateStart    json.Number `json:"surveydatestart"`
				DateEnd      json.Number `json:"surveydateend"`
				District     string      `json:"usacedistrictcode"`
				SourceAgency string      `json:"sourceagency"`
			} `json:"attributes"`
		} `json:"features"`
	}
	dec := json.NewDecoder(r)
	dec.UseNumber()
	if err := dec.Decode(&env); err != nil {
		return nil, fmt.Errorf("ehydro decode: %w", err)
	}
	if env.Error != nil {
		return nil, fmt.Errorf("ehydro api error %d: %s", env.Error.Code, env.Error.Message)
	}
	out := make([]SurveyRecord, 0, len(env.Features))
	for _, f := range env.Features {
		a := f.Attributes
		if a.JobID == "" {
			continue
		}
		start, err1 := parseEpochMs(a.DateStart)
		end, err2 := parseEpochMs(a.DateEnd)
		if err1 != nil || err2 != nil {
			continue
		}
		out = append(out, SurveyRecord{
			JobID:        a.JobID,
			FeatureName:  a.FeatureName,
			SurveyType:   a.SurveyType,
			DateStart:    start,
			DateEnd:      end,
			District:     a.District,
			SourceAgency: a.SourceAgency,
		})
	}
	return out, nil
}

func parseEpochMs(n json.Number) (time.Time, error) {
	if string(n) == "" {
		return time.Time{}, fmt.Errorf("empty")
	}
	ms, err := n.Int64()
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(ms/1000, (ms%1000)*int64(time.Millisecond)).UTC(), nil
}

func httpGet(ctx context.Context, client *http.Client, u string) (string, error) {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ehydro %s: status %d", u, resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
