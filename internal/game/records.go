package game

import (
	"encoding/json"
	"os"
	"time"
)

const recordsFile = "castle_mystery_records.json"

type GameRecord struct {
	Time          time.Time `json:"time"`
	EndTime       time.Time `json:"endTime"`
	Scenario      string    `json:"scenario"`
	Killer        string    `json:"killer"`
	Accused       string    `json:"accused"`
	Correct       bool      `json:"correct"`
	EvidenceCount int       `json:"evidenceCount"`
	KeyCount      int       `json:"keyCount"`
	CluesFound    int       `json:"cluesFound"`
	Interactions  int       `json:"interactions"`
}

func SaveRecord(record GameRecord) {
	var records []GameRecord

	data, err := os.ReadFile(recordsFile)
	if err == nil {
		json.Unmarshal(data, &records)
	}

	records = append(records, record)

	// 最多保留50条
	if len(records) > 50 {
		records = records[len(records)-50:]
	}

	bytes, _ := json.MarshalIndent(records, "", "  ")
	os.WriteFile(recordsFile, bytes, 0644)
}

func LoadRecords() []GameRecord {
	var records []GameRecord
	data, err := os.ReadFile(recordsFile)
	if err != nil {
		return records
	}
	json.Unmarshal(data, &records)
	return records
}

func GetStats() map[string]interface{} {
	records := LoadRecords()
	total := len(records)
	correct := 0
	totalClues := 0
	totalInteractions := 0
	scenarioWins := make(map[string]int)

	for _, r := range records {
		if r.Correct {
			correct++
		}
		totalClues += r.CluesFound
		totalInteractions += r.Interactions
		scenarioWins[r.Scenario]++
	}

	winRate := 0
	if total > 0 {
		winRate = correct * 100 / total
	}

	avgClues := 0
	avgInteractions := 0
	if total > 0 {
		avgClues = totalClues / total
		avgInteractions = totalInteractions / total
	}

	return map[string]interface{}{
		"total":         total,
		"correct":       correct,
		"winRate":       winRate,
		"avgClues":      avgClues,
		"avgInteractions": avgInteractions,
		"scenarioWins":  scenarioWins,
		"records":       records,
	}
}
