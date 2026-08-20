package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

func writeTable(w io.Writer, results []Result) {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tSTATUS\tCODE\tLATENCY\tERROR")
	for _, result := range results {
		fmt.Fprintf(tw, "%s\t%s\t%d\t%dms\t%s\n", result.Name, strings.ToUpper(result.Status), result.Code, result.LatencyMS, result.Error)
	}
	tw.Flush()
}

func writeJSON(w io.Writer, results []Result) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(results)
}
