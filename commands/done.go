package commands

import (
    "fmt"
    "github.com/Peggy-works/gotodo/storage"
)

func Done(id string) {
    err := storage.MarkDone(id)
    if err != nil {
        fmt.Println("Error marking task done:", err)
        return
    }
    fmt.Println("Marked task", id, "as done.")
}
