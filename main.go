package main

import (
    "fmt"
    "os"

    "github.com/Peggy-works/gotodo/commands"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Println("Usage: gotodo [add|list|done]")
        return
    }

    switch os.Args[1] {
    case "add":
        if len(os.Args) < 3 {
            fmt.Println("Please provide a task description.")
            return
        }
        commands.Add(os.Args[2])

    case "list":
        commands.List()

    case "done":
        if len(os.Args) < 3 {
            fmt.Println("Please provide a task ID.")
            return
        }
        commands.Done(os.Args[2])

    default:
        fmt.Println("Unknown command:", os.Args[1])
    }
}
