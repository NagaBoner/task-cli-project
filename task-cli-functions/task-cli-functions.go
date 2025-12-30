package taskclifunctions

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type task struct {
	Id int `json:"id"`
	Desc string `json:"desc"`
	Status string `json:"status"`
	Created time.Time `json:"created"`
	Updated time.Time `json:"updated"`
 	
}

func convertJson() []task {
	var tasks []task
	dataJson, _ := os.ReadFile("../data.json")
	_ = json.Unmarshal(dataJson, &tasks)
	return tasks
}

func writeJson(tasks []task) {
	dataJson, _ := json.MarshalIndent(tasks, "", " ")
	_ = os.WriteFile("../data.json", dataJson, 0644)
}

func findID(tasks []task, id int) int {
	index := -1
	for i := range len(tasks) {
		if tasks[i].Id == id {
			index = i
		}
	}
	return index
}

func Add(desc string) {
	tasks := convertJson()
	id := 1
	if len(tasks) != 0 {
		for i := range len(tasks) {
			id = max(id, tasks[i].Id)
		}
		id++
	}
	timeCreated := time.Now()
	newTask := task{
		Id: id, 
		Desc: desc, 
		Status: "todo", 
		Created: timeCreated, 
		Updated: timeCreated,
	}
	tasks = append(tasks, newTask)

	writeJson(tasks)
	fmt.Printf("Task added successfully (ID: %v)", id)
}

func Update(id int, desc string) {
	tasks := convertJson()
	index := findID(tasks, id)

	if index != -1 {
		tasks[index].Desc = desc
		writeJson(tasks)
		fmt.Printf("Task (ID: %v) has been updated\n", id)
	} else {
		fmt.Printf("There is no task with ID: %v\n", id)
	}
}

func Delete(id int) {
	tasks := convertJson()
	index := findID(tasks, id)

	if index != -1 {
		tasks[index] = tasks[len(tasks) - 1]
		tasks = tasks[:len(tasks) - 1]
		writeJson(tasks)
		fmt.Printf("Task (ID: %v) has been deleted\n", id)
	} else {
		fmt.Printf("There is no task with ID: %v\n", id)
	}
}

func UpdateStatus(id int, status string) {
	tasks := convertJson()
	index := findID(tasks, id)

	if index != -1 {
		tasks[index].Status = status
		writeJson(tasks)
		fmt.Printf("Task (ID: %v) has been updated\n", id)
	} else {
		fmt.Printf("There is no task with ID: %v\n", id)
	}
}

func List(fil string) {
	tasks := convertJson()
	if fil == "" {
		fmt.Println("All Tasks")
		for i := range len(tasks) {
			fmt.Printf("Task: %s (ID: %d)\n", tasks[i].Desc, tasks[i].Id)
		}
	} else {
		fmt.Println(fil, "Tasks")
		for i := range len(tasks) {
			if tasks[i].Status == fil {
				fmt.Printf("Task : %s (ID: %d)\n", tasks[i].Desc, tasks[i].Id)
			}
		}
	}
} 