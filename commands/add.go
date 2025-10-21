package commands

import (
    "fmt"
    "github.com/Peggy-works/gotodo/storage"
)

func Add(taskDesc string) {
    // Use storage to save task
    err := storage.SaveTask(taskDesc)
    if err != nil {
        fmt.Println("Error saving task:", err)
        return
    }
    fmt.Println("Added task:", taskDesc)
}
