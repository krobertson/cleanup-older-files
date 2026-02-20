package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	cron "github.com/robfig/cron/v3"
)

var (
	dirsRaw    = os.Getenv("LOGS_DIRECTORIES")
	endingsRaw = os.Getenv("LOG_FILE_ENDINGS")

	dirs    = strings.Split(dirsRaw, " ")
	endings = strings.Split(endingsRaw, " ")

	daysOldString = os.Getenv("DAYS_OLD")
	daysOld       time.Duration
)

func main() {
	if daysOldString == "" {
		daysOldString = "5"
	}

	days, err := strconv.Atoi(daysOldString)
	if err != nil {
		fmt.Printf("failed to parse DAYS_OLD: %v\n", err)
		os.Exit(1)
		return
	}
	daysOld = time.Hour * 24 * time.Duration(days)

	c := cron.New()
	c.AddFunc("0 * * * *", process)
	c.Start()
	runtime.Goexit()
}

func process() {
	fmt.Printf("[%v] Processing log files...\n", time.Now())

	files := []string{}

	// process all globs
	for _, d := range dirs {
		d = filepath.Clean(d)
		for _, e := range endings {
			e = filepath.Clean(e)
			p := filepath.Join(d, "*."+e)

			f, err := filepath.Glob(p)
			if err != nil {
				fmt.Printf("failed to process glob %q: %v\n", p, err)
				continue
			}

			files = append(files, f...)
		}
	}

	// check all the identified files
	oldest := time.Now().Truncate(daysOld)

	for _, f := range files {
		fi, err := os.Stat(f)
		if err != nil {
			fmt.Printf("failed to stat file %q: %v\n", f, err)
			continue
		}

		if fi.ModTime().Before(oldest) {
			fmt.Printf("Removing %s\n", f)
			if err := os.Remove(f); err != nil {
				fmt.Printf("Failed to remove file: %v\n", err)
			}
		}
	}
}
