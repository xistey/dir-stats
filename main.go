package main

import (
    "fmt"
    "os"
    "path/filepath"
)

func main() {
    root := "."
    if len(os.Args) > 1 {
        root = os.Args[1]
    }

    var totalSize int64
    var fileCount, dirCount int
    extCount := make(map[string]int)

    err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
        if err != nil { return err }
        if info.IsDir() {
            dirCount++
        } else {
            fileCount++
            totalSize += info.Size()
            ext := filepath.Ext(path)
            if ext == "" { ext = "(no ext)" }
            extCount[ext]++
        }
        return nil
    })

    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }

    fmt.Printf("Directory: %s\n", root)
    fmt.Printf("Directories: %d\n", dirCount)
    fmt.Printf("Files: %d\n", fileCount)
    fmt.Printf("Total size: %.2f MB\n", float64(totalSize)/1024/1024)
    fmt.Println("\nExtensions:")
    for ext, count := range extCount {
        fmt.Printf("  %-10s %d\n", ext, count)
    }
}