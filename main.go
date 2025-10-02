package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"time"
)

type Event struct {
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
}

type Diary struct {
	Owner  string  `json:"owner"`
	Events []Event `json:"events"`
}

func saveDiary(diary *Diary, filename string) error {
	jsonData, err := json.MarshalIndent(diary, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode diary to JSON: %w", err)
	}

	err = os.WriteFile(filename, jsonData, 0644)
	if err != nil {
		return fmt.Errorf("failed to write JSON to file: %w", err)
	}

	fmt.Println("Diary saved successfully:", filename)
	return nil
}

func printEvents(diary *Diary, filename string) {
	if len(diary.Events) == 0 {
		fmt.Println("No events found in the diary.")
	} else {
		sort.Slice(diary.Events, func(i, j int) bool {
			return diary.Events[i].Date.Before(diary.Events[j].Date)
		})

		fmt.Println("\nEvents:")
		for _, event := range diary.Events {
			fmt.Printf("- %s : %s\n", event.Date.Format("2006-01-02"), event.Description)
		}
	}
	fmt.Println()
	selector(diary, filename)
}

func createNewEvents(diary *Diary, filename string) {
	var description string
	fmt.Print("Enter event description: ")
	fmt.Scanln(&description)

	var dateInput string
	fmt.Print("Enter event date (YYYY-MM-DD): ")
	fmt.Scanln(&dateInput)

	eventDate, err := time.Parse("2006-01-02", dateInput)
	if err != nil {
		fmt.Println("Invalid date format. Please use YYYY-MM-DD.")
		selector(diary, filename)
		return
	}

	newEvent := Event{
		Date:        eventDate,
		Description: description,
	}

	diary.Events = append(diary.Events, newEvent)

	if err := saveDiary(diary, filename); err != nil {
		fmt.Println(err)
	}

	selector(diary, filename)
}

func selector(diary *Diary, filename string) {
	var choice int

	fmt.Println("---")
	fmt.Println("1 : View Events")
	fmt.Println("2 : Create Event")
	fmt.Println("3 : Exit")
	fmt.Print("Choose an option: ")

	fmt.Scanln(&choice)

	switch choice {
	case 1:
		printEvents(diary, filename)
	case 2:
		createNewEvents(diary, filename)
	case 3:
		fmt.Println("Bye!")
		return
	default:
		fmt.Println("Please enter 1, 2 or 3.")
		selector(diary, filename)
	}
}

func main() {
	var username string
	fmt.Print("Enter username: ")
	fmt.Scanln(&username)

	filename := username + "_diary.json"

	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Diary file not found, creating new diary...")

		newDiary := Diary{
			Owner:  username,
			Events: []Event{},
		}

		if err := saveDiary(&newDiary, filename); err != nil {
			fmt.Println(err)
			return
		}

		data = []byte{}
	}

	var diary Diary
	if len(data) > 0 {
		if err := json.Unmarshal(data, &diary); err != nil {
			fmt.Println("Failed to parse diary JSON:", err)
			return
		}
	}

	selector(&diary, filename)
}
