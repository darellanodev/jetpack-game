package main

import (
	"errors"
	"fmt"
	_ "image/png"
	"log"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/darellanodev/jetpack-game/lib"
	"github.com/darellanodev/jetpack-game/objects"
)

var (
	levels []string
	totalGameLevels int
)

type levelOptions struct {
	enemyX, enemyY            int
	planet, background, trees string
}

type Level struct {
	levelOptions
	number				int
	title				string
	platformPlaces		[5]string
	floorPlaces			string
}

func NewLevel() *Level {
	
	return &Level{
		number: startingLevel,
		title:  "",
	}
}

func (f * Level) Reinit() {
	f.number = startingLevel
}


func (f *Level) Next() {
	f.number++
	f.Load()
}

func splitLevelLines(level string) []string {
	return strings.Split(strings.ReplaceAll(level, CRLF, "\n"), "\n")
}

func (f *Level) Load()  {

	level := levels[f.number-1]

	levelLines := splitLevelLines(level)

	f.levelOptions, _ = parseLevelOptions(levelLines)
	if f.background == "" {
		// Keep the original two skies and reuse the first for later legacy levels.
		f.background = "background1"
		if f.number == 2 {
			f.background = "background2"
		}
	}
	f.title 			= levelLines[0]
	f.platformPlaces[0] = levelLines[1]
	f.platformPlaces[1] = levelLines[2]
	f.platformPlaces[2] = levelLines[3]
	f.platformPlaces[3] = levelLines[4]
	f.platformPlaces[4] = levelLines[5]
	f.floorPlaces 		= levelLines[6]

}

func isLineValid(line string, platformRow bool) bool {
	if len(line) != 6 {
		return false
	}
	valid := LevelCharacters["normalFloor"] + LevelCharacters["lavaFloor"] + LevelCharacters["lavaFloorWithDrops"]
	if platformRow {
		valid += LevelCharacters["empty"] + LevelCharacters["platform"] + LevelCharacters["lavaPlatform"]
	}
	return strings.Trim(line, valid) == ""
}

func (opts *levelOptions) setScenery(fields []string) bool {
	if len(fields) < 2 || len(fields) > 3 {
		return false
	}
	opts.planet, opts.background = fields[0], fields[1]
	// The backgrounds folder also contains the menu and blinking stars.
	if !strings.HasPrefix(opts.background, "background") || !slices.Contains(backgroundsFilenameSprites, opts.background) {
		return false
	}
	switch opts.planet {
	case "fire":
		opts.trees = "fire"
	case "green", "ice":
		opts.trees = "none"
	default:
		return false
	}
	if len(fields) == 3 {
		opts.trees = fields[2]
	}
	return opts.trees == "fire" || opts.trees == "none"
}

// A level can specify its enemy start and scenery once each, in either order.
func parseLevelOptions(lines []string) (levelOptions, bool) {
	opts := levelOptions{
		enemyX: objects.EnemyStartX, enemyY: objects.EnemyStartY,
		planet: "fire", trees: "fire",
	}
	if len(lines) < totalRowsTxt || len(lines) > totalRowsTxt+2 {
		return opts, false
	}
	hasEnemy := false
	for _, line := range lines[totalRowsTxt:] {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			return opts, false
		}
		switch fields[0] {
		case "enemy":
			if hasEnemy || len(fields) != 3 {
				return opts, false
			}
			x, xErr := strconv.Atoi(fields[1])
			y, yErr := strconv.Atoi(fields[2])
			if xErr != nil || yErr != nil || x < 0 || x > appWidth-objects.EnemySize ||
				y < 0 || y > appHeight-objects.EnemySize {
				return opts, false
			}
			opts.enemyX, opts.enemyY = x, y
			hasEnemy = true
		case "planet":
			if opts.background != "" || !opts.setScenery(fields[1:]) {
				return opts, false
			}
		default:
			return opts, false
		}
	}
	return opts, true
}

func isLevelValid(level string) bool {

	lines := splitLevelLines(level)
	if _, ok := parseLevelOptions(lines); !ok {
		return false
	}

	result := true
	for i := firstLevelRowTxt; i <= totalLevelRowsTxt; i++ {
		result = result && isLineValid(lines[i], i < totalLevelRowsTxt)
	}

	return result
}

func getLevelEntries() []string {
	entries, err := assets.ReadDir("assets/levels")

	var result []string

	if err != nil {
		log.Fatal(err)
	}

	for _, entry := range entries{
		result = append(result, entry.Name())
	}

	return result
}

func getLevelFiles(entries []string) []string {

	var levelFiles []string

	levelRegex := regexp.MustCompile(`level\d\.txt`)

	for _, entry := range entries{

		levelFile := levelRegex.FindString(entry)
		levelFiles = append(levelFiles, levelFile)
		
	}

	return levelFiles
}

func verifyLevelNames(levelFiles []string) error {

		totalLevels := len(levelFiles)
		
		var searchFile string
		var isCorrect bool
		for i := 1; i <= totalLevels; i++ {
			searchFile = fmt.Sprintf("level%d.txt", i)
			isCorrect = slices.Contains(levelFiles, searchFile)

			if !isCorrect {
				return errors.New("The file " + searchFile + " does not exists")
			}
		}

		return nil
}

func LoadLevels() error {

	levelEntries := getLevelEntries()
	levelFiles := getLevelFiles(levelEntries)
	totalGameLevels = len(levelFiles)

	if totalGameLevels == 0 {
		return errors.New("there are no levels")
	}


	err := verifyLevelNames(levelFiles)

	if err != nil {
		return err
	}

	for i := 1; i <= totalGameLevels; i++ {
		levelPath := fmt.Sprintf("assets/levels/level%d.txt", i)
		levelBytes, err := lib.LoadStaticResource(assets, levelPath)

		level := string(levelBytes)

		if err != nil {
			return err
		}

		if !isLevelValid(level) {
			msg := fmt.Sprintf("level %d (%v) has an invalid format", i, levelPath)
			return errors.New(msg)
		}

		levels = append(levels, level)

	}

	return nil
}

