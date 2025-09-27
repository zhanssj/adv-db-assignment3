package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

type LogEntry struct {
	Method      string `json:"method"`
	URL         string `json:"url"`
	IP          string `json:"ip"`
	TimeStamp   string `json:"timeStamp"`
	TimeSpentMs string `json:"timeSpentMs"`
}

func main() {
	inputPath := flag.String("input", "data/logs.csv", "Path to input CSV file")
	outputPath := flag.String("output", "data/logs.json", "Path to output JSON file")
	flag.Parse()

	file, err := os.Open(*inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening CSV file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	headers, err := reader.Read()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading CSV header: %v\n", err)
		os.Exit(1)
	}

	if len(headers) < 5 {
		fmt.Fprintln(os.Stderr, "CSV does not have the expected columns")
		os.Exit(1)
	}

	outFile, err := os.Create(*outputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating JSON file: %v\n", err)
		os.Exit(1)
	}
	defer outFile.Close()

	outFile.WriteString("[\n")

	first := true
	for {
		row, err := reader.Read()
		if err != nil {
			break // EOF or error
		}

		if len(row) != len(headers) {
			continue // skip malformed rows
		}

		entry := LogEntry{
			Method:      row[0],
			URL:         row[1],
			IP:          row[2],
			TimeStamp:   row[3],
			TimeSpentMs: row[4],
		}

		jsonEntry, err := json.MarshalIndent(entry, "  ", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error marshaling JSON: %v\n", err)
			continue
		}

		if !first {
			outFile.WriteString(",\n")
		}
		outFile.Write(jsonEntry)

		first = false
	}

	outFile.WriteString("\n]\n")

	fmt.Printf("Streaming conversion completed. Output saved to %s\n", *outputPath)
}
