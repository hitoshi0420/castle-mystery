package server

import (
	"castle-mystery/internal/game"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os/exec"
	"runtime"
)

//go:embed web/*
var webFiles embed.FS

type FullState struct {
	Phase        string               `json:"phase"`
	Scenario     string               `json:"scenario"`
	ScenarioName string               `json:"scenarioName"`
	VictimName   string               `json:"victimName"`
	Characters   []game.CharacterData `json:"characters"`
	Locations    []game.LocationData  `json:"locations"`
	Clues        []game.ClueData      `json:"clues"`
	Notebook     []string             `json:"notebook"`
	Message      string               `json:"message"`
	DialogueText string               `json:"dialogueText,omitempty"`
	NewTopics    []string             `json:"newTopics,omitempty"`
	SearchResult string               `json:"searchResult,omitempty"`
	SearchClue   *game.ClueData       `json:"searchClue,omitempty"`
	Accused      string               `json:"accused"`
	Ending       string               `json:"ending,omitempty"`
	EndStory     string               `json:"endStory,omitempty"`
	Stats        interface{}          `json:"stats,omitempty"`
	Records      interface{}          `json:"records,omitempty"`
}

func Start(port int) error {
	webFS, _ := fs.Sub(webFiles, "web")
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(webFS)))

	mux.HandleFunc("/api/init", handleInit)
	mux.HandleFunc("/api/state", handleState)
	mux.HandleFunc("/api/dialogue", handleDialogue)
	mux.HandleFunc("/api/search", handleSearch)
	mux.HandleFunc("/api/accuse", handleAccuse)
	mux.HandleFunc("/api/stats", handleStats)
	mux.HandleFunc("/api/records", handleRecords)

	addr := fmt.Sprintf(":%d", port)
	go openBrowser(fmt.Sprintf("http://localhost%s", addr))
	fmt.Printf("游戏已启动，浏览器中打开 http://localhost%s\n", addr)
	return http.ListenAndServe(addr, mux)
}

func openBrowser(url string) {
	var err error
	switch runtime.GOOS {
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	default:
		err = exec.Command("xdg-open", url).Start()
	}
	if err != nil {
		fmt.Printf("请手动打开浏览器: %s\n", url)
	}
}

func handleInit(w http.ResponseWriter, r *http.Request) {
	gs := game.InitGame()
	scenario := game.GetScenario()
	sendState(w, gs, "案件开始。"+scenario.IntroText)
}

func handleState(w http.ResponseWriter, r *http.Request) {
	gs := game.GetState()
	sendState(w, gs, "")
}

func handleDialogue(w http.ResponseWriter, r *http.Request) {
	var req game.DialogueRequest
	json.NewDecoder(r.Body).Decode(&req)

	resp := game.ProcessDialogue(req.CharacterID, req.Topic)
	gs := game.GetState()

	msg := ""
	if len(resp.NewClues) > 0 {
		msg = fmt.Sprintf("🔍 发现 %d 条新线索！", len(resp.NewClues))
	}

	fs := buildFullState(gs, msg)
	fs.DialogueText = resp.Text
	fs.NewTopics = resp.NewTopics

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(fs)
}

func handleSearch(w http.ResponseWriter, r *http.Request) {
	var req game.SearchRequest
	json.NewDecoder(r.Body).Decode(&req)

	resp := game.SearchLocation(req.LocationID)
	gs := game.GetState()

	msg := ""
	if resp.NewClue != nil {
		msg = fmt.Sprintf("🔍 发现线索：【%s】", resp.NewClue.Name)
	}

	fs := buildFullState(gs, msg)
	fs.SearchResult = resp.Desc
	if resp.NewClue != nil {
		fs.SearchClue = resp.NewClue
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(fs)
}

func handleAccuse(w http.ResponseWriter, r *http.Request) {
	var req game.AccuseRequest
	json.NewDecoder(r.Body).Decode(&req)

	resp := game.MakeAccusation(req.CharacterID, req.EvidenceIDs)
	gs := game.GetState()

	fs := buildFullState(gs, "")
	fs.Ending = resp.Ending
	fs.EndStory = resp.Story
	fs.Accused = req.CharacterID
	fs.Stats = game.GetStats()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(fs)
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	stats := game.GetStats()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func handleRecords(w http.ResponseWriter, r *http.Request) {
	records := game.LoadRecords()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(records)
}

func sendState(w http.ResponseWriter, gs *game.GameState, msg string) {
	fs := buildFullState(gs, msg)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(fs)
}

func buildFullState(gs *game.GameState, msg string) FullState {
	scenario := game.GetScenario()

	// 获取死者名字
	victimName := "柳老爷"
	if scenario.VictimID == "chef" {
		victimName = "老王（厨师）"
	} else if scenario.VictimID == "carpenter" {
		victimName = "老赵（木匠）"
	}

	return FullState{
		Phase:        gs.Phase,
		Scenario:     scenario.ID,
		ScenarioName: scenario.Name,
		VictimName:   victimName,
		Characters:   game.GetCharacterData(),
		Locations:    game.GetLocationData(),
		Clues:        game.GetClueData(),
		Notebook:     gs.Notebook,
		Message:      msg,
	}
}
