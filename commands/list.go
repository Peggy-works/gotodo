package commands

import (
    "fmt"
    "github.com/Peggy-works/gotodo/storage"
)

func List() {
    tasks, err := storage.LoadTasks()
    if err != nil {
        fmt.Println("Error loading tasks:", err)
        return
    }

    for _, task := range tasks {
        fmt.Println(task)  // you’ll probably want to print IDs, status etc.
    }
}
