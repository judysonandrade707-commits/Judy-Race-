package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Group string

const (
	National      Group = "Nacional"
	International Group = "Internacional"
)

var challenges = []string{"BEST LOOK", "ROAST", "TALENT SHOW", "DESAFIO DO DRINK"}
var judgeChallenges = challenges[:3]
var lipSyncChallenges = challenges[:]
var judgeNames = []string{"Diego", "Sante", "Pamela", "Geórgia"}

func judgeDisplayName(index int) string {
	if index >= 0 && index < len(judgeNames) {
		return judgeNames[index]
	}
	return fmt.Sprintf("Jurado %d", index+1)
}

type Drag struct {
	ID            int                           `json:"id"`
	Name          string                        `json:"name"`
	Group         Group                         `json:"group"`
	Photo         string                        `json:"photo"`
	Scores        map[string]float64            `json:"scores"`
	JudgeScores   map[string]map[string]float64 `json:"judge_scores,omitempty"`
	Ranking       []string                      `json:"ranking,omitempty"`
	AccessToken   string                        `json:"access_token,omitempty"`
	Eliminated    bool                          `json:"eliminated,omitempty"`
	LalaPoints    int                           `json:"-"`
	LipSyncPoints int                           `json:"-"`
}
type MarketingPair struct {
	NationalID      int                `json:"national_id"`
	InternationalID int                `json:"international_id"`
	JudgeScores     map[string]float64 `json:"judge_scores,omitempty"`
}
type Store struct {
	NextID               int                       `json:"next_id"`
	Drags                []Drag                    `json:"drags"`
	Songs                map[Group][]string        `json:"songs"`
	JudgeTokens          []string                  `json:"judge_tokens,omitempty"`
	LipSyncSongs         map[string]string         `json:"lipsync_songs,omitempty"`
	MarketingPairs       []MarketingPair           `json:"marketing_pairs,omitempty"`
	LalaVotes            map[string]map[string]int `json:"lalaparuza_votes,omitempty"`
	LalaTiebreaks        map[string]int            `json:"lalaparuza_tiebreaks,omitempty"`
	LalaBracketFinalists map[Group]int             `json:"lalaparuza_bracket_finalists,omitempty"`
	LalaBracketRunnersUp map[Group]int             `json:"lalaparuza_bracket_runners_up,omitempty"`
	LalaFinalVotes       map[string]int            `json:"lalaparuza_final_votes,omitempty"`
	LalaFinalTiebreak    int                       `json:"lalaparuza_final_tiebreak,omitempty"`
	LalaFinalSong        string                    `json:"lalaparuza_final_song,omitempty"`
	LalaThirdVotes       map[string]int            `json:"lalaparuza_third_votes,omitempty"`
	LalaThirdTiebreak    int                       `json:"lalaparuza_third_tiebreak,omitempty"`
	LalaThirdSong        string                    `json:"lalaparuza_third_song,omitempty"`
}
type Battle struct {
	Key            string
	Group          Group
	RoundNo        int
	A, B           Drag
	Song           string
	RankA, RankB   int
	VotesA, VotesB int
	WinnerID       int
	VoteCount      int
	PendingTie     bool
}
type Round struct {
	Number  int
	Battles []Battle
}
type GroupView struct {
	Name                                            Group
	Songs                                           []string
	Drags, Top4, Finalists, Eliminated, LalaLeaders []Drag
	LalaSecondLeaders                               []Drag
	RankingComplete                                 bool
	LalaBracketComplete                             bool
	LalaNeedsTiebreak                               bool
	LalaNeedsSecondTiebreak                         bool
	LalaWinnerID                                    int
	LalaSecondID                                    int
	Rounds                                          []Round
}
type DragScoreView struct {
	Name   string
	Score  float64
	Votes  int
	Winner bool
}
type ChallengeResult struct {
	Name      string
	Group     Group
	Song      string
	Kind      string
	Scores    []DragScoreView
	Complete  bool
	FullWidth bool
}
type ChallengeBlock struct {
	Name    string
	Results []ChallengeResult
}
type PairOption struct {
	ID    int
	Name  string
	Score float64
}
type MarketingPairRow struct {
	Index                int
	NationalID           int
	InternationalID      int
	NationalOptions      []PairOption
	InternationalOptions []PairOption
}
type CompetitionScoreView struct {
	Name       string
	Group      Group
	Points     int
	Winner     bool
	Eliminated bool
}
type LalaScoreView struct {
	Name     string
	Group    Group
	Points   int
	Finalist bool
	RunnerUp bool
}
type PageData struct {
	Challenges                      []string
	Groups                          []GroupView
	JudgeTokens                     []string
	LipSyncSongs                    map[string]string
	LalaFinalSong                   string
	LalaThirdSong                   string
	ChallengeBlocks                 []ChallengeBlock
	CompetitionScores               []CompetitionScoreView
	CompetitionComplete             bool
	MarketingPairRows               []MarketingPairRow
	EliminationReady                bool
	EliminationsComplete            bool
	NationalEliminatedID            int
	InternationalEliminatedID       int
	NationalEliminationOptions      []PairOption
	InternationalEliminationOptions []PairOption
	LalaComplete                    bool
	LalaBracketTie                  bool
	LalaRunnerUpTie                 bool
	LalaScores                      []LalaScoreView
	LalaFinalists                   []Drag
	LalaFinalVotesA                 int
	LalaFinalVotesB                 int
	LalaFinalVoteCount              int
	LalaFinalTie                    bool
	LalaChampion                    *Drag
	LalaThirdPlaceFinalists         []Drag
	LalaThirdVotesA                 int
	LalaThirdVotesB                 int
	LalaThirdVoteCount              int
	LalaThirdTie                    bool
	LalaThirdPlace                  *Drag
	Message                         string
}
type RankingData struct {
	Group Group
	Songs []string
	Drag  Drag
}
type JudgePairView struct {
	Key      string
	Name     string
	Score    float64
	HasScore bool
}
type JudgeScoreForm struct {
	Title     string
	Category  string
	Song      string
	Group     Group
	Drags     []Drag
	Pairs     []JudgePairView
	IsDuel    bool
	FullWidth bool
}
type JudgeLalaBattle struct {
	Battle Battle
	MyVote int
}
type JudgePageData struct {
	Number        int
	Name          string
	Token         string
	JudgeKey      string
	Forms         []JudgeScoreForm
	LipSyncReady  bool
	LalaReady     bool
	LalaBattles   []JudgeLalaBattle
	LalaFinalSong string
	LalaFinalists []Drag
	MyFinalVote   int
	LalaThirdSong string
	LalaThirds    []Drag
	MyThirdVote   int
}
type App struct {
	mu    sync.RWMutex
	store Store
	tmpl  *template.Template
}

func defaultSongs() map[Group][]string {
	return map[Group][]string{National: {"Música Nacional 1", "Música Nacional 2", "Música Nacional 3", "Música Nacional 4", "Música Nacional 5", "Música Nacional 6"}, International: {"Música Internacional 1", "Música Internacional 2", "Música Internacional 3", "Música Internacional 4", "Música Internacional 5", "Música Internacional 6"}}
}
func score(d Drag, challenge string) float64 {
	entries := d.JudgeScores[challenge]
	if len(entries) == 0 {
		return 0
	}
	var sum float64
	for _, v := range entries {
		sum += v
	}
	return sum / float64(len(entries))
}
func total(d Drag) float64 {
	var v float64
	for _, c := range challenges {
		v += score(d, c)
	}
	return v
}
func rank(d Drag, song string) int {
	for i, s := range d.Ranking {
		if s == song {
			return i + 1
		}
	}
	return 99
}
func findDrag(drags []Drag, id int) *Drag {
	for i := range drags {
		if drags[i].ID == id {
			return &drags[i]
		}
	}
	return nil
}
func groupIndex(groups []GroupView, group Group) int {
	for i := range groups {
		if groups[i].Name == group {
			return i
		}
	}
	return -1
}
func marketingPairCapacity(store Store) int {
	national, international := 0, 0
	for _, d := range store.Drags {
		if d.Group == National {
			national++
		}
		if d.Group == International {
			international++
		}
	}
	if national != international {
		return 0
	}
	return national
}
func marketingPairsConfigured(store Store) bool {
	if marketingPairCapacity(store) == 0 || len(store.MarketingPairs) != marketingPairCapacity(store) {
		return false
	}
	usedNational, usedInternational := map[int]bool{}, map[int]bool{}
	for _, pair := range store.MarketingPairs {
		national, international := findDrag(store.Drags, pair.NationalID), findDrag(store.Drags, pair.InternationalID)
		if national == nil || international == nil || national.Group != National || international.Group != International || usedNational[pair.NationalID] || usedInternational[pair.InternationalID] {
			return false
		}
		usedNational[pair.NationalID] = true
		usedInternational[pair.InternationalID] = true
	}
	return true
}
func marketingPairKey(pair MarketingPair) string {
	return fmt.Sprintf("%d-%d", pair.NationalID, pair.InternationalID)
}
func marketingPairAverage(pair MarketingPair) float64 {
	var sum float64
	for _, value := range pair.JudgeScores {
		sum += value
	}
	if len(pair.JudgeScores) == 0 {
		return 0
	}
	return sum / float64(len(pair.JudgeScores))
}
func topMarketingPair(store Store) (*MarketingPair, bool) {
	if !marketingPairsConfigured(store) {
		return nil, false
	}
	pairs := append([]MarketingPair(nil), store.MarketingPairs...)
	for _, pair := range pairs {
		if len(pair.JudgeScores) < 4 || findDrag(store.Drags, pair.NationalID) == nil || findDrag(store.Drags, pair.InternationalID) == nil {
			return nil, false
		}
	}
	sort.SliceStable(pairs, func(i, j int) bool {
		a, b := marketingPairAverage(pairs[i]), marketingPairAverage(pairs[j])
		if a == b {
			if pairs[i].NationalID == pairs[j].NationalID {
				return pairs[i].InternationalID < pairs[j].InternationalID
			}
			return pairs[i].NationalID < pairs[j].NationalID
		}
		return a > b
	})
	return &pairs[0], true
}
func drinkChallengeComplete(store Store) bool {
	winner, ready := topMarketingPair(store)
	if !ready {
		return false
	}
	key := "LIPSYNC:" + challenges[3]
	for _, id := range []int{winner.NationalID, winner.InternationalID} {
		d := findDrag(store.Drags, id)
		if d == nil || len(d.JudgeScores[key]) < 4 {
			return false
		}
	}
	return true
}
func allChallengesComplete(store Store) bool {
	for index, challenge := range judgeChallenges {
		count := 1
		if index == 2 {
			count = 2
		}
		qualifiers := map[Group][]Drag{}
		for _, group := range []Group{National, International} {
			top, ready := challengeTop(dragsForGroup(store.Drags, group), challenge, count)
			if !ready {
				return false
			}
			qualifiers[group] = top
		}
		key := "LIPSYNC:" + challenge
		if count == 2 {
			for _, group := range []Group{National, International} {
				for _, d := range qualifiers[group] {
					if len(d.JudgeScores[key]) < 4 {
						return false
					}
				}
			}
		} else {
			for _, group := range []Group{National, International} {
				d := qualifiers[group][0]
				if len(d.JudgeScores[key]) < 4 {
					return false
				}
			}
		}
	}
	return drinkChallengeComplete(store)
}
func dragsForGroup(drags []Drag, group Group) []Drag {
	result := []Drag{}
	for _, d := range drags {
		if d.Group == group {
			result = append(result, d)
		}
	}
	return result
}
func clearLalaVotes(store *Store) {
	store.LalaVotes = map[string]map[string]int{}
	store.LalaTiebreaks = map[string]int{}
	store.LalaBracketFinalists = map[Group]int{}
	store.LalaBracketRunnersUp = map[Group]int{}
	store.LalaFinalVotes = map[string]int{}
	store.LalaFinalTiebreak = 0
	store.LalaThirdVotes = map[string]int{}
	store.LalaThirdTiebreak = 0
}
func buildLalaRounds(store Store, group Group) ([]Round, bool) {
	if !eliminationsComplete(store) {
		return nil, false
	}
	active := []Drag{}
	for _, d := range store.Drags {
		if d.Group == group && !d.Eliminated {
			active = append(active, d)
		}
	}
	if len(active) != 4 || len(store.Songs[group]) != 6 {
		return nil, false
	}
	for _, d := range active {
		if len(d.Ranking) != 6 {
			return nil, false
		}
	}
	sort.SliceStable(active, func(i, j int) bool {
		if total(active[i]) == total(active[j]) {
			return active[i].ID < active[j].ID
		}
		return total(active[i]) > total(active[j])
	})
	return generateAllRounds(active, store.Songs[group]), true
}
func resolveLalaRounds(rounds []Round, group Group, store Store) ([]Round, bool) {
	complete := true
	for ri := range rounds {
		for bi := range rounds[ri].Battles {
			battle := &rounds[ri].Battles[bi]
			battle.Group = group
			votes := store.LalaVotes[battle.Key]
			battle.VoteCount = len(votes)
			for _, winner := range votes {
				if winner == battle.A.ID {
					battle.VotesA++
				}
				if winner == battle.B.ID {
					battle.VotesB++
				}
			}
			if len(votes) < 4 {
				complete = false
				continue
			}
			if battle.VotesA > battle.VotesB {
				battle.WinnerID = battle.A.ID
			} else if battle.VotesB > battle.VotesA {
				battle.WinnerID = battle.B.ID
			} else {
				battle.WinnerID = store.LalaTiebreaks[battle.Key]
				if battle.WinnerID != battle.A.ID && battle.WinnerID != battle.B.ID {
					battle.PendingTie = true
					complete = false
				}
			}
		}
	}
	return rounds, complete
}
func lalaBracketResult(store Store, group Group) (rounds []Round, leaders []Drag, winner *Drag, ready, complete, needsTiebreak bool) {
	rounds, ready = buildLalaRounds(store, group)
	if !ready {
		return
	}
	rounds, complete = resolveLalaRounds(rounds, group, store)
	if !complete {
		return
	}
	points := map[int]int{}
	for _, round := range rounds {
		for _, battle := range round.Battles {
			if battle.WinnerID != 0 {
				points[battle.WinnerID]++
			}
		}
	}
	active := []Drag{}
	for _, d := range store.Drags {
		if d.Group == group && !d.Eliminated {
			d.LalaPoints = points[d.ID]
			active = append(active, d)
		}
	}
	sort.SliceStable(active, func(i, j int) bool {
		if active[i].LalaPoints == active[j].LalaPoints {
			if total(active[i]) == total(active[j]) {
				return active[i].ID < active[j].ID
			}
			return total(active[i]) > total(active[j])
		}
		return active[i].LalaPoints > active[j].LalaPoints
	})
	if len(active) == 0 {
		return
	}
	maxPoints := active[0].LalaPoints
	for _, d := range active {
		if d.LalaPoints != maxPoints {
			break
		}
		leaders = append(leaders, d)
	}
	if len(leaders) == 1 {
		winner = findDrag(store.Drags, leaders[0].ID)
		return
	}
	chosen := store.LalaBracketFinalists[group]
	for _, d := range leaders {
		if d.ID == chosen {
			winner = findDrag(store.Drags, chosen)
			return
		}
	}
	needsTiebreak = true
	return
}
func lalaFinalists(store Store) ([]Drag, bool) {
	finalists := make([]Drag, 0, 2)
	for _, group := range []Group{National, International} {
		_, _, winner, _, complete, _ := lalaBracketResult(store, group)
		if !complete || winner == nil {
			return nil, false
		}
		finalists = append(finalists, *winner)
	}
	return finalists, true
}
func lalaBracketSecondPlace(store Store, group Group) (leaders []Drag, winner *Drag, ready, needsTiebreak bool) {
	rounds, _, firstPlace, bracketReady, bracketComplete, _ := lalaBracketResult(store, group)
	if !bracketReady || !bracketComplete || firstPlace == nil {
		return nil, nil, false, false
	}
	points := map[int]int{}
	for _, round := range rounds {
		for _, battle := range round.Battles {
			if battle.WinnerID != 0 {
				points[battle.WinnerID]++
			}
		}
	}
	active := []Drag{}
	for _, drag := range store.Drags {
		if drag.Group == group && !drag.Eliminated && drag.ID != firstPlace.ID {
			drag.LalaPoints = points[drag.ID]
			active = append(active, drag)
		}
	}
	if len(active) == 0 {
		return nil, nil, false, false
	}
	sort.SliceStable(active, func(i, j int) bool { return active[i].LalaPoints > active[j].LalaPoints })
	for _, drag := range active {
		if drag.LalaPoints != active[0].LalaPoints {
			break
		}
		leaders = append(leaders, drag)
	}
	if len(leaders) == 1 {
		return leaders, findDrag(store.Drags, leaders[0].ID), true, false
	}
	if selected := store.LalaBracketRunnersUp[group]; selected != 0 {
		for _, drag := range leaders {
			if drag.ID == selected {
				return leaders, findDrag(store.Drags, selected), true, false
			}
		}
	}
	return leaders, nil, true, true
}
func lalaThirdPlaceFinalists(store Store) ([]Drag, bool) {
	finalists := make([]Drag, 0, 2)
	for _, group := range []Group{National, International} {
		_, runnerUp, ready, _ := lalaBracketSecondPlace(store, group)
		if !ready || runnerUp == nil {
			return nil, false
		}
		finalists = append(finalists, *runnerUp)
	}
	return finalists, true
}
func lalaChampionFromStore(store Store) (*Drag, bool) {
	finalists, ready := lalaFinalists(store)
	if !ready || len(store.LalaFinalVotes) != 4 {
		return nil, false
	}
	votesA, votesB := 0, 0
	for _, vote := range store.LalaFinalVotes {
		if vote == finalists[0].ID {
			votesA++
		}
		if vote == finalists[1].ID {
			votesB++
		}
	}
	if votesA > votesB {
		return &finalists[0], true
	}
	if votesB > votesA {
		return &finalists[1], true
	}
	if store.LalaFinalTiebreak == finalists[0].ID {
		return &finalists[0], true
	}
	if store.LalaFinalTiebreak == finalists[1].ID {
		return &finalists[1], true
	}
	return nil, false
}
func eliminationsComplete(store Store) bool {
	for _, group := range []Group{National, International} {
		count, eliminated := 0, 0
		for _, d := range store.Drags {
			if d.Group == group {
				count++
				if d.Eliminated {
					eliminated++
				}
			}
		}
		if count != 5 || eliminated != 1 {
			return false
		}
	}
	return true
}
func eliminationsCanBeRecorded(store Store) bool {
	return allChallengesComplete(store) && len(eliminationOptions(store.Drags, National)) == 5 && len(eliminationOptions(store.Drags, International)) == 5
}
func eliminationOptions(drags []Drag, group Group) []PairOption {
	options := []PairOption{}
	for _, d := range drags {
		if d.Group == group {
			options = append(options, PairOption{ID: d.ID, Name: d.Name, Score: total(d)})
		}
	}
	sort.SliceStable(options, func(i, j int) bool {
		if options[i].Score == options[j].Score {
			return options[i].ID < options[j].ID
		}
		return options[i].Score < options[j].Score
	})
	return options
}
func marketingPairRows(store Store) []MarketingPairRow {
	var national, international []PairOption
	for _, d := range store.Drags {
		if d.Group == National {
			national = append(national, PairOption{ID: d.ID, Name: d.Name})
		}
		if d.Group == International {
			international = append(international, PairOption{ID: d.ID, Name: d.Name})
		}
	}
	count := len(national)
	if len(international) < count {
		count = len(international)
	}
	rows := make([]MarketingPairRow, count)
	for i := range rows {
		rows[i] = MarketingPairRow{Index: i + 1, NationalOptions: national, InternationalOptions: international}
		if i < len(store.MarketingPairs) {
			rows[i].NationalID = store.MarketingPairs[i].NationalID
			rows[i].InternationalID = store.MarketingPairs[i].InternationalID
		}
	}
	return rows
}

func main() {
	_ = os.MkdirAll("data/uploads", 0755)
	funcs := template.FuncMap{"total": total, "score": score, "rank": rank, "inc": func(i int) int { return i + 1 }, "judgeName": judgeDisplayName, "seq6": func() []int { return []int{1, 2, 3, 4, 5, 6} }}
	t := template.Must(template.New("index.html").Funcs(funcs).ParseFiles("templates/index.html", "templates/ranking.html", "templates/judges.html"))
	app := &App{tmpl: t}
	app.load()
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("data/uploads"))))
	http.HandleFunc("/", app.admin(app.home))
	http.HandleFunc("/drags/add-batch", app.admin(app.addDragsBatch))
	http.HandleFunc("/drag/add", app.admin(app.addDrag))
	http.HandleFunc("/drag/update", app.admin(app.updateDrag))
	http.HandleFunc("/drag/delete", app.admin(app.deleteDrag))
	http.HandleFunc("/songs/update", app.admin(app.updateSongs))
	http.HandleFunc("/lipsync/songs", app.admin(app.updateLipSyncSongs))
	http.HandleFunc("/marketing/pairs", app.admin(app.updateMarketingPairs))
	http.HandleFunc("/eliminations/save", app.admin(app.saveEliminations))
	http.HandleFunc("/lalaparuza/tiebreak", app.admin(app.saveLalaTiebreak))
	http.HandleFunc("/lalaparuza/finalistas", app.admin(app.saveLalaFinalists))
	http.HandleFunc("/lalaparuza/song", app.admin(app.saveLalaFinalSong))
	http.HandleFunc("/lalaparuza/final-tiebreak", app.admin(app.saveLalaFinalTiebreak))
	http.HandleFunc("/lalaparuza/vice-lideres", app.admin(app.saveLalaRunnersUp))
	http.HandleFunc("/lalaparuza/third-song", app.admin(app.saveLalaThirdSong))
	http.HandleFunc("/lalaparuza/third-tiebreak", app.admin(app.saveLalaThirdTiebreak))
	http.HandleFunc("/ranking", app.rankingPage)
	http.HandleFunc("/ranking/save", app.saveRanking)
	http.HandleFunc("/jurado", app.judgePage)
	http.HandleFunc("/jurado/salvar", app.saveJudgeScores)
	http.HandleFunc("/jurado/lalaparuza/salvar", app.saveLalaVotes)
	http.HandleFunc("/jurado/lalaparuza/final-vote", app.saveLalaFinalVote)
	http.HandleFunc("/jurado/lalaparuza/third-vote", app.saveLalaThirdVote)
	log.Println("Judy Race disponível em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
func (a *App) load() {
	b, e := os.ReadFile("data/store.json")
	if e == nil {
		_ = json.Unmarshal(b, &a.store)
	}
	if a.store.NextID == 0 {
		a.store.NextID = 1
	}
	if a.store.Songs == nil {
		a.store.Songs = defaultSongs()
	}
	defaults := defaultSongs()
	for _, g := range []Group{National, International} {
		if len(a.store.Songs[g]) != 6 {
			a.store.Songs[g] = defaults[g]
		}
	}
	if a.store.LipSyncSongs == nil {
		a.store.LipSyncSongs = map[string]string{}
	}
	if strings.TrimSpace(a.store.LalaFinalSong) == "" {
		a.store.LalaFinalSong = "Música da final da LaLaPaRUza"
	}
	if strings.TrimSpace(a.store.LalaThirdSong) == "" {
		a.store.LalaThirdSong = "Música da disputa pelo terceiro lugar"
	}
	for _, category := range lipSyncChallenges {
		if strings.TrimSpace(a.store.LipSyncSongs[category]) == "" {
			a.store.LipSyncSongs[category] = "Música de Lipsync · " + category
		}
	}
	for i := range a.store.Drags {
		if a.store.Drags[i].Scores == nil {
			a.store.Drags[i].Scores = map[string]float64{}
		}
		if a.store.Drags[i].AccessToken == "" {
			a.store.Drags[i].AccessToken = newAccessToken()
		}
		if a.store.Drags[i].JudgeScores == nil {
			a.store.Drags[i].JudgeScores = map[string]map[string]float64{}
		}
	}
	for len(a.store.JudgeTokens) < 4 {
		a.store.JudgeTokens = append(a.store.JudgeTokens, newAccessToken())
	}
	a.save()
}
func (a *App) save() {
	b, _ := json.MarshalIndent(a.store, "", "  ")
	_ = os.WriteFile("data/store.json", b, 0644)
}
func newAccessToken() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		log.Fatal("não foi possível gerar código individual: ", err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
func (a *App) admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		expected := os.Getenv("JUDY_ADMIN_PASSWORD")
		if expected == "" {
			http.Error(w, "Configure JUDY_ADMIN_PASSWORD no ambiente do servidor.", http.StatusServiceUnavailable)
			return
		}
		_, password, ok := r.BasicAuth()
		if !ok || subtle.ConstantTimeCompare([]byte(password), []byte(expected)) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="Judy Race admin", charset="UTF-8"`)
			http.Error(w, "Acesso restrito à equipe.", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}
func redirect(w http.ResponseWriter, r *http.Request, msg, anchor string) {
	http.Redirect(w, r, "/?msg="+strings.ReplaceAll(msg, " ", "+")+anchor, http.StatusSeeOther)
}
func (a *App) home(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	data := PageData{Challenges: lipSyncChallenges, JudgeTokens: append([]string(nil), a.store.JudgeTokens...), LipSyncSongs: a.store.LipSyncSongs, MarketingPairRows: marketingPairRows(a.store), LalaFinalSong: a.store.LalaFinalSong, LalaThirdSong: a.store.LalaThirdSong, Message: r.URL.Query().Get("msg")}
	data.EliminationReady = eliminationsCanBeRecorded(a.store)
	data.EliminationsComplete = eliminationsComplete(a.store)
	data.LalaComplete = data.EliminationsComplete
	data.NationalEliminationOptions = eliminationOptions(a.store.Drags, National)
	data.InternationalEliminationOptions = eliminationOptions(a.store.Drags, International)
	for _, d := range a.store.Drags {
		if d.Eliminated && d.Group == National {
			data.NationalEliminatedID = d.ID
		}
		if d.Eliminated && d.Group == International {
			data.InternationalEliminatedID = d.ID
		}
	}
	groupDrags := map[Group][]Drag{}
	for _, g := range []Group{National, International} {
		for _, d := range a.store.Drags {
			if d.Group == g {
				d.LipSyncPoints = 0
				d.LalaPoints = 0
				groupDrags[g] = append(groupDrags[g], d)
			}
		}
	}
	data.CompetitionComplete = true
	for _, challenge := range judgeChallenges {
		block := ChallengeBlock{Name: challenge}
		qualifiers := map[Group][]Drag{}
		readyByGroup := map[Group]bool{}
		advanceCount := 1
		if challenge == judgeChallenges[2] {
			advanceCount = 2
		}
		for _, group := range []Group{National, International} {
			advancing, complete := challengeTop(groupDrags[group], challenge, advanceCount)
			qualifiers[group] = advancing
			readyByGroup[group] = complete
			result := ChallengeResult{Name: challenge, Group: group, Kind: "challenge", Complete: complete}
			for _, d := range groupDrags[group] {
				result.Scores = append(result.Scores, DragScoreView{Name: d.Name, Score: score(d, challenge), Votes: len(d.JudgeScores[challenge]), Winner: complete && containsDrag(advancing, d.ID)})
			}
			block.Results = append(block.Results, result)
		}
		lipKey := "LIPSYNC:" + challenge
		if advanceCount == 2 {
			for _, group := range []Group{National, International} {
				pair := qualifiers[group]
				if !readyByGroup[group] {
					pair = nil
				}
				lip, winnerID := makeLipSyncResult(pair, lipKey, "Lipsync · "+challenge, a.store.LipSyncSongs[challenge], group)
				block.Results = append(block.Results, lip)
				if winnerID != 0 {
					for i := range groupDrags[group] {
						if groupDrags[group][i].ID == winnerID {
							groupDrags[group][i].LipSyncPoints++
						}
					}
				}
				if !lip.Complete {
					data.CompetitionComplete = false
				}
			}
		} else {
			pair := append(append([]Drag{}, qualifiers[National]...), qualifiers[International]...)
			if !readyByGroup[National] || !readyByGroup[International] {
				pair = nil
			}
			lip, winnerID := makeLipSyncResult(pair, lipKey, "Lipsync · "+challenge, a.store.LipSyncSongs[challenge], Group("Duelo"))
			lip.FullWidth = true
			block.Results = append(block.Results, lip)
			if winnerID != 0 {
				for _, group := range []Group{National, International} {
					for i := range groupDrags[group] {
						if groupDrags[group][i].ID == winnerID {
							groupDrags[group][i].LipSyncPoints++
						}
					}
				}
			}
			if !lip.Complete {
				data.CompetitionComplete = false
			}
		}
		data.ChallengeBlocks = append(data.ChallengeBlocks, block)
	}
	marketingBlock := ChallengeBlock{Name: challenges[3]}
	marketingResult := ChallengeResult{Name: challenges[3], Group: Group("Duplas"), Kind: "challenge", FullWidth: true}
	pairScores := make([]struct {
		pair  MarketingPair
		score float64
		votes int
	}, 0, len(a.store.MarketingPairs))
	marketingComplete := marketingPairsConfigured(a.store)
	for _, pair := range a.store.MarketingPairs {
		votes := len(pair.JudgeScores)
		if votes < 4 {
			marketingComplete = false
		}
		if findDrag(a.store.Drags, pair.NationalID) == nil || findDrag(a.store.Drags, pair.InternationalID) == nil {
			marketingComplete = false
		}
		var sum float64
		for _, value := range pair.JudgeScores {
			sum += value
		}
		average := 0.0
		if votes > 0 {
			average = sum / float64(votes)
		}
		pairScores = append(pairScores, struct {
			pair  MarketingPair
			score float64
			votes int
		}{pair, average, votes})
	}
	sort.SliceStable(pairScores, func(i, j int) bool {
		if pairScores[i].score == pairScores[j].score {
			if pairScores[i].pair.NationalID == pairScores[j].pair.NationalID {
				return pairScores[i].pair.InternationalID < pairScores[j].pair.InternationalID
			}
			return pairScores[i].pair.NationalID < pairScores[j].pair.NationalID
		}
		return pairScores[i].score > pairScores[j].score
	})
	marketingResult.Complete = marketingComplete
	var winningPair *MarketingPair
	for i, item := range pairScores {
		national, international := findDrag(a.store.Drags, item.pair.NationalID), findDrag(a.store.Drags, item.pair.InternationalID)
		if national == nil || international == nil {
			marketingResult.Complete = false
			continue
		}
		isWinner := marketingComplete && i == 0
		if isWinner {
			copyPair := item.pair
			winningPair = &copyPair
		}
		marketingResult.Scores = append(marketingResult.Scores, DragScoreView{Name: national.Name + " + " + international.Name, Score: item.score, Votes: item.votes, Winner: isWinner})
	}
	if len(marketingResult.Scores) == 0 {
		marketingResult.Complete = false
	}
	marketingBlock.Results = append(marketingBlock.Results, marketingResult)
	marketingKey := "LIPSYNC:" + challenges[3]
	var marketingContestants []Drag
	if winningPair != nil {
		marketingContestants = []Drag{*findDrag(a.store.Drags, winningPair.NationalID), *findDrag(a.store.Drags, winningPair.InternationalID)}
	}
	marketingLip, winnerID := makeLipSyncResult(marketingContestants, marketingKey, "Lipsync · "+challenges[3], a.store.LipSyncSongs[challenges[3]], Group("Dupla vencedora"))
	marketingLip.FullWidth = true
	marketingBlock.Results = append(marketingBlock.Results, marketingLip)
	if winnerID != 0 {
		for _, g := range []Group{National, International} {
			for i := range groupDrags[g] {
				if groupDrags[g][i].ID == winnerID {
					groupDrags[g][i].LipSyncPoints++
				}
			}
		}
	}
	if !marketingLip.Complete {
		data.CompetitionComplete = false
	}
	data.ChallengeBlocks = append(data.ChallengeBlocks, marketingBlock)
	maxPoints := -1
	for _, g := range []Group{National, International} {
		for _, d := range groupDrags[g] {
			if !d.Eliminated && d.LipSyncPoints > maxPoints {
				maxPoints = d.LipSyncPoints
			}
		}
	}
	for _, g := range []Group{National, International} {
		drags := append([]Drag(nil), groupDrags[g]...)
		for _, d := range drags {
			data.CompetitionScores = append(data.CompetitionScores, CompetitionScoreView{Name: d.Name, Group: g, Points: d.LipSyncPoints, Winner: data.CompetitionComplete && !d.Eliminated && d.LipSyncPoints == maxPoints, Eliminated: d.Eliminated})
		}
		sort.SliceStable(drags, func(i, j int) bool {
			if total(drags[i]) == total(drags[j]) {
				return drags[i].ID < drags[j].ID
			}
			return total(drags[i]) > total(drags[j])
		})
		active, eliminated := []Drag{}, []Drag{}
		for _, d := range drags {
			if d.Eliminated {
				eliminated = append(eliminated, d)
			} else {
				active = append(active, d)
			}
		}
		top := []Drag{}
		if data.EliminationsComplete && len(active) == 4 {
			top = append(top, active...)
		}
		gv := GroupView{Name: g, Songs: append([]string(nil), a.store.Songs[g]...), Drags: drags, Top4: top, Eliminated: eliminated}
		rounds, leaders, lalaWinner, rankingReady, battlesComplete, needsTiebreak := lalaBracketResult(a.store, g)
		gv.RankingComplete = rankingReady
		gv.Rounds = rounds
		gv.LalaLeaders = leaders
		gv.LalaBracketComplete = battlesComplete
		gv.LalaNeedsTiebreak = needsTiebreak
		secondLeaders, secondPlace, _, needsSecondTiebreak := lalaBracketSecondPlace(a.store, g)
		gv.LalaSecondLeaders = secondLeaders
		gv.LalaNeedsSecondTiebreak = needsSecondTiebreak
		if secondPlace != nil {
			gv.LalaSecondID = secondPlace.ID
		}
		if needsSecondTiebreak && battlesComplete && lalaWinner != nil {
			data.LalaRunnerUpTie = true
		}
		if needsTiebreak {
			data.LalaBracketTie = true
		}
		if lalaWinner != nil {
			gv.LalaWinnerID = lalaWinner.ID
			gv.Finalists = []Drag{*lalaWinner}
		}
		if !rankingReady || !battlesComplete {
			data.LalaComplete = false
		}
		for _, round := range rounds {
			for _, battle := range round.Battles {
				if battle.WinnerID == 0 {
					continue
				}
				for i := range groupDrags[g] {
					if groupDrags[g][i].ID == battle.WinnerID {
						groupDrags[g][i].LalaPoints++
					}
				}
			}
		}
		data.Groups = append(data.Groups, gv)
	}
	for _, g := range []Group{National, International} {
		for _, d := range groupDrags[g] {
			if !d.Eliminated {
				groupView := data.Groups[groupIndex(data.Groups, g)]
				data.LalaScores = append(data.LalaScores, LalaScoreView{Name: d.Name, Group: g, Points: d.LalaPoints, Finalist: groupView.LalaWinnerID == d.ID, RunnerUp: groupView.LalaSecondID == d.ID})
			}
		}
	}
	sort.SliceStable(data.LalaScores, func(i, j int) bool {
		if data.LalaScores[i].Points == data.LalaScores[j].Points {
			if data.LalaScores[i].Group == data.LalaScores[j].Group {
				return data.LalaScores[i].Name < data.LalaScores[j].Name
			}
			return data.LalaScores[i].Group < data.LalaScores[j].Group
		}
		return data.LalaScores[i].Points > data.LalaScores[j].Points
	})
	if finalists, ready := lalaFinalists(a.store); ready {
		data.LalaFinalists = finalists
		for _, id := range a.store.LalaFinalVotes {
			if id == finalists[0].ID {
				data.LalaFinalVotesA++
			}
			if id == finalists[1].ID {
				data.LalaFinalVotesB++
			}
		}
		data.LalaFinalVoteCount = len(a.store.LalaFinalVotes)
		if data.LalaFinalVoteCount >= 4 {
			if data.LalaFinalVotesA > data.LalaFinalVotesB {
				data.LalaChampion = &finalists[0]
			} else if data.LalaFinalVotesB > data.LalaFinalVotesA {
				data.LalaChampion = &finalists[1]
			} else {
				data.LalaFinalTie = true
				if a.store.LalaFinalTiebreak == finalists[0].ID {
					data.LalaChampion = &finalists[0]
					data.LalaFinalTie = false
				}
				if a.store.LalaFinalTiebreak == finalists[1].ID {
					data.LalaChampion = &finalists[1]
					data.LalaFinalTie = false
				}
			}
		}
	}
	if thirdPlaceFinalists, ready := lalaThirdPlaceFinalists(a.store); ready {
		data.LalaThirdPlaceFinalists = thirdPlaceFinalists
		if _, championReady := lalaChampionFromStore(a.store); championReady {
			for _, id := range a.store.LalaThirdVotes {
				if id == thirdPlaceFinalists[0].ID {
					data.LalaThirdVotesA++
				}
				if id == thirdPlaceFinalists[1].ID {
					data.LalaThirdVotesB++
				}
			}
			data.LalaThirdVoteCount = len(a.store.LalaThirdVotes)
			if data.LalaThirdVoteCount >= 4 {
				if data.LalaThirdVotesA > data.LalaThirdVotesB {
					data.LalaThirdPlace = &thirdPlaceFinalists[0]
				} else if data.LalaThirdVotesB > data.LalaThirdVotesA {
					data.LalaThirdPlace = &thirdPlaceFinalists[1]
				} else {
					data.LalaThirdTie = true
					if a.store.LalaThirdTiebreak == thirdPlaceFinalists[0].ID {
						data.LalaThirdPlace = &thirdPlaceFinalists[0]
						data.LalaThirdTie = false
					}
					if a.store.LalaThirdTiebreak == thirdPlaceFinalists[1].ID {
						data.LalaThirdPlace = &thirdPlaceFinalists[1]
						data.LalaThirdTie = false
					}
				}
			}
		}
	}
	sort.SliceStable(data.CompetitionScores, func(i, j int) bool {
		if data.CompetitionScores[i].Points == data.CompetitionScores[j].Points {
			return data.CompetitionScores[i].Name < data.CompetitionScores[j].Name
		}
		return data.CompetitionScores[i].Points > data.CompetitionScores[j].Points
	})
	if err := a.tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
		log.Println("template:", err)
	}
}

func challengeTop(drags []Drag, category string, count int) ([]Drag, bool) {
	if count < 1 || len(drags) < count {
		return nil, false
	}
	for _, d := range drags {
		if len(d.JudgeScores[category]) < 4 {
			return nil, false
		}
	}
	ordered := append([]Drag(nil), drags...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if score(ordered[i], category) == score(ordered[j], category) {
			return ordered[i].ID < ordered[j].ID
		}
		return score(ordered[i], category) > score(ordered[j], category)
	})
	return ordered[:count], true
}
func challengeWinners(drags []Drag, category string) ([]int, bool) {
	top, complete := challengeTop(drags, category, 1)
	if !complete {
		return nil, false
	}
	return []int{top[0].ID}, true
}
func containsDrag(drags []Drag, id int) bool {
	for _, d := range drags {
		if d.ID == id {
			return true
		}
	}
	return false
}
func makeLipSyncResult(pair []Drag, category, name, song string, group Group) (ChallengeResult, int) {
	result := ChallengeResult{Name: name, Group: group, Song: song, Kind: "lipsync", Complete: len(pair) == 2}
	if !result.Complete {
		return result, 0
	}
	winners, complete := challengeWinners(pair, category)
	result.Complete = complete
	winnerID := 0
	for _, d := range pair {
		winner := complete && d.ID == winners[0]
		result.Scores = append(result.Scores, DragScoreView{Name: d.Name, Score: score(d, category), Votes: len(d.JudgeScores[category]), Winner: winner})
		if winner {
			winnerID = d.ID
		}
	}
	return result, winnerID
}
func (a *App) judgePage(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	a.mu.RLock()
	defer a.mu.RUnlock()
	judgeIndex := -1
	for i, candidate := range a.store.JudgeTokens {
		if subtle.ConstantTimeCompare([]byte(token), []byte(candidate)) == 1 {
			judgeIndex = i
			break
		}
	}
	if judgeIndex < 0 {
		http.NotFound(w, r)
		return
	}
	data := JudgePageData{Number: judgeIndex + 1, Name: judgeDisplayName(judgeIndex), Token: token, JudgeKey: strconv.Itoa(judgeIndex), LalaFinalSong: a.store.LalaFinalSong, LalaThirdSong: a.store.LalaThirdSong}
	groups := map[Group][]Drag{National: {}, International: {}}
	for _, d := range a.store.Drags {
		if d.Group == National || d.Group == International {
			groups[d.Group] = append(groups[d.Group], d)
		}
	}
	judgeKey := strconv.Itoa(judgeIndex)
	for _, category := range judgeChallenges {
		for _, group := range []Group{National, International} {
			data.Forms = append(data.Forms, JudgeScoreForm{Title: category, Category: category, Group: group, Drags: judgeViewDrags(groups[group], category, judgeKey)})
		}
	}
	data.LipSyncReady = true
	for _, challenge := range judgeChallenges {
		advanceCount := 1
		if challenge == judgeChallenges[2] {
			advanceCount = 2
		}
		qualifiers := map[Group][]Drag{}
		readyByGroup := map[Group]bool{}
		ready := true
		for _, group := range []Group{National, International} {
			top, complete := challengeTop(groups[group], challenge, advanceCount)
			qualifiers[group] = top
			readyByGroup[group] = complete
			if !complete {
				ready = false
			}
		}
		key := "LIPSYNC:" + challenge
		if advanceCount == 2 {
			for _, group := range []Group{National, International} {
				if !readyByGroup[group] {
					data.LipSyncReady = false
					continue
				}
				data.Forms = append(data.Forms, JudgeScoreForm{Title: "Lipsync · " + challenge, Category: key, Song: a.store.LipSyncSongs[challenge], Group: group, Drags: judgeViewDrags(qualifiers[group], key, judgeKey), IsDuel: true})
			}
		} else {
			if !ready {
				data.LipSyncReady = false
				continue
			}
			pair := append(append([]Drag{}, qualifiers[National]...), qualifiers[International]...)
			data.Forms = append(data.Forms, JudgeScoreForm{Title: "Lipsync · " + challenge, Category: key, Song: a.store.LipSyncSongs[challenge], Group: Group("Duelo"), Drags: judgeViewDrags(pair, key, judgeKey), IsDuel: true, FullWidth: true})
		}
	}
	marketingCategory := "MARKETING:PAIR"
	if marketingPairsConfigured(a.store) {
		pairViews := make([]JudgePairView, 0, len(a.store.MarketingPairs))
		for _, pair := range a.store.MarketingPairs {
			value, ok := pair.JudgeScores[judgeKey]
			national, international := findDrag(a.store.Drags, pair.NationalID), findDrag(a.store.Drags, pair.InternationalID)
			if national == nil || international == nil {
				continue
			}
			pairViews = append(pairViews, JudgePairView{Key: marketingPairKey(pair), Name: national.Name + " + " + international.Name, Score: value, HasScore: ok})
		}
		data.Forms = append(data.Forms, JudgeScoreForm{Title: "Drink · Avaliação das duplas", Category: marketingCategory, Group: Group("Duplas"), Pairs: pairViews, FullWidth: true})
	}
	marketingWinner, marketingReady := topMarketingPair(a.store)
	if !marketingReady {
		data.LipSyncReady = false
	} else {
		pair := []Drag{*findDrag(a.store.Drags, marketingWinner.NationalID), *findDrag(a.store.Drags, marketingWinner.InternationalID)}
		key := "LIPSYNC:" + challenges[3]
		data.Forms = append(data.Forms, JudgeScoreForm{Title: "Lipsync · Desafio do drink", Category: key, Song: a.store.LipSyncSongs[challenges[3]], Group: Group("Dupla vencedora"), Drags: judgeViewDrags(pair, key, judgeKey), IsDuel: true, FullWidth: true})
	}
	data.LalaReady = eliminationsComplete(a.store)
	for _, group := range []Group{National, International} {
		rounds, ready := buildLalaRounds(a.store, group)
		if !ready {
			data.LalaReady = false
			continue
		}
		for _, round := range rounds {
			for _, battle := range round.Battles {
				data.LalaBattles = append(data.LalaBattles, JudgeLalaBattle{Battle: battle, MyVote: a.store.LalaVotes[battle.Key][judgeKey]})
			}
		}
	}
	if finals, ready := lalaFinalists(a.store); ready {
		data.LalaFinalists = finals
		data.MyFinalVote = a.store.LalaFinalVotes[judgeKey]
	}
	if _, championReady := lalaChampionFromStore(a.store); championReady {
		if thirds, ready := lalaThirdPlaceFinalists(a.store); ready {
			data.LalaThirds = thirds
			data.MyThirdVote = a.store.LalaThirdVotes[judgeKey]
		}
	}
	if err := a.tmpl.ExecuteTemplate(w, "judges.html", data); err != nil {
		log.Println("template jurados:", err)
	}
}
func judgeViewDrags(drags []Drag, category, judgeKey string) []Drag {
	views := make([]Drag, 0, len(drags))
	for _, d := range drags {
		view := Drag{ID: d.ID, Name: d.Name, Group: d.Group, Photo: d.Photo, JudgeScores: map[string]map[string]float64{}}
		if score, ok := d.JudgeScores[category][judgeKey]; ok {
			view.JudgeScores[category] = map[string]float64{judgeKey: score}
		}
		views = append(views, view)
	}
	return views
}
func (a *App) saveJudgeScores(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	token, category, group := r.FormValue("token"), r.FormValue("category"), Group(r.FormValue("group"))
	pairCategory := category == "MARKETING:PAIR"
	lipCategory := strings.HasPrefix(category, "LIPSYNC:")
	baseCategory := strings.TrimPrefix(category, "LIPSYNC:")
	thirdChallenge := baseCategory == judgeChallenges[2]
	fourthChallenge := baseCategory == challenges[3]
	validCategory := pairCategory
	if !validCategory && !lipCategory {
		for _, allowed := range judgeChallenges {
			if baseCategory == allowed {
				validCategory = true
			}
		}
	}
	if lipCategory && containsCategory(lipSyncChallenges, baseCategory) {
		validCategory = true
	}
	validGroup := group == National || group == International
	if !validCategory || (pairCategory && group != Group("Duplas")) || (lipCategory && thirdChallenge && !validGroup) || (lipCategory && fourthChallenge && group != Group("Dupla vencedora")) || (lipCategory && !thirdChallenge && !fourthChallenge && group != Group("Duelo")) || (!lipCategory && !pairCategory && !validGroup) {
		http.Error(w, "Invalid evaluation", http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	judgeIndex := -1
	for i, candidate := range a.store.JudgeTokens {
		if subtle.ConstantTimeCompare([]byte(token), []byte(candidate)) == 1 {
			judgeIndex = i
			break
		}
	}
	if judgeIndex < 0 {
		http.NotFound(w, r)
		return
	}
	judgeKey := strconv.Itoa(judgeIndex)
	if pairCategory {
		if !marketingPairsConfigured(a.store) {
			http.Error(w, "The admin must configure all drink challenge pairs first", http.StatusConflict)
			return
		}
		values := map[string]float64{}
		for _, pair := range a.store.MarketingPairs {
			key := marketingPairKey(pair)
			value, err := strconv.ParseFloat(strings.ReplaceAll(r.FormValue("pair_"+key), ",", "."), 64)
			if err != nil || value < 1 || value > 10 || value != float64(int(value)) {
				http.Error(w, "Give each pair an integer score from 1 to 10", http.StatusBadRequest)
				return
			}
			values[key] = value
		}
		for i := range a.store.MarketingPairs {
			pair := &a.store.MarketingPairs[i]
			value := values[marketingPairKey(*pair)]
			if pair.JudgeScores == nil {
				pair.JudgeScores = map[string]float64{}
			}
			pair.JudgeScores[judgeKey] = value
			for _, id := range []int{pair.NationalID, pair.InternationalID} {
				d := findDrag(a.store.Drags, id)
				if d.JudgeScores == nil {
					d.JudgeScores = map[string]map[string]float64{}
				}
				if d.JudgeScores[challenges[3]] == nil {
					d.JudgeScores[challenges[3]] = map[string]float64{}
				}
				d.JudgeScores[challenges[3]][judgeKey] = value
			}
		}
		a.save()
		http.Redirect(w, r, "/jurado?token="+token, http.StatusSeeOther)
		return
	}
	eligible := []int{}
	if lipCategory {
		switch {
		case thirdChallenge:
			entrants := []Drag{}
			for _, d := range a.store.Drags {
				if d.Group == group {
					entrants = append(entrants, d)
				}
			}
			advancing, complete := challengeTop(entrants, baseCategory, 2)
			if !complete {
				http.Error(w, "The lipsync opens when all four judges finish this challenge", http.StatusConflict)
				return
			}
			for _, d := range advancing {
				eligible = append(eligible, d.ID)
			}
		case fourthChallenge:
			winner, complete := topMarketingPair(a.store)
			if !complete {
				http.Error(w, "The drink lipsync opens when all four judges score every pair", http.StatusConflict)
				return
			}
			eligible = []int{winner.NationalID, winner.InternationalID}
		default:
			for _, bracket := range []Group{National, International} {
				entrants := []Drag{}
				for _, d := range a.store.Drags {
					if d.Group == bracket {
						entrants = append(entrants, d)
					}
				}
				advancing, complete := challengeTop(entrants, baseCategory, 1)
				if !complete {
					http.Error(w, "The lipsync opens when all four judges finish this challenge", http.StatusConflict)
					return
				}
				eligible = append(eligible, advancing[0].ID)
			}
		}
	} else {
		for _, d := range a.store.Drags {
			if d.Group == group {
				eligible = append(eligible, d.ID)
			}
		}
	}
	if len(eligible) == 0 {
		http.Error(w, "There are no participants to score", http.StatusConflict)
		return
	}
	values := map[int]float64{}
	for _, id := range eligible {
		value, err := strconv.ParseFloat(strings.ReplaceAll(r.FormValue(fmt.Sprintf("score_%d", id)), ",", "."), 64)
		if err != nil || value < 1 || value > 10 || value != float64(int(value)) {
			http.Error(w, "Give each participant an integer score from 1 to 10", http.StatusBadRequest)
			return
		}
		values[id] = value
	}
	for i := range a.store.Drags {
		d := &a.store.Drags[i]
		if _, ok := values[d.ID]; !ok {
			continue
		}
		if d.JudgeScores == nil {
			d.JudgeScores = map[string]map[string]float64{}
		}
		if d.JudgeScores[category] == nil {
			d.JudgeScores[category] = map[string]float64{}
		}
		d.JudgeScores[category][judgeKey] = values[d.ID]
	}
	a.save()
	http.Redirect(w, r, "/jurado?token="+token, http.StatusSeeOther)
}

func findLalaBattle(store Store, key string) (Battle, bool) {
	for _, group := range []Group{National, International} {
		rounds, ready := buildLalaRounds(store, group)
		if !ready {
			continue
		}
		for _, round := range rounds {
			for _, battle := range round.Battles {
				if battle.Key == key {
					return battle, true
				}
			}
		}
	}
	return Battle{}, false
}
func judgeIndexForToken(tokens []string, token string) int {
	for i, candidate := range tokens {
		if subtle.ConstantTimeCompare([]byte(token), []byte(candidate)) == 1 {
			return i
		}
	}
	return -1
}
func (a *App) saveLalaVotes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo nao permitido", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	judgeIndex := judgeIndexForToken(a.store.JudgeTokens, r.FormValue("token"))
	if judgeIndex < 0 {
		http.NotFound(w, r)
		return
	}
	battles := map[string]Battle{}
	for _, group := range []Group{National, International} {
		rounds, ready := buildLalaRounds(a.store, group)
		if !ready {
			http.Error(w, "Os rankings dos dois brackets ainda nao estao completos", http.StatusConflict)
			return
		}
		for _, round := range rounds {
			for _, battle := range round.Battles {
				battles[battle.Key] = battle
			}
		}
	}
	if len(battles) != 12 {
		http.Error(w, "As doze batalhas da LaLaPaRUza ainda nao estao prontas", http.StatusConflict)
		return
	}
	votes := map[string]int{}
	for key, battle := range battles {
		winner, err := strconv.Atoi(r.FormValue("winner_" + key))
		if err != nil || (winner != battle.A.ID && winner != battle.B.ID) {
			http.Error(w, "Escolha uma vencedora em cada batalha", http.StatusBadRequest)
			return
		}
		votes[key] = winner
	}
	if a.store.LalaVotes == nil {
		a.store.LalaVotes = map[string]map[string]int{}
	}
	judgeKey := strconv.Itoa(judgeIndex)
	for key, winner := range votes {
		if a.store.LalaVotes[key] == nil {
			a.store.LalaVotes[key] = map[string]int{}
		}
		a.store.LalaVotes[key][judgeKey] = winner
	}
	a.store.LalaTiebreaks = map[string]int{}
	a.store.LalaBracketFinalists = map[Group]int{}
	a.store.LalaBracketRunnersUp = map[Group]int{}
	a.store.LalaFinalVotes = map[string]int{}
	a.store.LalaFinalTiebreak = 0
	a.store.LalaThirdVotes = map[string]int{}
	a.store.LalaThirdTiebreak = 0
	a.save()
	http.Redirect(w, r, "/jurado?token="+r.FormValue("token"), http.StatusSeeOther)
}
func (a *App) saveLalaTiebreak(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo nao permitido", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	key := r.FormValue("key")
	battle, ok := findLalaBattle(a.store, key)
	if !ok {
		http.Error(w, "Batalha nao encontrada", http.StatusNotFound)
		return
	}
	votes := a.store.LalaVotes[key]
	votesA, votesB := 0, 0
	for _, vote := range votes {
		if vote == battle.A.ID {
			votesA++
		}
		if vote == battle.B.ID {
			votesB++
		}
	}
	winner, err := strconv.Atoi(r.FormValue("winner_id"))
	if err != nil || len(votes) != 4 || votesA != votesB || winner != battle.A.ID && winner != battle.B.ID {
		http.Error(w, "O desempate so pode ser registrado depois de um empate 2 a 2", http.StatusConflict)
		return
	}
	if a.store.LalaTiebreaks == nil {
		a.store.LalaTiebreaks = map[string]int{}
	}
	a.store.LalaTiebreaks[key] = winner
	a.store.LalaBracketFinalists = map[Group]int{}
	a.store.LalaBracketRunnersUp = map[Group]int{}
	a.store.LalaFinalVotes = map[string]int{}
	a.store.LalaFinalTiebreak = 0
	a.store.LalaThirdVotes = map[string]int{}
	a.store.LalaThirdTiebreak = 0
	a.save()
	redirect(w, r, "Desempate da LaLaPaRUza registrado", "#lalaparuza")
}
func (a *App) saveLalaFinalists(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo nao permitido", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	selected := map[Group]int{}
	for _, group := range []Group{National, International} {
		_, leaders, _, ready, complete, needsTie := lalaBracketResult(a.store, group)
		if !ready || !complete || len(leaders) == 0 {
			http.Error(w, "As duas LaLaPaRuzas ainda nao estao decididas", http.StatusConflict)
			return
		}
		winner, err := strconv.Atoi(r.FormValue("winner_" + string(group)))
		if err != nil {
			http.Error(w, "Escolha uma finalista por bracket", http.StatusBadRequest)
			return
		}
		valid := false
		for _, leader := range leaders {
			if leader.ID == winner {
				valid = true
			}
		}
		if !valid || (!needsTie && winner != leaders[0].ID) {
			http.Error(w, "A finalista deve estar entre as lideres do bracket", http.StatusBadRequest)
			return
		}
		selected[group] = winner
	}
	a.store.LalaBracketFinalists = selected
	a.store.LalaBracketRunnersUp = map[Group]int{}
	a.store.LalaFinalVotes = map[string]int{}
	a.store.LalaFinalTiebreak = 0
	a.store.LalaThirdVotes = map[string]int{}
	a.store.LalaThirdTiebreak = 0
	a.save()
	redirect(w, r, "Finalistas da LaLaPaRUza registradas", "#lalaparuza-final")
}
func (a *App) saveLalaFinalSong(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo nao permitido", http.StatusMethodNotAllowed)
		return
	}
	song := strings.TrimSpace(r.FormValue("song"))
	if song == "" {
		http.Error(w, "Informe a musica do lipsync final", http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if song != a.store.LalaFinalSong {
		a.store.LalaFinalSong = song
		a.store.LalaFinalVotes = map[string]int{}
		a.store.LalaFinalTiebreak = 0
		a.store.LalaThirdVotes = map[string]int{}
		a.store.LalaThirdTiebreak = 0
	}
	a.save()
	redirect(w, r, "Musica da final atualizada", "#lalaparuza-final")
}
func (a *App) saveLalaFinalVote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo nao permitido", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	judgeIndex := judgeIndexForToken(a.store.JudgeTokens, r.FormValue("token"))
	if judgeIndex < 0 {
		http.NotFound(w, r)
		return
	}
	finalists, ready := lalaFinalists(a.store)
	if !ready {
		http.Error(w, "As duas finalistas ainda nao foram definidas", http.StatusConflict)
		return
	}
	winner, err := strconv.Atoi(r.FormValue("winner_id"))
	if err != nil || (winner != finalists[0].ID && winner != finalists[1].ID) {
		http.Error(w, "Vote em uma das duas finalistas", http.StatusBadRequest)
		return
	}
	if a.store.LalaFinalVotes == nil {
		a.store.LalaFinalVotes = map[string]int{}
	}
	a.store.LalaFinalVotes[strconv.Itoa(judgeIndex)] = winner
	a.store.LalaFinalTiebreak = 0
	a.store.LalaThirdVotes = map[string]int{}
	a.store.LalaThirdTiebreak = 0
	a.save()
	http.Redirect(w, r, "/jurado?token="+r.FormValue("token"), http.StatusSeeOther)
}
func (a *App) saveLalaFinalTiebreak(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo nao permitido", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	finalists, ready := lalaFinalists(a.store)
	if !ready || len(a.store.LalaFinalVotes) != 4 {
		http.Error(w, "A final precisa dos quatro votos antes do desempate", http.StatusConflict)
		return
	}
	votesA, votesB := 0, 0
	for _, vote := range a.store.LalaFinalVotes {
		if vote == finalists[0].ID {
			votesA++
		}
		if vote == finalists[1].ID {
			votesB++
		}
	}
	winner, err := strconv.Atoi(r.FormValue("winner_id"))
	if err != nil || votesA != votesB || winner != finalists[0].ID && winner != finalists[1].ID {
		http.Error(w, "O desempate so pode ser usado em empate", http.StatusConflict)
		return
	}
	a.store.LalaFinalTiebreak = winner
	a.store.LalaThirdVotes = map[string]int{}
	a.store.LalaThirdTiebreak = 0
	a.save()
	redirect(w, r, "Campea da LaLaPaRUza definida", "#lalaparuza-final")
}

func (a *App) saveLalaRunnersUp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo nao permitido", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	selected := map[Group]int{}
	for _, group := range []Group{National, International} {
		leaders, _, ready, needsTie := lalaBracketSecondPlace(a.store, group)
		if !ready || len(leaders) == 0 {
			http.Error(w, "As vice-lideres dos dois brackets ainda nao estao definidas", http.StatusConflict)
			return
		}
		id, err := strconv.Atoi(r.FormValue("runner_up_" + string(group)))
		valid := false
		for _, leader := range leaders {
			if leader.ID == id {
				valid = true
			}
		}
		alreadySelected := a.store.LalaBracketRunnersUp[group]
		if err != nil || !valid || (!needsTie && id != leaders[0].ID && id != alreadySelected) {
			http.Error(w, "Escolha a vice-lider entre as empatadas", http.StatusBadRequest)
			return
		}
		selected[group] = id
	}
	a.store.LalaBracketRunnersUp = selected
	a.store.LalaThirdVotes = map[string]int{}
	a.store.LalaThirdTiebreak = 0
	a.save()
	redirect(w, r, "Vice-lideres da LaLaPaRUza definidas", "#lalaparuza-third")
}

func (a *App) saveLalaThirdSong(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo nao permitido", http.StatusMethodNotAllowed)
		return
	}
	song := strings.TrimSpace(r.FormValue("song"))
	if song == "" {
		http.Error(w, "Informe a musica da disputa pelo terceiro lugar", http.StatusBadRequest)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if song != a.store.LalaThirdSong {
		a.store.LalaThirdSong = song
		a.store.LalaThirdVotes = map[string]int{}
		a.store.LalaThirdTiebreak = 0
	}
	a.save()
	redirect(w, r, "Musica do terceiro lugar atualizada", "#lalaparuza-third")
}

func (a *App) saveLalaThirdVote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo nao permitido", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	judgeIndex := judgeIndexForToken(a.store.JudgeTokens, r.FormValue("token"))
	if judgeIndex < 0 {
		http.NotFound(w, r)
		return
	}
	if _, ready := lalaChampionFromStore(a.store); !ready {
		http.Error(w, "A disputa pelo terceiro lugar abre depois de definida a campea", http.StatusConflict)
		return
	}
	finalists, ready := lalaThirdPlaceFinalists(a.store)
	if !ready {
		http.Error(w, "As duas vice-lideres ainda nao foram definidas", http.StatusConflict)
		return
	}
	winner, err := strconv.Atoi(r.FormValue("winner_id"))
	if err != nil || (winner != finalists[0].ID && winner != finalists[1].ID) {
		http.Error(w, "Vote em uma das duas vice-lideres", http.StatusBadRequest)
		return
	}
	if a.store.LalaThirdVotes == nil {
		a.store.LalaThirdVotes = map[string]int{}
	}
	a.store.LalaThirdVotes[strconv.Itoa(judgeIndex)] = winner
	a.store.LalaThirdTiebreak = 0
	a.save()
	http.Redirect(w, r, "/jurado?token="+r.FormValue("token"), http.StatusSeeOther)
}

func (a *App) saveLalaThirdTiebreak(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo nao permitido", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ready := lalaChampionFromStore(a.store); !ready {
		http.Error(w, "A campea da LaLaPaRUza ainda nao foi definida", http.StatusConflict)
		return
	}
	finalists, ready := lalaThirdPlaceFinalists(a.store)
	if !ready || len(a.store.LalaThirdVotes) != 4 {
		http.Error(w, "A disputa pelo terceiro lugar precisa dos quatro votos", http.StatusConflict)
		return
	}
	votesA, votesB := 0, 0
	for _, vote := range a.store.LalaThirdVotes {
		if vote == finalists[0].ID {
			votesA++
		}
		if vote == finalists[1].ID {
			votesB++
		}
	}
	winner, err := strconv.Atoi(r.FormValue("winner_id"))
	if err != nil || votesA != votesB || (winner != finalists[0].ID && winner != finalists[1].ID) {
		http.Error(w, "O desempate so pode ser usado em empate", http.StatusConflict)
		return
	}
	a.store.LalaThirdTiebreak = winner
	a.save()
	redirect(w, r, "Terceiro lugar da LaLaPaRUza definido", "#lalaparuza-third")
}

func containsCategory(categories []string, category string) bool {
	for _, item := range categories {
		if item == category {
			return true
		}
	}
	return false
}
func (a *App) updateLipSyncSongs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	updated := map[string]string{}
	seen := map[string]bool{}
	for i, category := range lipSyncChallenges {
		song := strings.TrimSpace(r.FormValue(fmt.Sprintf("song%d", i)))
		if song == "" {
			http.Error(w, "Informe uma música diferente para cada lipsync.", http.StatusBadRequest)
			return
		}
		key := strings.ToLower(song)
		if seen[key] {
			http.Error(w, "Cada lipsync precisa de uma música diferente.", http.StatusBadRequest)
			return
		}
		seen[key] = true
		updated[category] = song
	}
	for _, category := range lipSyncChallenges {
		song := updated[category]
		if a.store.LipSyncSongs[category] != song {
			a.store.LipSyncSongs[category] = song
			key := "LIPSYNC:" + category
			for j := range a.store.Drags {
				delete(a.store.Drags[j].JudgeScores, key)
				a.store.Drags[j].Eliminated = false
				a.store.Drags[j].Ranking = nil
			}
			clearLalaVotes(&a.store)
		}
	}
	a.save()
	redirect(w, r, "Músicas dos lipsyncs atualizadas", "#lipsync-songs")
}
func (a *App) updateMarketingPairs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	rows := marketingPairRows(a.store)
	if len(rows) == 0 {
		redirect(w, r, "Register participants in both groups first.", "#marketing-pairs")
		return
	}
	if marketingPairCapacity(a.store) == 0 {
		http.Error(w, "Drink challenge requires the same number of participants in both groups.", http.StatusConflict)
		return
	}
	var pairs []MarketingPair
	usedNational, usedInternational := map[int]bool{}, map[int]bool{}
	for _, row := range rows {
		nationalID, errN := strconv.Atoi(r.FormValue(fmt.Sprintf("national_%d", row.Index)))
		internationalID, errI := strconv.Atoi(r.FormValue(fmt.Sprintf("international_%d", row.Index)))
		national, international := findDrag(a.store.Drags, nationalID), findDrag(a.store.Drags, internationalID)
		if errN != nil || errI != nil || national == nil || international == nil || national.Group != National || international.Group != International || usedNational[nationalID] || usedInternational[internationalID] {
			http.Error(w, "Choose one participant from each group without duplicates.", http.StatusBadRequest)
			return
		}
		usedNational[nationalID] = true
		usedInternational[internationalID] = true
		pairs = append(pairs, MarketingPair{NationalID: nationalID, InternationalID: internationalID, JudgeScores: map[string]float64{}})
	}
	changed := len(pairs) != len(a.store.MarketingPairs)
	if !changed {
		for i, pair := range pairs {
			old := a.store.MarketingPairs[i]
			if pair.NationalID != old.NationalID || pair.InternationalID != old.InternationalID {
				changed = true
				break
			}
		}
	}
	if changed {
		a.store.MarketingPairs = pairs
		for i := range a.store.Drags {
			delete(a.store.Drags[i].JudgeScores, challenges[3])
			delete(a.store.Drags[i].JudgeScores, "LIPSYNC:"+challenges[3])
			a.store.Drags[i].Eliminated = false
			a.store.Drags[i].Ranking = nil
		}
		clearLalaVotes(&a.store)
	} else {
		for i := range pairs {
			pairs[i].JudgeScores = a.store.MarketingPairs[i].JudgeScores
		}
		a.store.MarketingPairs = pairs
	}
	a.save()
	redirect(w, r, "Drink challenge pairs updated.", "#marketing-pairs")
}
func (a *App) saveEliminations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !allChallengesComplete(a.store) {
		http.Error(w, "Finish all four challenges and their lipsyncs before recording eliminations", http.StatusConflict)
		return
	}
	if len(eliminationOptions(a.store.Drags, National)) != 5 || len(eliminationOptions(a.store.Drags, International)) != 5 {
		http.Error(w, "Each group must have five participants before eliminating one to leave four", http.StatusConflict)
		return
	}
	nationalID, errN := strconv.Atoi(r.FormValue("national_eliminated"))
	internationalID, errI := strconv.Atoi(r.FormValue("international_eliminated"))
	national, international := findDrag(a.store.Drags, nationalID), findDrag(a.store.Drags, internationalID)
	if errN != nil || errI != nil || national == nil || international == nil || national.Group != National || international.Group != International {
		http.Error(w, "Choose exactly one participant from each group", http.StatusBadRequest)
		return
	}
	changed := !national.Eliminated || !international.Eliminated
	for _, d := range a.store.Drags {
		if d.Eliminated && d.ID != nationalID && d.ID != internationalID {
			changed = true
		}
	}
	if changed {
		for i := range a.store.Drags {
			a.store.Drags[i].Eliminated = a.store.Drags[i].ID == nationalID || a.store.Drags[i].ID == internationalID
			a.store.Drags[i].Ranking = nil
		}
		clearLalaVotes(&a.store)
	}
	a.save()
	redirect(w, r, "Eliminations saved; four participants remain in each group.", "#eliminations")
}
func savePhoto(f multipart.File, h *multipart.FileHeader) (string, error) {
	ext := strings.ToLower(filepath.Ext(h.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		return "", fmt.Errorf("formato inválido")
	}
	name := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	out, err := os.Create(filepath.Join("data/uploads", name))
	if err != nil {
		return "", err
	}
	defer out.Close()
	_, err = io.Copy(out, f)
	return "/uploads/" + name, err
}
func (a *App) addDragsBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseMultipartForm(40 << 20); err != nil {
		http.Error(w, "Erro ao ler cadastro", 400)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	added := 0
	for _, item := range []struct {
		Prefix string
		Group  Group
	}{{"national", National}, {"international", International}} {
		for slot := 1; slot <= 5; slot++ {
			nameKey := fmt.Sprintf("%s_name_%d", item.Prefix, slot)
			photoKey := fmt.Sprintf("%s_photo_%d", item.Prefix, slot)
			name := strings.TrimSpace(r.FormValue(nameKey))
			if name == "" {
				continue
			}
			ph := ""
			if f, h, e := r.FormFile(photoKey); e == nil {
				defer f.Close()
				ph, _ = savePhoto(f, h)
			}
			a.store.Drags = append(a.store.Drags, Drag{ID: a.store.NextID, Name: name, Group: item.Group, Photo: ph, Scores: map[string]float64{}, AccessToken: newAccessToken()})
			a.store.NextID++
			added++
		}
	}
	a.save()
	if added == 0 {
		redirect(w, r, "Nenhuma drag preenchida", "#cadastro")
		return
	}
	redirect(w, r, fmt.Sprintf("%d drags adicionadas", added), "#cadastro")
}

func (a *App) addDrag(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseMultipartForm(10 << 20)
	g := Group(r.FormValue("group"))
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" || (g != National && g != International) {
		redirect(w, r, "Dados inválidos", "")
		return
	}
	photo := ""
	if f, h, e := r.FormFile("photo"); e == nil {
		defer f.Close()
		photo, _ = savePhoto(f, h)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.store.Drags = append(a.store.Drags, Drag{ID: a.store.NextID, Name: name, Group: g, Photo: photo, Scores: map[string]float64{}, AccessToken: newAccessToken()})
	a.store.NextID++
	a.save()
	redirect(w, r, "Drag adicionada", "#cadastro")
}
func (a *App) updateDrag(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseMultipartForm(10 << 20)
	id, _ := strconv.Atoi(r.FormValue("id"))
	a.mu.Lock()
	defer a.mu.Unlock()
	for i := range a.store.Drags {
		d := &a.store.Drags[i]
		if d.ID != id {
			continue
		}
		d.Name = strings.TrimSpace(r.FormValue("name"))
		if f, h, e := r.FormFile("photo"); e == nil {
			defer f.Close()
			if p, e := savePhoto(f, h); e == nil {
				d.Photo = p
			}
		}
	}
	a.save()
	redirect(w, r, "Cadastro atualizado", "#cadastro")
}
func (a *App) deleteDrag(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, d := range a.store.Drags {
		if d.ID == id {
			a.store.Drags = append(a.store.Drags[:i], a.store.Drags[i+1:]...)
			break
		}
	}
	a.save()
	redirect(w, r, "Drag excluída", "#cadastro")
}
func (a *App) updateSongs(w http.ResponseWriter, r *http.Request) {
	g := Group(r.FormValue("group"))
	a.mu.Lock()
	defer a.mu.Unlock()
	songs := make([]string, 6)
	for i := 0; i < 6; i++ {
		songs[i] = strings.TrimSpace(r.FormValue(fmt.Sprintf("song%d", i)))
		if songs[i] == "" {
			songs[i] = fmt.Sprintf("Música %s %d", g, i+1)
		}
	}
	a.store.Songs[g] = songs
	for i := range a.store.Drags {
		if a.store.Drags[i].Group == g {
			a.store.Drags[i].Ranking = nil
		}
	}
	clearLalaVotes(&a.store)
	a.save()
	redirect(w, r, "Músicas atualizadas; rankings apagados", "#musicas")
}
func (a *App) updateScores(w http.ResponseWriter, r *http.Request) {
	g := Group(r.FormValue("group"))
	challenge := r.FormValue("challenge")
	valid := false
	for _, c := range challenges {
		if c == challenge {
			valid = true
		}
	}
	if !valid {
		redirect(w, r, "Desafio inválido", "#desafios")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for i := range a.store.Drags {
		d := &a.store.Drags[i]
		if d.Group != g {
			continue
		}
		v, _ := strconv.ParseFloat(strings.ReplaceAll(r.FormValue(fmt.Sprintf("score_%d", d.ID)), ",", "."), 64)
		d.Scores[challenge] = v
	}
	a.save()
	redirect(w, r, "Todas as pontuações salvas", "#desafios")
}
func (a *App) rankingPage(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.NotFound(w, r)
		return
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	if !eliminationsComplete(a.store) {
		http.Error(w, "Rankings open after the admin records one elimination in each group", http.StatusConflict)
		return
	}
	for _, d := range a.store.Drags {
		if subtle.ConstantTimeCompare([]byte(token), []byte(d.AccessToken)) != 1 {
			continue
		}
		if d.Eliminated {
			http.NotFound(w, r)
			return
		}
		_ = a.tmpl.ExecuteTemplate(w, "ranking.html", RankingData{Group: d.Group, Songs: a.store.Songs[d.Group], Drag: d})
		return
	}
	http.NotFound(w, r)
}
func (a *App) saveRanking(w http.ResponseWriter, r *http.Request) {
	token := r.FormValue("token")
	order := strings.Split(r.FormValue("order"), "\x1f")
	if len(order) != 6 {
		http.Error(w, "Invalid ranking", 400)
		return
	}
	seen := map[string]bool{}
	for _, song := range order {
		seen[song] = true
	}
	if len(seen) != 6 {
		http.Error(w, "Do not repeat songs", 400)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !eliminationsComplete(a.store) {
		http.Error(w, "Rankings open after eliminations are recorded", http.StatusConflict)
		return
	}
	for i := range a.store.Drags {
		d := &a.store.Drags[i]
		if subtle.ConstantTimeCompare([]byte(token), []byte(d.AccessToken)) != 1 {
			continue
		}
		if d.Eliminated {
			http.NotFound(w, r)
			return
		}
		for _, song := range order {
			valid := false
			for _, configured := range a.store.Songs[d.Group] {
				if song == configured {
					valid = true
					break
				}
			}
			if !valid {
				http.Error(w, "Invalid song", 400)
				return
			}
		}
		d.Ranking = append([]string(nil), order...)
		clearLalaVotes(&a.store)
		a.save()
		http.Redirect(w, r, "/ranking?token="+token, http.StatusSeeOther)
		return
	}
	http.NotFound(w, r)
}

var matchings = [][2][2]int{{{0, 1}, {2, 3}}, {{0, 2}, {1, 3}}, {{0, 3}, {1, 2}}}

type candidate struct {
	matching int
	songs    [2]int
	score    []float64
}

func lessScore(a, b []float64) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}
func generateAllRounds(ds []Drag, songs []string) []Round {
	usedMatching := map[int]bool{}
	usedSong := map[int]bool{}
	debt := make([]float64, 4)
	rounds := []Round{}
	group := Group("")
	if len(ds) > 0 {
		group = ds[0].Group
	}
	for roundNo := 1; roundNo <= 3; roundNo++ {
		var best *candidate
		for mi, pairs := range matchings {
			if usedMatching[mi] {
				continue
			}
			for songA := 0; songA < 6; songA++ {
				if usedSong[songA] {
					continue
				}
				for songB := 0; songB < 6; songB++ {
					if songA == songB || usedSong[songB] {
						continue
					}
					p0, p1 := pairs[0], pairs[1]
					positions := []int{rank(ds[p0[0]], songs[songA]), rank(ds[p0[1]], songs[songA]), rank(ds[p1[0]], songs[songB]), rank(ds[p1[1]], songs[songB])}
					sum, firsts := 0, 0
					for _, position := range positions {
						sum += position
						if position == 1 {
							firsts++
						}
					}
					priority := []int{0, 1, 2, 3}
					sort.SliceStable(priority, func(i, j int) bool {
						left, right := priority[i], priority[j]
						if debt[left] != debt[right] {
							return debt[left] > debt[right]
						}
						if total(ds[left]) != total(ds[right]) {
							return total(ds[left]) > total(ds[right])
						}
						return left < right
					})
					score := []float64{float64(sum), float64(-firsts)}
					for _, participant := range priority {
						song := songs[songB]
						if participant == p0[0] || participant == p0[1] {
							song = songs[songA]
						}
						score = append(score, float64(rank(ds[participant], song)))
					}
					item := &candidate{matching: mi, songs: [2]int{songA, songB}, score: score}
					if best == nil || lessScore(item.score, best.score) {
						best = item
					}
				}
			}
		}
		if best == nil {
			break
		}
		pairs := matchings[best.matching]
		battles := []Battle{}
		for j, pair := range pairs {
			song := songs[best.songs[j]]
			a, b := ds[pair[0]], ds[pair[1]]
			rankA, rankB := rank(a, song), rank(b, song)
			key := fmt.Sprintf("%s-R%d-%d-%d", group, roundNo, a.ID, b.ID)
			battles = append(battles, Battle{Key: key, Group: group, RoundNo: roundNo, A: a, B: b, Song: song, RankA: rankA, RankB: rankB})
			diff := float64(rankA - rankB)
			debt[pair[0]] += diff
			debt[pair[1]] -= diff
		}
		usedMatching[best.matching] = true
		usedSong[best.songs[0]] = true
		usedSong[best.songs[1]] = true
		rounds = append(rounds, Round{Number: roundNo, Battles: battles})
	}
	return rounds
}
