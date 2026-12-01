package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/spf13/pflag"
)

const (
	// Year is the Advent of Code edition this project solves.
	Year = 2026
	// LastDay is the last puzzle day of the edition (AoC has 12 days since 2025).
	LastDay = 12
)

var fSession string
var fYear int
var fDay int
var fSubmit int
var fDownload bool
var fDownloadOnly bool
var fInputBaseDir string
var fLeaderboard bool
var fLeaderboardId string
var fCpuProfile bool
var fMemProfile bool
var command string

// CurrentDay returns the day of the most recently unlocked puzzle of this edition.
// Puzzles unlock at midnight EST (UTC-5). Before the event starts it returns 1, and
// after the last day it returns LastDay.
func CurrentDay(now time.Time) int {
	est := time.FixedZone("UTC-5", -5*60*60)
	start := time.Date(Year, time.December, 1, 0, 0, 0, 0, est)
	if now.Before(start) {
		return 1
	}
	day := int(now.Sub(start).Hours()/24) + 1
	return min(day, LastDay)
}

func init() {
	envSession := os.Getenv("AOC_SESSION")

	pflag.StringVarP(&fSession, "session", "s", envSession,
		"AOC session token for puzzle input requests and automatic submissions")

	pflag.IntVarP(&fDay, "day", "d", CurrentDay(time.Now()),
		"Day for which to apply the actions of the script like input downloading, "+
			"puzzle solving and automatic submissions. Defaults to the current Advent of Code day. "+
			"The day can also be given as a positional argument (e.g. 'go run . 3').")

	pflag.IntVarP(&fYear, "year", "y", Year,
		"Year for which to apply the actions of the script like input downloading, puzzle solving and automatic submissions.")

	pflag.IntVar(&fSubmit, "submit", 0,
		"if this flag is present, the script will attempt to submit the part solution for the part specified "+
			"after solving it. By default nothing is submitted.")

	pflag.BoolVar(&fDownload, "download", false,
		"if this flag is present, the script will attempt to download the input file before executing the solution"+
			" for the day and year specified by the -d and -y flags respectively.")

	pflag.BoolVar(&fDownloadOnly, "download-only", false,
		"same as --download, but will exit after downloading and will not try to solve the puzzles or submit solutions.")

	pflag.StringVar(&fInputBaseDir, "input-dir", "../inputs/",
		"directory where to place/read input files to/from. Defaults to the 'inputs' folder shared by all languages.")

	pflag.BoolVarP(&fLeaderboard, "leaderboard", "l", false, "show the leaderboard for the day. "+
		"A leaderboard id must be given either via --leaderboard-id or by the AOC_LEADERBOARD_ID env variable. "+
		"A session is also required, either via the flag --session or by the AOC_SESSION")

	pflag.StringVar(&fLeaderboardId, "leaderboard-id", os.Getenv("AOC_LEADERBOARD_ID"), "leaderboard id. "+
		"Has effect when the --leaderboard flag is also present.")

	pflag.BoolVar(&fCpuProfile, "cpuprofile", false, "saves cpu profiling information")

	pflag.BoolVar(&fMemProfile, "memprofile", false, "saves memory profiling information")

	pflag.Parse()

	if fDownloadOnly {
		fDownload = true
	}

	nonFlagArgs := pflag.Args()
	if len(nonFlagArgs) > 0 {
		// A numeric positional argument is the day to run; anything else is a command (e.g. "stats").
		if day, err := strconv.Atoi(nonFlagArgs[0]); err == nil {
			fDay = day
		} else {
			command = nonFlagArgs[0]
		}
	}

	if command == "" && (fDay < 1 || fDay > LastDay) {
		log.Fatalf("Invalid day %d: must be between 1 and %d", fDay, LastDay)
	}
}

func printFlags() {
	fmt.Printf("session=%v | year=%v | day=%v | submit=%v | download=%v | download-only=%v | basedir=%v",
		fSession,
		fYear,
		fDay,
		fSubmit,
		fDownload,
		fDownloadOnly,
		fInputBaseDir,
	)

}
