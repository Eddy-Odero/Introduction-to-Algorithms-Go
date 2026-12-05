package main

import (
    "bufio"
    "fmt"
    "log"
    "math/big"
    "os"
    "sort"
    "strconv"
)

func main() {

    // Open input file
    file, err := os.Open("input.txt")
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()

    var Input []int

    // Read file line by line
    scanner := bufio.NewScanner(file)

    for scanner.Scan() {
        num, err := strconv.Atoi(scanner.Text())
        if err != nil {
            log.Fatal(err)
        }

        Input = append(Input, num)
    }

    if err := scanner.Err(); err != nil {
        log.Fatal(err)
    }

    fmt.Println("Total IDs:", len(Input))

    // Count occurrences
    count := make(map[int]int)

    for _, num := range Input {
        count[num]++
    }

    // Store IDs and frequencies
    type Entry struct {
        ID        int
        Frequency int
    }

    var entries []Entry

    for id, frequency := range count {
        entries = append(entries, Entry{id, frequency})
    }

    // Sort from least frequent to most frequent
    sort.Slice(entries, func(i, j int) bool {
        if entries[i].Frequency == entries[j].Frequency {
            return entries[i].ID < entries[j].ID
        }
        return entries[i].Frequency < entries[j].Frequency
    })

    // Multiply three least frequent IDs
    result := big.NewInt(1)

    fmt.Println("\nThree least frequent IDs:")

    for i := 0; i < 3 && i < len(entries); i++ {
        fmt.Printf("ID: %d, Frequency: %d\n",
            entries[i].ID, entries[i].Frequency)

        result.Mul(result, big.NewInt(int64(entries[i].ID)))
    }

    fmt.Println("\nProduct:", result)
}