package ndbc

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var BaseURL = "https://www.ndbc.noaa.gov/data/realtime2"

const userAgent = "ftp-surf/0.1 (joeltcook93@gmail.com)"

type RealtimeRecord struct {
	Station string
	Time    time.Time
	WdirDeg *float64
	WspdMS  *float64
	GstMS   *float64
	WvhtM   *float64
	DpdS    *float64
	ApdS    *float64
	MwdDeg  *float64
	WtmpC   *float64
	Raw     string
}

type SpecRecord struct {
	Station     string
	Time        time.Time
	WvhtM       *float64
	SwellHM     *float64
	SwellPS     *float64
	SwellDirDeg *float64
	WseaHM      *float64
	WseaPS      *float64
	WseaDirDeg  *float64
	Steepness   string
	Raw         string
}

func FetchRealtime(ctx context.Context, client *http.Client, station string) ([]RealtimeRecord, error) {
	body, err := httpGet(ctx, client, fmt.Sprintf("%s/%s.txt", BaseURL, station))
	if err != nil {
		return nil, err
	}
	return ParseRealtime(strings.NewReader(body), station)
}

func FetchSpec(ctx context.Context, client *http.Client, station string) ([]SpecRecord, error) {
	body, err := httpGet(ctx, client, fmt.Sprintf("%s/%s.spec", BaseURL, station))
	if err != nil {
		return nil, err
	}
	return ParseSpec(strings.NewReader(body), station)
}

func httpGet(ctx context.Context, client *http.Client, url string) (string, error) {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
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
		return "", fmt.Errorf("ndbc %s: status %d", url, resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ParseRealtime parses NDBC realtime2 .txt.
// Columns: YY MM DD hh mm WDIR WSPD GST WVHT DPD APD MWD PRES ATMP WTMP DEWP VIS PTDY TIDE
func ParseRealtime(r io.Reader, station string) ([]RealtimeRecord, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	var out []RealtimeRecord
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 12 {
			continue
		}
		ts, err := parseTS(fields[0], fields[1], fields[2], fields[3], fields[4])
		if err != nil {
			continue
		}
		rec := RealtimeRecord{
			Station: station,
			Time:    ts,
			WdirDeg: parseFloat(fields[5]),
			WspdMS:  parseFloat(fields[6]),
			GstMS:   parseFloat(fields[7]),
			WvhtM:   parseFloat(fields[8]),
			DpdS:    parseFloat(fields[9]),
			ApdS:    parseFloat(fields[10]),
			MwdDeg:  parseFloat(fields[11]),
			Raw:     line,
		}
		if len(fields) >= 15 {
			rec.WtmpC = parseFloat(fields[14])
		}
		out = append(out, rec)
	}
	return out, scanner.Err()
}

// ParseSpec parses NDBC realtime2 .spec.
// Columns: YY MM DD hh mm WVHT SwH SwP WWH WWP SwD WWD STEEPNESS APD MWD
func ParseSpec(r io.Reader, station string) ([]SpecRecord, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	var out []SpecRecord
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 13 {
			continue
		}
		ts, err := parseTS(fields[0], fields[1], fields[2], fields[3], fields[4])
		if err != nil {
			continue
		}
		steep := fields[12]
		if steep == "N/A" {
			steep = ""
		}
		rec := SpecRecord{
			Station:     station,
			Time:        ts,
			WvhtM:       parseFloat(fields[5]),
			SwellHM:     parseFloat(fields[6]),
			SwellPS:     parseFloat(fields[7]),
			WseaHM:      parseFloat(fields[8]),
			WseaPS:      parseFloat(fields[9]),
			SwellDirDeg: compassDeg(fields[10]),
			WseaDirDeg:  compassDeg(fields[11]),
			Steepness:   steep,
			Raw:         line,
		}
		out = append(out, rec)
	}
	return out, scanner.Err()
}

func parseFloat(s string) *float64 {
	switch s {
	case "MM", "N/A", "":
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &v
}

func parseTS(y, mo, d, h, mi string) (time.Time, error) {
	yi, err := strconv.Atoi(y)
	if err != nil {
		return time.Time{}, err
	}
	moi, err := strconv.Atoi(mo)
	if err != nil {
		return time.Time{}, err
	}
	di, err := strconv.Atoi(d)
	if err != nil {
		return time.Time{}, err
	}
	hi, err := strconv.Atoi(h)
	if err != nil {
		return time.Time{}, err
	}
	mii, err := strconv.Atoi(mi)
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(yi, time.Month(moi), di, hi, mii, 0, 0, time.UTC), nil
}

var compassToDeg = map[string]float64{
	"N": 0, "NNE": 22.5, "NE": 45, "ENE": 67.5,
	"E": 90, "ESE": 112.5, "SE": 135, "SSE": 157.5,
	"S": 180, "SSW": 202.5, "SW": 225, "WSW": 247.5,
	"W": 270, "WNW": 292.5, "NW": 315, "NNW": 337.5,
}

func compassDeg(s string) *float64 {
	s = strings.ToUpper(strings.TrimSpace(s))
	v, ok := compassToDeg[s]
	if !ok {
		return nil
	}
	return &v
}
