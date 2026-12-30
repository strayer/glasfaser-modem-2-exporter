// Package status parses the ONT Status.json endpoint into a varid → varvalue map.
package status

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

type statusVar struct {
	VarType  string `json:"vartype"`
	VarID    string `json:"varid"`
	VarValue string `json:"varvalue"`
}

// Parse builds a varid -> varvalue map from the ONT status JSON array.
func Parse(r io.Reader) (map[string]string, error) {
	dec := json.NewDecoder(r)

	var vars []statusVar
	if err := dec.Decode(&vars); err != nil {
		return nil, err
	}

	// Reject anything after the status array (a second document or
	// trailing garbage) instead of silently ignoring it.
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, errors.New("unexpected trailing data after status array")
		}

		return nil, fmt.Errorf("unexpected trailing data after status array: %w", err)
	}

	out := make(map[string]string, len(vars))
	for _, v := range vars {
		if v.VarID == "" {
			continue
		}

		out[v.VarID] = v.VarValue
	}

	// An empty response (null, [], or only entries without a varid)
	// carries no status at all. Reporting it as a successful scrape
	// would publish zero-valued counters and gauges, so treat it as
	// a scrape error instead.
	if len(out) == 0 {
		return nil, errors.New("status response contains no variables")
	}

	return out, nil
}
