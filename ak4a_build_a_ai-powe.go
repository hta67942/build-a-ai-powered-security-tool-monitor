package main

import (
	"time"
)

type Alert struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Severity  string    `json:"severity"`
	Message   string    `json:"message"`
}

type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Event     string    `json:"event"`
	UserID    string    `json:"user_id"`
	IP        string    `json:"ip"`
}

type AIModel struct {
	ID           string `json:"id"`
	ModelType    string `json:"model_type"`
	Accuracy     float64 `json:"accuracy"`
	TrainingData []LogEntry `json:"training_data"`
}

type SecurityTool struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Model      AIModel `json:"model"`
	Alerts     []Alert `json:"alerts"`
	LogEntries []LogEntry `json:"log_entries"`
}

type Monitor struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	SecurityTools []SecurityTool `json:"security_tools"`
}