
package main

import "fmt"

func main() {
    instruction := "obbvb"
    pattern := "roygbv"

    position := 0
    distance := 0

    for _, color := range instruction {
        steps := 0

        // Move forward until the next matching color.
        for {
            position++
            steps++

            currentColor := pattern[position%len(pattern)]

            if currentColor == byte(color) {
                break
            }
        }

        distance += steps

        fmt.Printf(
            "Instruction: %c, Steps: %d, Position: %d\n",
            color, steps, position,
        )
    }

    fmt.Println("Total distance:", distance)
}
