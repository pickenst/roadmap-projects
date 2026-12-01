package task_store

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
)

const AUTOINC_LOG = "auto_increment.log"

type TaskStatus string

const BAD_ID = -1

const (
	TaskDone TaskStatus = "done"
	TaskPending TaskStatus = "pending"
	TaskInProgress TaskStatus = "in_progress"
)

var printMap = map[string]string{
	string(TaskDone): "Done",
	string(TaskPending): "Not Done",
	string(TaskInProgress): "In Progress",
}

type TaskInfo struct {
	Description   string `json:"task"`
	Status string `json:"status"`
}

type Task struct {
	Id int `json:"id"`
	TaskInfo
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type TaskList []Task

type TaskStore struct {
	Dir string
	FileName string
}

func (t TaskStore) Path() string {
	return t.Dir + "/" + t.FileName;
}

func (t TaskStore) Add(description string) (int, error) {
	id, err := t.autoIncrement();
	if err != nil {
		return BAD_ID, errors.New("Failed to autoincrement ID")
	}
	newtask := Task{
		id,
		TaskInfo{
			description,
			string(TaskPending),
		},
		time.Now().Format("Jan 2, 2006 3:04 PM"),
		time.Now().Format("Jan 2, 2006 3:04 PM"),
	}
	before, err := loadTasks(t.Path())
	if err != nil {
		return BAD_ID, err
	}
	after := append(before, newtask)

	_, err = t.replaceTaskFile(after)

	if err != nil {
		return BAD_ID, err
	}

	return id, nil;
}

func (t TaskStore) Delete(id int) {
	old, err := loadTasks(t.Path())
	if err != nil {
		log.Fatal("Failed to fetch tasks")
	}
	if len(old) < 1 {
		fmt.Println("No tasks found")
		return;
	}
	new := TaskList{}
	for _, task := range(old) {
		if task.Id != id {
			new = append(new, task)
		}
	}

	if len(old) == len(new) {
		fmt.Println("Task ID not found")
		return
	}

	_, err = t.replaceTaskFile(new)

	if err != nil {
		log.Fatal("Failed to delete task")
	}else{
		fmt.Printf("Deleted task %d\n", id)
	}
}



func (t TaskStore) SetStatus(id int, s TaskStatus) {
	old, err := loadTasks(t.Path())
	if err != nil {
		log.Fatal("Failed to fetch tasks")
	}
	if len(old) < 1 {
		fmt.Println("No tasks found")
		return;
	}

	new := TaskList{}
	found := false

	for _, task := range(old) {
		if task.Id == id {
			task.Status = string(s)
			found = true
		}
		new = append(new, task)
	}

	if !found {
		fmt.Println("Task ID not found")
		return;
	}

	_, err = t.replaceTaskFile(new)

	if err != nil {
		log.Fatalf("Failed to replace task file")
	}

	fmt.Printf("Set task %d to %v", id, printMap[string(s)])
}

func (t TaskStore) GetDone() (TaskList, error){
	tasks, err := loadTasks(t.Path())
	if err != nil {
		return nil, err
	}
	return tasks.filter(TaskDone)
}

func (t TaskStore) GetPending() (TaskList, error){
	tasks, err := loadTasks(t.Path())
	if err != nil {
		return nil, err
	}
	return tasks.filter(TaskPending)
}

func (t TaskStore) GetInProgress() (TaskList, error){
	tasks, err := loadTasks(t.Path())
	if err != nil {
		return nil, err
	}
	return tasks.filter(TaskInProgress)
}

func (t TaskStore) GetAll() (TaskList, error) {
	return loadTasks(t.Path())
}

func loadTasks(path string) (TaskList, error) {
	f, err := os.ReadFile(path)
	if err != nil{
		if errors.Is(err, os.ErrNotExist){
			os.Create(path)
			return TaskList{}, nil
		}else{
			return nil, err
		}
	}

	var tasks []Task
	if err := json.Unmarshal(f, &tasks); err != nil {
		return nil, errors.New("Failed to parse JSON data as string")
	}
	return TaskList(tasks), nil
}

func (list TaskList) filter(s TaskStatus) (TaskList, error) {
	filtered := TaskList{}
	
	for _, t := range(list) {
		if TaskStatus(t.Status) == s {
			filtered = append(filtered, t)
		}
	}
	return filtered, nil;
}

func PrintTaskList(list TaskList, err error) {
	if err != nil {
		log.Fatal("Failed to fetch task list")
	}
	if len(list) < 1 {
		return
	}
	
	fmt.Print("~Tasks~\n\n")

	for i, t := range(list) {
		fmt.Printf("%v. %v\n", t.Id, t.Description)
		fmt.Printf("Status: %v | Created: %v | Updated: %v", printMap[t.Status], t.CreatedAt, t.UpdatedAt)
		if i < len(list) - 1{
			fmt.Print("\n--------------------------------------------------------------------------------\n")
		}
	}

}

func (t TaskStore) autoIncrement() (int, error) {
	filePath := t.Dir + "/" + AUTOINC_LOG;
	f, err := os.ReadFile(filePath)
	var newId int;
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			tasks, err := loadTasks(t.Path())
			if err == nil {
				maxId := BAD_ID;
				for _, t := range(tasks){
					maxId = max(maxId, t.Id)
				}
				newId = maxId + 1;
			}else{
				if errors.Is(err, os.ErrNotExist){
					newId = 1;
				}else{
					return BAD_ID, errors.New("Failed to load tasks")
				}
			}
		}else{
			return BAD_ID, errors.New("Failed to read " + AUTOINC_LOG)
		}
	}else{
		newId, err = strconv.Atoi(string(f))
		if err != nil {
			return BAD_ID, errors.New("Failed to read Auto Increment value as integer")
		}
		newId += 1
	}
	
	writedata := []byte(strconv.Itoa(newId));

	err = os.WriteFile(filePath, writedata, 0644)
	if err != nil {
		return BAD_ID, errors.New("Failed to update " + AUTOINC_LOG)
	}
	return newId, nil;
}

func (t TaskStore) replaceTaskFile(body TaskList) (any, error){
	toJson, err := json.Marshal(body)

	if err != nil {
		return nil, err;
	}
	
	os.WriteFile(t.Path(), toJson, 0644)

	return nil, nil;
}