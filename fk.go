package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

type fileJob struct {
	path string
	info os.FileInfo
}

func hashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func worker(jobs <-chan fileJob, hashes map[string]string, mutex *sync.Mutex, dryRun bool, deletedCount *int, duplicateList *[]string) {
	for job := range jobs {
		hashValue, err := hashFile(job.path)
		if err != nil {
			continue
		}

		mutex.Lock()
		if existing, found := hashes[hashValue]; found {
			*duplicateList = append(*duplicateList, fmt.Sprintf("%s (same as %s)", job.path, existing))
			if !dryRun {
				os.Remove(job.path)
				*deletedCount++
			}
		} else {
			hashes[hashValue] = job.path
		}
		mutex.Unlock()
	}
}

func removeDuplicates(dir string, dryRun bool, workers int) {
	jobs := make(chan fileJob, 100)
	hashes := make(map[string]string)
	var mutex sync.Mutex
	deletedCount := 0
	var duplicateList []string

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worker(jobs, hashes, &mutex, dryRun, &deletedCount, &duplicateList)
		}()
	}

	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			jobs <- fileJob{path: path, info: info}
		}
		return nil
	})
	close(jobs)

	wg.Wait()

	if dryRun {
		if len(duplicateList) == 0 {
			fmt.Println("No duplicates found.")
		} else {
			fmt.Println("Duplicates found:")
			for _, dup := range duplicateList {
				fmt.Println(dup)
			}
		}
	} else {
		fmt.Printf("Done. Removed %d duplicate files.\n", deletedCount)
	}
}

func main() {
	dir := flag.String("dir", "", "Directory path to scan for duplicates")
	dryRun := flag.Bool("dry", false, "Dry run mode (do not delete files)")
	workers := flag.Int("workers", runtime.NumCPU(), "Number of concurrent workers")
	flag.Parse()

	if *dir == "" {
		fmt.Println("Please provide a directory using -dir flag.")
		fmt.Println("Usage: ./fk -dir /path/to/scan [-dry] [-workers N]")
		return
	}

	info, err := os.Stat(*dir)
	if os.IsNotExist(err) || !info.IsDir() {
		fmt.Println("Invalid directory path.")
		return
	}

	removeDuplicates(*dir, *dryRun, *workers)
}

